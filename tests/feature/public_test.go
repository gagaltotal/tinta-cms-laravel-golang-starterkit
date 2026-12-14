package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestTheHomePageListsOnlyPostsVisitorsMayRead(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	tests.Post(c, writer, func(p *models.Post) { p.Title, p.Slug = "Terbit", "terbit" })
	tests.Post(c, writer, func(p *models.Post) {
		p.Title, p.Slug, p.Status, p.PublishedAt = "Draf", "draf", models.StatusDraft, nil
	})
	future := time.Now().Add(48 * time.Hour)
	tests.Post(c, writer, func(p *models.Post) { p.Title, p.Slug, p.PublishedAt = "Terjadwal", "terjadwal", &future })

	c.Get("/").AssertOK().AssertInertia("Home").
		AssertProp("total", 1).
		AssertProp("featured.title", "Terbit")
}

func TestADraftOrScheduledPostIsNotFoundForVisitors(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	tests.Post(c, writer, func(p *models.Post) { p.Slug, p.Status, p.PublishedAt = "rahasia", models.StatusDraft, nil })
	future := time.Now().Add(48 * time.Hour)
	tests.Post(c, writer, func(p *models.Post) { p.Slug, p.Title, p.PublishedAt = "nanti", "Nanti", &future })

	c.Get("/blog/rahasia").AssertNotFound()
	c.Get("/blog/nanti").AssertNotFound()
}

func TestAWriterCanPreviewTheirOwnDraftButNotSomeoneElses(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	other := tests.UserWithRole(c, "author")
	tests.Post(c, writer, func(p *models.Post) { p.Slug, p.Status, p.PublishedAt = "draf-saya", models.StatusDraft, nil })
	tests.Post(c, other, func(p *models.Post) { p.Slug, p.Status, p.PublishedAt = "draf-dia", models.StatusDraft, nil })

	tests.Login(c, writer.Email, tests.UserPassword)
	c.Get("/blog/draf-saya").AssertOK().AssertProp("preview", true)
	c.Get("/blog/draf-dia").AssertNotFound()
}

func TestSearchTreatsPercentAndUnderscoreAsPlainCharacters(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	tests.Post(c, writer, func(p *models.Post) { p.Title, p.Slug = "Diskon 50% hari ini", "diskon" })
	tests.Post(c, writer, func(p *models.Post) { p.Title, p.Slug = "Diskon 500 hari ini", "lima-ratus" })

	c.Get("/blog?q=50%25").AssertOK().AssertProp("posts.meta.total", 1)
	c.Get("/blog?q=%25").AssertOK().AssertProp("posts.meta.total", 1)
	c.Get("/blog?q=_").AssertOK().AssertProp("posts.meta.total", 0)
}

func TestUnknownCategoriesAndTagsAreNotFound(t *testing.T) {
	c := tests.New(t)

	c.Get("/blog?category=tidak-ada").AssertNotFound()
	c.Get("/blog?tag=tidak-ada").AssertNotFound()
}

func TestThePostPageNeverShowsTheAuthorsEmail(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	post := tests.Post(c, writer)

	c.Get(fmt.Sprintf("/blog/%s", post.Slug)).AssertOK().
		AssertPropMissing("post.author.email").
		AssertDontSee(writer.Email)
}

func TestTheFeedSitemapAndRobotsAreServed(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	tests.Post(c, writer, func(p *models.Post) { p.Title = "Dalam Umpan" })

	c.Get("/feed.xml").AssertOK().AssertSee("<rss").AssertSee("Dalam Umpan")
	c.Get("/sitemap.xml").AssertOK().AssertSee("/blog/tulisan-uji")
	c.Get("/robots.txt").AssertOK().AssertSee("Disallow: /admin")
}

func TestPagesAreShownOnlyOnceTheyArePublished(t *testing.T) {
	c := tests.New(t)
	root := tests.UserWithRole(c, "administrator")
	if err := model.Create(c.Context(), &models.Page{UserID: root.ID, Title: "Tentang", Slug: "tentang", Content: "Halo", Status: models.StatusPublished}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(c.Context(), &models.Page{UserID: root.ID, Title: "Rahasia", Slug: "rahasia", Content: "Halo", Status: models.StatusDraft}); err != nil {
		t.Fatal(err)
	}

	c.Get("/p/tentang").AssertOK().AssertInertia("Page")
	c.Get("/p/rahasia").AssertNotFound()
}
