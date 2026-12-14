// Package home renders the public front page.
package home

import (
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/present"
)

// CategoryCount is a category with the number of posts visitors can read.
type CategoryCount struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Posts int    `json:"posts"`
}

// LiveCategories lists the categories that hold at least one readable post.
func LiveCategories(r *web.Request) ([]CategoryCount, error) {
	now := date.Now(r)
	categories, err := model.Query[models.Category]().
		WithCountQuery[models.Post]("posts", func(q *model.Builder[models.Post]) *model.Builder[models.Post] {
		return q.WhereEq("status", models.StatusPublished).WhereLe("published_at", now)
	}).
		OrderBy("name").
		Get(r)
	if err != nil {
		return nil, err
	}

	counts := make([]CategoryCount, 0, len(categories))
	for _, category := range categories {
		if category.PostsCount == nil || *category.PostsCount == 0 {
			continue
		}
		counts = append(counts, CategoryCount{ID: category.ID, Name: category.Name, Slug: category.Slug, Posts: *category.PostsCount})
	}

	return counts, nil
}

// Show renders the home page: one featured post, the latest posts, and the
// categories.
func Show(r *web.Request) *web.Response {
	posts, err := models.LivePosts(r).
		With("author", "category", "cover").
		Latest("published_at").
		Limit(12).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	featured, err := models.LivePosts(r).
		WhereEq("featured", true).
		With("author", "category", "cover").
		Latest("published_at").
		Limit(1).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var hero *present.PostCard
	switch {
	case len(featured) > 0:
		card := present.Card(featured[0])
		hero = &card
	case len(posts) > 0:
		card := present.Card(posts[0])
		hero = &card
	}

	latest := make([]models.Post, 0, 6)
	for _, post := range posts {
		if hero != nil && post.ID == hero.ID {
			continue
		}
		if len(latest) < 6 {
			latest = append(latest, post)
		}
	}

	categories, err := LiveCategories(r)
	if err != nil {
		return web.Fail(err)
	}

	total, err := models.LivePosts(r).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	slices.SortFunc(categories, func(a, b CategoryCount) int { return b.Posts - a.Posts })

	head.Merge(r, head.Head{TitleTemplate: "%s", Title: ""})

	return inertia.Render("Home", inertia.Props{
		"featured":   hero,
		"latest":     present.Cards(latest),
		"categories": categories,
		"total":      total,
	})
}
