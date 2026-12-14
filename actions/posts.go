package actions

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/models"
	"app/support"
)

// MaxTagsPerPost limits how many tags one post may carry.
const MaxTagsPerPost = 10

// PostInput is what the post form asks for. Handlers copy validated form
// fields into it; nothing else can reach the model.
type PostInput struct {
	Title           string
	Slug            string
	Excerpt         string
	Content         string
	MetaDescription string
	CategoryID      *int64
	CoverID         *int64
	Tags            []string
	Status          string
	PublishedAt     *time.Time
	Featured        bool
}

// SavePost creates the post when post.ID is zero and updates it otherwise. The
// actor's permissions decide whether the post may be published or featured:
// without posts.publish a new post is a draft and an old one keeps its status.
func SavePost(r *web.Request, actor *models.User, post *models.Post, in PostInput) error {
	creating := post.ID == 0
	now := date.Now(r)

	title := strings.TrimSpace(in.Title)
	slug, err := support.UniqueSlug(r, "posts", cmp.Or(strings.TrimSpace(in.Slug), title), post.ID)
	if err != nil {
		return err
	}

	content := strings.ReplaceAll(in.Content, "\r\n", "\n")
	excerpt := strings.TrimSpace(in.Excerpt)
	if excerpt == "" {
		excerpt = support.Excerpt(content, 200)
	}

	status, publishedAt, featured := in.Status, in.PublishedAt, in.Featured
	if !actor.Access.Can(models.PermPostsPublish) {
		status, publishedAt, featured = post.Status, post.PublishedAt, post.Featured
		if creating {
			status, publishedAt, featured = models.StatusDraft, nil, false
		}
	}
	if status != models.StatusPublished {
		status, publishedAt = models.StatusDraft, nil
	}
	if status == models.StatusPublished && publishedAt == nil {
		publishedAt = &now
	}

	post.Title = title
	post.Slug = slug
	post.Excerpt = nilIfEmpty(excerpt)
	post.Content = content
	post.MetaDescription = nilIfEmpty(strings.TrimSpace(in.MetaDescription))
	post.CategoryID = in.CategoryID
	post.CoverID = in.CoverID
	post.ReadingMinutes = support.ReadingMinutes(content)
	post.Status = status
	post.PublishedAt = publishedAt
	post.Featured = featured

	return db.Transaction(r, func(ctx context.Context) error {
		if creating {
			post.UserID = actor.ID
			if err := model.Create(ctx, post); err != nil {
				return err
			}
		} else if err := model.Save(ctx, post); err != nil {
			return err
		}

		tagIDs, err := ResolveTags(ctx, in.Tags)
		if err != nil {
			return err
		}
		_, err = model.Sync(ctx, post, "tags", tagIDs)

		return err
	})
}

// ResolveTags turns tag names into tag IDs, creating the tags that don't exist.
func ResolveTags(ctx context.Context, names []string) ([]int64, error) {
	seen := map[string]bool{}
	ids := make([]int64, 0, len(names))

	for _, name := range names {
		name = strings.TrimSpace(name)
		slug := str.Slug(name)
		if name == "" || slug == "" || seen[slug] {
			continue
		}
		seen[slug] = true
		if len(ids) >= MaxTagsPerPost {
			break
		}

		tag, err := model.Query[models.Tag]().WhereEq("slug", slug).First(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			tag = models.Tag{Name: limitRunes(name, 40), Slug: slug}
			err = model.Create(ctx, &tag)
		}
		if err != nil {
			return nil, err
		}
		ids = append(ids, tag.ID)
	}

	return ids, nil
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}

func limitRunes(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}

	return string(runes[:n])
}
