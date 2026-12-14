// Package present turns models into the small, explicit shapes the pages
// receive. Only the fields written here ever reach the browser, so a column
// added to a model later is not exposed by accident.
package present

import (
	"time"

	"app/models"
	"app/support"
)

// Author is the public face of a user: no email, no account details.
type Author struct {
	Name     string  `json:"name"`
	Initials string  `json:"initials"`
	Bio      *string `json:"bio"`
}

// Ref names a category or a tag.
type Ref struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// Cover is a cover image.
type Cover struct {
	ID     int64  `json:"id"`
	URL    string `json:"url"`
	Alt    string `json:"alt"`
	Width  *int   `json:"width"`
	Height *int   `json:"height"`
}

// PostCard is a post in a list.
type PostCard struct {
	ID             int64      `json:"id"`
	Title          string     `json:"title"`
	Slug           string     `json:"slug"`
	Excerpt        string     `json:"excerpt"`
	ReadingMinutes int        `json:"reading_minutes"`
	PublishedAt    *time.Time `json:"published_at"`
	Featured       bool       `json:"featured"`
	Author         *Author    `json:"author"`
	Category       *Ref       `json:"category"`
	Cover          *Cover     `json:"cover"`
}

// PostDetail is a whole post.
type PostDetail struct {
	PostCard
	Content         string  `json:"content"`
	MetaDescription *string `json:"meta_description"`
	Tags            []Ref   `json:"tags"`
	UpdatedAt       string  `json:"updated_at"`
}

// PageDetail is a static page.
type PageDetail struct {
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	Slug        string  `json:"slug"`
	Content     string  `json:"content"`
	UpdatedAt   string  `json:"updated_at"`
	Description *string `json:"description"`
}

// NavPage is a link to a published page.
type NavPage struct {
	Title string `json:"title"`
	Slug  string `json:"slug"`
}

// UserAuthor presents a user as an author.
func UserAuthor(u *models.User) *Author {
	if u == nil {
		return nil
	}

	return &Author{Name: u.Name, Initials: u.Initials(), Bio: u.Bio}
}

// CategoryRef presents a category.
func CategoryRef(c *models.Category) *Ref {
	if c == nil {
		return nil
	}

	return &Ref{ID: c.ID, Name: c.Name, Slug: c.Slug}
}

// TagRefs presents tags.
func TagRefs(tags []models.Tag) []Ref {
	refs := make([]Ref, 0, len(tags))
	for _, tag := range tags {
		refs = append(refs, Ref{ID: tag.ID, Name: tag.Name, Slug: tag.Slug})
	}

	return refs
}

// MediaCover presents a media item as a cover image.
func MediaCover(m *models.Media) *Cover {
	if m == nil {
		return nil
	}
	alt := ""
	if m.AltText != nil {
		alt = *m.AltText
	}

	return &Cover{ID: m.ID, URL: m.URL(), Alt: alt, Width: m.Width, Height: m.Height}
}

// Card presents a post for a list. Load author, category and cover first.
func Card(p models.Post) PostCard {
	excerpt := ""
	if p.Excerpt != nil {
		excerpt = *p.Excerpt
	}

	return PostCard{
		ID:             p.ID,
		Title:          p.Title,
		Slug:           p.Slug,
		Excerpt:        excerpt,
		ReadingMinutes: p.ReadingMinutes,
		PublishedAt:    p.PublishedAt,
		Featured:       p.Featured,
		Author:         UserAuthor(p.Author),
		Category:       CategoryRef(p.Category),
		Cover:          MediaCover(p.Cover),
	}
}

// Cards presents many posts.
func Cards(posts []models.Post) []PostCard {
	cards := make([]PostCard, 0, len(posts))
	for _, post := range posts {
		cards = append(cards, Card(post))
	}

	return cards
}

// Detail presents a whole post. Load author, category, cover and tags first.
func Detail(p models.Post) PostDetail {
	return PostDetail{
		PostCard:        Card(p),
		Content:         p.Content,
		MetaDescription: p.MetaDescription,
		Tags:            TagRefs(p.Tags),
		UpdatedAt:       p.UpdatedAt.Format(time.RFC3339),
	}
}

// Words counts the words of a post, for the editor.
func Words(content string) int { return support.WordCount(content) }
