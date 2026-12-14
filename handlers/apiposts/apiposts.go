// Package apiposts serves the public read-only blog API. It exposes the posts
// the website shows, in the shapes defined by package present, and never
// anything an editor has not published yet.
package apiposts

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/present"
	"app/support"
)

// Limits on the query string. They keep one request from asking the database
// for an unbounded page or scanning on an unbounded search term.
const (
	DefaultPerPage = 10
	MaxPerPage     = 50
	MaxSearch      = 80
	MaxFacet       = 100
)

// IndexParams is the query string of the list endpoint. Every field is
// optional: a blank or unusable value is dropped and the field keeps the
// default it started with.
type IndexParams struct {
	PerPage  int    `json:"per_page"`
	Q        string `json:"q"`
	Category string `json:"category"`
	Tag      string `json:"tag"`
}

// Rules implements validation.Validator. A visitor who asks for too much is
// given the default instead of an error, so a stale bookmark still lists.
func (p *IndexParams) Rules() validation.Rules {
	return validation.For(p,
		rule.Field(&p.PerPage, rule.Between(1, MaxPerPage).Message("per_page harus antara :min dan :max.")).Label("per_page"),
		rule.Field(&p.Q, rule.Max(MaxSearch).Message("q maksimal :max karakter.")).Label("q"),
		rule.Field(&p.Category, rule.Max(MaxFacet).Message("category maksimal :max karakter.")).Label("category"),
		rule.Field(&p.Tag, rule.Max(MaxFacet).Message("tag maksimal :max karakter.")).Label("tag"),
	)
}

// Index lists published posts, newest first, with page metadata.
func Index(r *web.Request) *web.Response {
	params := IndexParams{PerPage: DefaultPerPage}
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}
	page := r.Page(params.PerPage)

	query := models.LivePosts(r).With("author", "category", "cover")

	if search := support.Clean(params.Q, MaxSearch); search != "" {
		// support.Contains escapes the LIKE wildcards and the pattern is bound
		// as a parameter, so a search for "50%" finds the text "50%" and can
		// never change the shape of the query.
		pattern := support.Contains(search)
		query = query.WhereGroup(func(g *model.Builder[models.Post]) *model.Builder[models.Post] {
			return g.WhereLike("title", pattern, false).
				OrWhereLike("excerpt", pattern, false).
				OrWhereLike("content", pattern, false)
		})
	}
	if slug := support.Clean(params.Category, MaxFacet); slug != "" {
		category, err := model.Query[models.Category]().WhereEq("slug", slug).First(r)
		if err != nil {
			if db.IsNotFound(err) {
				return emptyPage(page)
			}

			return web.Fail(err)
		}
		query = query.WhereEq("category_id", category.ID)
	}
	if slug := support.Clean(params.Tag, MaxFacet); slug != "" {
		tag, err := model.Query[models.Tag]().WhereEq("slug", slug).First(r)
		if err != nil {
			if db.IsNotFound(err) {
				return emptyPage(page)
			}

			return web.Fail(err)
		}
		query = query.WhereExists(db.Table("post_tag").
			WhereColumn("post_tag.post_id", "=", "posts.id").
			WhereEq("post_tag.tag_id", tag.ID))
	}

	// A second sort on the ID keeps pages stable when two posts share a date.
	paginator, err := query.
		OrderByDesc("published_at").
		OrderByDesc("id").
		Paginate(r, page)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(support.Convert(paginator, present.Card))
}

// Show returns one published post by ID.
func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("post")
	if err != nil {
		return web.Fail(err)
	}

	post, err := models.LivePosts(r).
		WhereEq("id", id).
		With("author", "category", "cover", "tags").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(present.Detail(post))
}

// emptyPage answers an unknown category or tag with an empty list rather than a
// 404, so a client that filters always receives the same shape back.
func emptyPage(page pagination.Page) *web.Response {
	return web.JSON(support.Paged[present.PostCard]{
		Data: []present.PostCard{},
		Meta: support.Meta{CurrentPage: 1, LastPage: 1, PerPage: page.Size},
	})
}
