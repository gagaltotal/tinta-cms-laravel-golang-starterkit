package models

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Setting is one row of the key-value settings table.
type Setting struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Value     *string   `json:"value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Setting names. Only these names can be written from the settings form.
const (
	SettingSiteName          = "site_name"
	SettingTagline           = "site_tagline"
	SettingDescription       = "site_description"
	SettingAllowRegistration = "allow_registration"
	SettingPostsPerPage      = "posts_per_page"
	SettingFooterText        = "footer_text"
	SettingLogo              = "logo"
	SettingFavicon           = "favicon"
)

// The built-in favicon, shipped in public/. It is used until an admin picks
// one, and again whenever the picture they picked is deleted from the library.
const (
	DefaultFavicon     = "/favicon.svg"
	DefaultFaviconMime = "image/svg+xml"
)

// SiteSettings is what the templates need on every page.
type SiteSettings struct {
	Name              string `json:"name"`
	Tagline           string `json:"tagline"`
	Description       string `json:"description"`
	AllowRegistration bool   `json:"allow_registration"`
	PostsPerPage      int    `json:"posts_per_page"`
	FooterText        string `json:"footer_text"`

	// Branding. The settings table only stores which library image the admin
	// picked; LoadSettings turns those IDs into the URLs and the mime type. An
	// empty LogoURL means the built-in mark is drawn, and FaviconURL falls back
	// to DefaultFavicon.
	LogoID      *int64 `json:"logo_id"`
	LogoURL     string `json:"logo_url"`
	FaviconID   *int64 `json:"favicon_id"`
	FaviconURL  string `json:"favicon_url"`
	FaviconMime string `json:"favicon_mime"`
}

// DefaultSettings are used until an admin saves the settings form.
func DefaultSettings(appName string) SiteSettings {
	if appName == "" {
		appName = "Tinta"
	}

	return SiteSettings{
		Name:              appName,
		Tagline:           "Tulisan yang diurus dengan tenang.",
		Description:       "Blog dan CMS ringan yang dibangun dengan Laravel Go, React, dan Tailwind CSS.",
		AllowRegistration: false,
		PostsPerPage:      9,
		FooterText:        "Dibuat dengan Laravel Go.",
		FaviconURL:        DefaultFavicon,
		FaviconMime:       DefaultFaviconMime,
	}
}

// LoadSettings reads the settings, falling back to the defaults.
func LoadSettings(ctx context.Context, appName string) (SiteSettings, error) {
	settings := DefaultSettings(appName)

	rows, err := model.Query[Setting]().Get(ctx)
	if err != nil {
		return settings, err
	}
	ids := map[string]int64{}
	for _, row := range rows {
		if row.Value == nil {
			continue
		}
		value := *row.Value
		switch row.Name {
		case SettingSiteName:
			settings.Name = value
		case SettingTagline:
			settings.Tagline = value
		case SettingDescription:
			settings.Description = value
		case SettingAllowRegistration:
			settings.AllowRegistration = value == "1"
		case SettingPostsPerPage:
			if n, err := strconv.Atoi(value); err == nil && n >= 3 && n <= 48 {
				settings.PostsPerPage = n
			}
		case SettingFooterText:
			settings.FooterText = value
		case SettingLogo, SettingFavicon:
			if n, err := strconv.ParseInt(value, 10, 64); err == nil && n > 0 {
				ids[row.Name] = n
			}
		}
	}
	if err := resolveBranding(ctx, &settings, ids); err != nil {
		return settings, err
	}

	return settings, nil
}

// resolveBranding looks the picked images up and fills in their addresses. A
// picture that has since been deleted from the library falls back to the
// built-in mark, so the header and the favicon never break.
func resolveBranding(ctx context.Context, settings *SiteSettings, ids map[string]int64) error {
	if len(ids) == 0 {
		return nil
	}
	found, err := model.Query[Media]().WhereIn("id", slices.Sorted(maps.Values(ids))).Get(ctx)
	if err != nil {
		return err
	}
	media := make(map[int64]Media, len(found))
	for _, image := range found {
		media[image.ID] = image
	}
	if image, ok := media[ids[SettingLogo]]; ok {
		id := image.ID
		settings.LogoID, settings.LogoURL = &id, image.URL()
	}
	if image, ok := media[ids[SettingFavicon]]; ok {
		id := image.ID
		settings.FaviconID, settings.FaviconURL = &id, image.URL()
		settings.FaviconMime = image.MimeType
	}

	return nil
}

// SaveSettings writes settings as rows, inserting or updating each one.
func SaveSettings(ctx context.Context, s SiteSettings) error {
	registration := "0"
	if s.AllowRegistration {
		registration = "1"
	}
	values := map[string]string{
		SettingSiteName:          s.Name,
		SettingTagline:           s.Tagline,
		SettingDescription:       s.Description,
		SettingAllowRegistration: registration,
		SettingPostsPerPage:      strconv.Itoa(s.PostsPerPage),
		SettingFooterText:        s.FooterText,
		SettingLogo:              brandID(s.LogoID),
		SettingFavicon:           brandID(s.FaviconID),
	}

	for name, value := range values {
		// One row at a time, so the code runs the same on MySQL and MariaDB.
		if _, _, err := model.UpdateOrCreate[Setting](ctx, db.Values{"name": name}, db.Values{"value": value}); err != nil {
			return err
		}
	}

	return nil
}

// brandID writes a picked image as "0" or its ID, so "clear the logo" and
// "never picked one" are stored the same way.
func brandID(id *int64) string {
	if id == nil || *id <= 0 {
		return "0"
	}

	return strconv.FormatInt(*id, 10)
}

// ActivityLog records who did what. Rows are only ever inserted.
type ActivityLog struct {
	ID          int64     `json:"id"`
	UserID      *int64    `json:"user_id"`
	Action      string    `json:"action"`
	SubjectType *string   `json:"subject_type"`
	SubjectID   *int64    `json:"subject_id"`
	Description string    `json:"description"`
	IP          string    `json:"ip"`
	UserAgent   *string   `json:"user_agent"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	User *User `json:"-" model:"belongs_to"`
}
