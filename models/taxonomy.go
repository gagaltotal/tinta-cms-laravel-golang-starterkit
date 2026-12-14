package models

import "time"

// Category groups posts. A post has at most one.
type Category struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Posts      []Post `json:"-" model:"has_many"`
	PostsCount *int   `json:"posts_count,omitzero" model:"count"`
}

// Tag labels posts. A post may have many.
type Tag struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Posts      []Post `json:"-" model:"belongs_to_many"`
	PostsCount *int   `json:"posts_count,omitzero" model:"count"`
}
