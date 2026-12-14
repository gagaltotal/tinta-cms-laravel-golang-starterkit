package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestTheApiListsOnlyPostsVisitorsMayRead(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	tests.Post(c, writer, func(p *models.Post) { p.Title, p.Slug = "Terbit", "terbit" })
	tests.Post(c, writer, func(p *models.Post) {
		p.Title, p.Slug, p.Status, p.PublishedAt = "Draf", "draf", models.StatusDraft, nil
	})
	future := time.Now().Add(48 * time.Hour)
	tests.Post(c, writer, func(p *models.Post) { p.Title, p.Slug, p.PublishedAt = "Terjadwal", "terjadwal", &future })

	c.GetJSON("/api/posts").AssertOK().
		AssertJSONPath("meta.total", 1).
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.title", "Terbit").
		AssertJSONPath("data.0.slug", "terbit")
}

func TestAnUnpublishedPostIsNotFoundThroughTheApi(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	draft := tests.Post(c, writer, func(p *models.Post) {
		p.Slug, p.Status, p.PublishedAt = "rahasia", models.StatusDraft, nil
	})
	future := time.Now().Add(48 * time.Hour)
	planned := tests.Post(c, writer, func(p *models.Post) { p.Slug, p.PublishedAt = "nanti", &future })

	c.GetJSON("/api/posts/" + itoa(draft.ID)).AssertNotFound()
	c.GetJSON("/api/posts/" + itoa(planned.ID)).AssertNotFound()
}

func TestTheApiServesOnePublishedPostWithItsTags(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	category := models.Category{Name: "Berita", Slug: "berita"}
	if err := model.Create(c.Context(), &category); err != nil {
		t.Fatal(err)
	}
	tag := models.Tag{Name: "Go", Slug: "go"}
	if err := model.Create(c.Context(), &tag); err != nil {
		t.Fatal(err)
	}
	categoryID := category.ID
	post := tests.Post(c, writer, func(p *models.Post) {
		p.Title, p.Slug, p.CategoryID = "Rilis Baru", "rilis-baru", &categoryID
	})
	if err := model.Attach(c.Context(), &post, "tags", tag.ID); err != nil {
		t.Fatal(err)
	}

	c.GetJSON("/api/posts/"+itoa(post.ID)).AssertOK().
		AssertJSONPath("title", "Rilis Baru").
		AssertJSONPath("content", "Isi tulisan uji.").
		AssertJSONPath("category.slug", "berita").
		AssertJSONPath("tags.0.slug", "go").
		AssertJSONPath("author.name", writer.Name)
}

func TestAPostThatDoesNotExistOrIsNotANumberIsNotFound(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	tests.Post(c, writer)

	c.GetJSON("/api/posts/999999").AssertNotFound()
	c.GetJSON("/api/posts/abc").AssertNotFound()
}

func TestTheApiPaginatesNewestFirst(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	for i, title := range []string{"Tertua", "Tengah", "Terbaru"} {
		tests.Post(c, writer, func(p *models.Post) {
			p.Title, p.Slug = title, "tulisan-"+itoa(int64(i))
			published := time.Now().Add(time.Duration(i-5) * time.Hour)
			p.PublishedAt = &published
		})
	}

	c.GetJSON("/api/posts?per_page=2").AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.title", "Terbaru").
		AssertJSONPath("data.1.title", "Tengah").
		AssertJSONPath("meta.current_page", 1).
		AssertJSONPath("meta.last_page", 2).
		AssertJSONPath("meta.per_page", 2).
		AssertJSONPath("meta.total", 3).
		AssertJSONPath("meta.from", 1).
		AssertJSONPath("meta.to", 2)

	c.GetJSON("/api/posts?per_page=2&page=2").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.title", "Tertua").
		AssertJSONPath("meta.current_page", 2).
		AssertJSONPath("meta.from", 3).
		AssertJSONPath("meta.to", 3)
}

