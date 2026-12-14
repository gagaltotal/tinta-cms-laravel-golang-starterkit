// Package blog renders the public post list and post pages.
package blog

import (
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/home"
	"app/models"
	"app/policies"
	"app/present"
	"app/support"
)

// Filters echo the search and filter values back to the page.
type Filters struct {
	Q        string `json:"q"`
	Category string `json:"category"`
	Tag      string `json:"tag"`
}

// TagCount is a tag with the number of posts that carry it.
type TagCount struct {
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Posts int    `json:"posts"`
}

// Index lists posts, filtered by ?q=, ?category= and ?tag=.
func Index(r *web.Request) *web.Response {
	settings, err := models.LoadSettings(r, "")
	if err != nil {
		return web.Fail(err)
	}

	filters := Filters{
		Q:        support.Clean(support.Query(r, "q"), 80),
		Category: support.Clean(support.Query(r, "category"), 100),
		Tag:      support.Clean(support.Query(r, "tag"), 100),
	}

	query := models.LivePosts(r).With("author", "category", "cover").Latest("published_at")

	if filters.Q != "" {
		pattern := support.Contains(filters.Q)
		query = query.WhereGroup(func(g *model.Builder[models.Post]) *model.Builder[models.Post] {
			return g.WhereLike("title", pattern, false).
				OrWhereLike("excerpt", pattern, false).
				OrWhereLike("content", pattern, false)
		})
	}

	var activeCategory *present.Ref
	if filters.Category != "" {
		category, err := model.Query[models.Category]().WhereEq("slug", filters.Category).First(r)
		if err != nil {
			return web.Fail(err)
		}
		activeCategory = present.CategoryRef(&category)
		query = query.WhereEq("category_id", category.ID)
	}

	var activeTag *present.Ref
	if filters.Tag != "" {
		tag, err := model.Query[models.Tag]().WhereEq("slug", filters.Tag).First(r)
		if err != nil {
			return web.Fail(err)
		}
		activeTag = &present.Ref{ID: tag.ID, Name: tag.Name, Slug: tag.Slug}
		query = query.WhereExists(db.Table("post_tag").
			WhereColumn("post_tag.post_id", "=", "posts.id").
			WhereEq("post_tag.tag_id", tag.ID))
	}

	paginator, err := query.Paginate(r, r.Page(settings.PostsPerPage))
	if err != nil {
		return web.Fail(err)
	}

	categories, err := home.LiveCategories(r)
	if err != nil {
		return web.Fail(err)
	}
	tags, err := popularTags(r)
	if err != nil {
		return web.Fail(err)
	}

	title := "Blog"
	switch {
	case filters.Q != "":
		title = "Pencarian: " + filters.Q
	case activeCategory != nil:
		title = activeCategory.Name
	case activeTag != nil:
		title = "#" + activeTag.Name
	}
	meta := head.Head{Title: title, Canonical: head.CurrentURL("page", "category", "tag")}
	if filters.Q != "" {
		meta.Robots = "noindex, follow"
	}
	head.Merge(r, meta)

	return inertia.Render("Blog/Index", inertia.Props{
		"posts":          support.Convert(paginator, present.Card),
		"filters":        filters,
		"categories":     categories,
		"tags":           tags,
		"activeCategory": activeCategory,
		"activeTag":      activeTag,
	})
}

func popularTags(r *web.Request) ([]TagCount, error) {
	now := date.Now(r)
	tags, err := model.Query[models.Tag]().
		WithCountQuery[models.Post]("posts", func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
		return q.WhereEq("status", models.StatusPublished).WhereLe("published_at", now)
	}).
		Get(r)
	if err != nil {
		return nil, err
	}

	counts := make([]TagCount, 0, len(tags))
	for _, tag := range tags {
		if tag.PostsCount != nil && *tag.PostsCount > 0 {
			counts = append(counts, TagCount{Name: tag.Name, Slug: tag.Slug, Posts: *tag.PostsCount})
		}
	}
	sortTagCounts(counts)
	if len(counts) > 16 {
		counts = counts[:16]
	}

	return counts, nil
}

func sortTagCounts(counts []TagCount) {
	for i := 1; i < len(counts); i++ {
		for j := i; j > 0 && (counts[j].Posts > counts[j-1].Posts ||
			(counts[j].Posts == counts[j-1].Posts && counts[j].Name < counts[j-1].Name)); j-- {
			counts[j], counts[j-1] = counts[j-1], counts[j]
		}
	}
}

// Show renders one post. A post that is not live yet is only shown, as a
// preview, to a signed-in user who may see it in the admin area.
func Show(r *web.Request) *web.Response {
	post, err := model.Query[models.Post]().
		WhereEq("slug", strings.ToLower(r.PathValue("slug"))).
		With("author", "category", "cover", "tags").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	preview := false
	if !post.IsLive(date.Now(r)) {
		user := models.CurrentUser(r)
		if user == nil || !user.Access.Can(models.PermAdminAccess) || auth.Authorize(r, policies.ViewPost(&post)) != nil {
			return web.Abort(http.StatusNotFound)
		}
		preview = true
	}

	related, err := relatedPosts(r, post)
	if err != nil {
		return web.Fail(err)
	}

	description := ""
	switch {
	case post.MetaDescription != nil && *post.MetaDescription != "":
		description = *post.MetaDescription
	case post.Excerpt != nil:
		description = *post.Excerpt
	}
	meta := head.Head{Title: post.Title, Description: description, Type: "article", Canonical: head.CurrentURL()}
	if post.Cover != nil {
		image := head.Image{URL: post.Cover.URL()}
		if post.Cover.AltText != nil {
			image.Alt = *post.Cover.AltText
		}
		meta.Images = []head.Image{image}
	}
	if preview {
		meta.Robots = "noindex, nofollow"
	}
	head.Merge(r, meta)

	return inertia.Render("Blog/Show", inertia.Props{
		"post":    present.Detail(post),
		"related": present.Cards(related),
		"preview": preview,
	})
}

// relatedPosts prefers posts of the same category and fills up with the latest.
func relatedPosts(r *web.Request, post models.Post) ([]models.Post, error) {
	const want = 3
	related := make([]models.Post, 0, want)

	if post.CategoryID != nil {
		same, err := models.LivePosts(r).
			WhereNe("id", post.ID).
			WhereEq("category_id", *post.CategoryID).
			With("author", "category", "cover").
			Latest("published_at").
			Limit(want).
			Get(r)
		if err != nil {
			return nil, err
		}
		related = append(related, same...)
	}

	if len(related) < want {
		skip := []int64{post.ID}
		for _, p := range related {
			skip = append(skip, p.ID)
		}
		more, err := models.LivePosts(r).
			WhereNotIn("id", skip).
			With("author", "category", "cover").
			Latest("published_at").
			Limit(want - len(related)).
			Get(r)
		if err != nil {
			return nil, err
		}
		related = append(related, more...)
	}

	return related, nil
}
