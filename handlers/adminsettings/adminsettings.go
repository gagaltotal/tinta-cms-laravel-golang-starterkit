// Package adminsettings edits the site settings.
package adminsettings

import (
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support"
)

// SettingsForm is the settings form.
type SettingsForm struct {
	Name              string `json:"name"`
	Tagline           string `json:"tagline"`
	Description       string `json:"description"`
	AllowRegistration bool   `json:"allow_registration"`
	PostsPerPage      int    `json:"posts_per_page"`
	FooterText        string `json:"footer_text"`
	LogoID            *int64 `json:"logo_id"`
	FaviconID         *int64 `json:"favicon_id"`
}

// Rules implements validation.Validator. The two branding fields are optional:
// leaving them out keeps (or clears) whatever is already stored.
func (f *SettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, support.Required, support.MaxChars(60)).Label("nama situs"),
		rule.Field(&f.Tagline, support.MaxChars(120)).Label("slogan"),
		rule.Field(&f.Description, support.MaxChars(300)).Label("deskripsi"),
		rule.Field(&f.PostsPerPage, rule.Between(3, 48).Message("Tulisan per halaman harus antara :min dan :max.")).Label("tulisan per halaman"),
		rule.Field(&f.FooterText, support.MaxChars(200)).Label("teks footer"),
		rule.Field(&f.LogoID, model.Exists[models.Media]("id").Message("Logo tidak ditemukan.")).Label("logo"),
		rule.Field(&f.FaviconID, model.Exists[models.Media]("id").Message("Favicon tidak ditemukan.")).Label("favicon"),
	)
}

// branding returns the two picked image IDs as they should be stored.
func (f *SettingsForm) branding() (*int64, *int64) {
	return positive(f.LogoID), positive(f.FaviconID)
}

// positive turns a zero or negative ID into nil, so "0" from the form means
// "use the built-in artwork".
func positive(id *int64) *int64 {
	if id == nil || *id <= 0 {
		return nil
	}

	return id
}

// Edit shows the form.
func Edit(r *web.Request) *web.Response {
	settings, err := models.LoadSettings(r, config.From(r).App.Name)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: "Pengaturan"})

	return inertia.Render("Admin/Settings/Edit", inertia.Props{"settings": settings})
}

// Update saves the settings.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[SettingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	logoID, faviconID := form.branding()
	settings := models.SiteSettings{
		Name:              strings.TrimSpace(form.Name),
		Tagline:           strings.TrimSpace(form.Tagline),
		Description:       strings.TrimSpace(form.Description),
		AllowRegistration: form.AllowRegistration,
		PostsPerPage:      form.PostsPerPage,
		FooterText:        strings.TrimSpace(form.FooterText),
		LogoID:            logoID,
		FaviconID:         faviconID,
	}
	if err := models.SaveSettings(r, settings); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{Action: "settings.updated", Description: "Memperbarui pengaturan situs"})
	support.Success(r, "Pengaturan disimpan.")

	return web.Back()
}
