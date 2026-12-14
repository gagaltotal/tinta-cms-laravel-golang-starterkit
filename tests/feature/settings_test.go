package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

// libraryImage stores one image in the media library.
func libraryImage(c *laraveltest.Client, name string) models.Media {
	media := models.Media{Path: "uploads/" + name, OriginalName: name, MimeType: "image/png", Size: 128}
	if err := model.Create(c.Context(), &media); err != nil {
		panic("tests: " + err.Error())
	}

	return media
}

// saveSettings puts the settings form through the admin route and returns the
// answer, so each test can assert how it went.
func saveSettings(c *laraveltest.Client, extra url.Values) *webtest.Response {
	form := url.Values{
		"name": {"Tinta"}, "tagline": {"Slogan"}, "description": {"Deskripsi"},
		"posts_per_page": {"9"}, "footer_text": {"Kaki"},
	}
	for key, values := range extra {
		form[key] = values
	}

	return c.WithHeader("Accept", "application/json").From("/admin/settings").Put("/admin/settings", form)
}

func TestTheSiteUsesTheBuiltInMarkAndFaviconUntilAnAdminPicksOne(t *testing.T) {
	c := tests.New(t)

	c.Get("/").AssertOK().
		AssertProp("site.logo_url", "").
		AssertProp("site.favicon_url", models.DefaultFavicon).
		AssertSee(`rel="icon"`).
		AssertSee(models.DefaultFavicon)
}

func TestAnAdminCanPickAHeaderLogoAndAFavicon(t *testing.T) {
	c := tests.New(t)
	tests.Login(c, tests.AdminEmail, tests.AdminPassword)
	logo, favicon := libraryImage(c, "logo.png"), libraryImage(c, "ikon.png")

	saveSettings(c, url.Values{"logo_id": {itoa(logo.ID)}, "favicon_id": {itoa(favicon.ID)}}).AssertRedirectBack()

	c.Get("/admin/settings").AssertOK().
		AssertProp("site.logo_url", logo.URL()).
		AssertProp("site.favicon_url", favicon.URL()).
		AssertProp("site.favicon_mime", "image/png")
	c.Get("/").AssertOK().
		AssertProp("site.logo_url", logo.URL()).
		AssertSee(favicon.URL()).
		AssertDontSeeHTML(`href="` + models.DefaultFavicon + `"`)
}

func TestABrandingPictureThatIsDeletedFallsBackToTheBuiltInOne(t *testing.T) {
	c := tests.New(t)
	tests.Login(c, tests.AdminEmail, tests.AdminPassword)
	picked := libraryImage(c, "logo.png")

	saveSettings(c, url.Values{"logo_id": {itoa(picked.ID)}}).AssertRedirectBack()
	c.Get("/").AssertOK().AssertProp("site.logo_url", picked.URL())

	if err := model.Delete(c.Context(), &picked); err != nil {
		t.Fatal(err)
	}
	c.Get("/").AssertOK().
		AssertProp("site.logo_url", "").
		AssertProp("site.favicon_url", models.DefaultFavicon)
}

func TestAnImageThatIsNotInTheLibraryIsRefused(t *testing.T) {
	c := tests.New(t)
	tests.Login(c, tests.AdminEmail, tests.AdminPassword)

	saveSettings(c, url.Values{"logo_id": {"999999"}}).AssertUnprocessable()

	c.Get("/admin/settings").AssertOK().AssertProp("site.logo_url", "")
}
