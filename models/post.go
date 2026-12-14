package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
)

// Post statuses.
const (
	StatusDraft     = "draft"
	StatusPublished = "published"
)

// Post is a blog article. Its content is Markdown and is never rendered to
// HTML on the server; the browser renders it without raw HTML.
type Post struct {
	ID              int64      `json:"id"`
	UserID          int64      `json:"user_id"`
	CategoryID      *int64     `json:"category_id"`
	CoverID         *int64     `json:"cover_id"`
	Title           string     `json:"title"`
	Slug            string     `json:"slug"`
	Excerpt         *string    `json:"excerpt"`
	Content         string     `json:"content"`
	MetaDescription *string    `json:"meta_description"`
	Status          string     `json:"status"`
	Featured        bool       `json:"featured"`
	ReadingMinutes  int        `json:"reading_minutes"`
	PublishedAt     *time.Time `json:"published_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Author   *User     `json:"-" model:"belongs_to,foreign_key=user_id"`
	Category *Category `json:"-" model:"belongs_to"`
	Cover    *Media    `json:"-" model:"belongs_to,foreign_key=cover_id"`
	Tags     []Tag     `json:"-" model:"belongs_to_many"`
}

// IsLive reports whether visitors can read the post right now.
func (p Post) IsLive(now time.Time) bool {
	return p.Status == StatusPublished && p.PublishedAt != nil && !p.PublishedAt.After(now)
}

// IsScheduled reports whether the post will go live later.
func (p Post) IsScheduled(now time.Time) bool {
	return p.Status == StatusPublished && p.PublishedAt != nil && p.PublishedAt.After(now)
}

// LivePosts starts a query for posts that visitors may read.
func LivePosts(ctx context.Context) *model.Builder[Post] {
	return model.Query[Post]().
		WhereEq("status", StatusPublished).
		WhereNotNull("published_at").
		WhereLe("published_at", date.Now(ctx))
}

// Page is a static page such as "About".
type Page struct {
	ID              int64     `json:"id"`
	UserID          int64     `json:"user_id"`
	Title           string    `json:"title"`
	Slug            string    `json:"slug"`
	Content         string    `json:"content"`
	MetaDescription *string   `json:"meta_description"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Author *User `json:"-" model:"belongs_to,foreign_key=user_id"`
}

// State is "draft", "scheduled", or "published", as the admin area shows it.
func (p Post) State(now time.Time) string {
	switch {
	case p.IsScheduled(now):
		return "scheduled"
	case p.Status == StatusPublished:
		return "published"
	default:
		return StatusDraft
	}
}