func TestAnUnusablePageSizeFallsBackToTheDefault(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	tests.Post(c, writer)

	for _, query := range []string{"?per_page=500", "?per_page=0", "?per_page=abc", "?page=abc"} {
		c.GetJSON("/api/posts"+query).AssertOK().
			AssertJSONCount("data", 1).
			AssertJSONPath("meta.per_page", 10).
			AssertJSONPath("meta.current_page", 1)
	}
}

func TestTheApiFiltersByCategoryTagAndSearch(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	category := models.Category{Name: "Berita", Slug: "berita"}
	if err := model.Create(c.Context(), &category); err != nil {
		t.Fatal(err)
	}
	tag := models.Tag{Name: "Go", Slug: "go"}
	if err := model.Create(c.Context(), &tag); err != nil {
		t.Fatal(err)
	}
	categoryID := category.ID
	tagged := tests.Post(c, writer, func(p *models.Post) {
		p.Title, p.Slug, p.CategoryID = "Diskon 50% hari ini", "diskon", &categoryID
	})
	if err := model.Attach(c.Context(), &tagged, "tags", tag.ID); err != nil {
		t.Fatal(err)
	}
	tests.Post(c, writer, func(p *models.Post) {
		p.Title, p.Slug = "Diskon 500 hari ini", "lima-ratus"
	})

	c.GetJSON("/api/posts?category=berita").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.slug", "diskon")
	c.GetJSON("/api/posts?tag=go").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.slug", "diskon")
	// Percent and underscore are plain characters, never wildcards.
	c.GetJSON("/api/posts?q=50%25").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.slug", "diskon")
	c.GetJSON("/api/posts?q=%25").AssertOK().AssertJSONCount("data", 1)
	c.GetJSON("/api/posts?q=_").AssertOK().AssertJSONCount("data", 0)
}

func TestAnUnknownCategoryOrTagIsAnEmptyListNotAnError(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	tests.Post(c, writer)

	for _, query := range []string{"?category=tidak-ada", "?tag=tidak-ada"} {
		c.GetJSON("/api/posts"+query).AssertOK().
			AssertJSONCount("data", 0).
			AssertJSONPath("meta.total", 0)
	}
}

func TestTheApiNeverExposesAuthorsEmails(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	post := tests.Post(c, writer)

	c.GetJSON("/api/posts").AssertOK().
		AssertJSONMissingPath("data.0.author.email").
		AssertDontSee(writer.Email)
	c.GetJSON("/api/posts/" + itoa(post.ID)).AssertOK().
		AssertJSONMissingPath("author.email").
		AssertDontSee(writer.Email)
}

func TestHostilePostTextCannotBeReadAsMarkupThroughTheApi(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	payload := `<script>alert('xss')</script><img src=x onerror=alert(1)>`
	post := tests.Post(c, writer, func(p *models.Post) {
		p.Title, p.Slug, p.Content, p.Excerpt = payload, "xss", payload, &payload
	})

	// The answer is JSON, and nosniff keeps a browser from rendering it as
	// markup, so the payload is data and never a script.
	c.GetJSON("/api/posts").AssertOK().
		AssertHeaderContains("Content-Type", "application/json").
		AssertHeader("X-Content-Type-Options", "nosniff").
		AssertJSONPath("data.0.title", payload)
	c.GetJSON("/api/posts/"+itoa(post.ID)).AssertOK().
		AssertHeaderContains("Content-Type", "application/json").
		AssertHeader("X-Content-Type-Options", "nosniff").
		AssertJSONPath("content", payload)
}

func TestTheApiIgnoresHostileFilterText(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	tests.Post(c, writer)

	for _, query := range []string{
		"?q=%27+union+select+password+from+users--",
		"?category=1+or+1%3D1",
		"?tag=%27+or+%271%27%3D%271",
		"?per_page=1%3B+drop+table+users",
	} {
		c.GetJSON("/api/posts" + query).AssertSuccessful()
	}
	c.AssertDatabaseHas("users", db.Values{"email": tests.AdminEmail})
}
