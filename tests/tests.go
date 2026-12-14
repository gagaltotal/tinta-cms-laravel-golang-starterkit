// Package tests holds the helpers every test uses.
package tests

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/bootstrap"
	"app/database/factories"
	"app/models"
)

// New starts the application for one test, on a fresh copy of the database that
// already holds the permissions, the roles, and the seeded Super Admin
// (admin@example.com, password AdminPassword).
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",

			"CMS_ADMIN_EMAIL":    AdminEmail,
			"CMS_ADMIN_PASSWORD": AdminPassword,
			"CMS_SEED_DEMO":      "false",
		}),
		laraveltest.RefreshDatabase,
		laraveltest.SeedOnce("database"),
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}

// The seeded Super Admin.
const (
	AdminEmail    = "admin@example.com"
	AdminPassword = "Test#Admin-2026-Kuat"
)

// UserPassword is the password the user factory gives every user.
const UserPassword = "password"

// Login signs in through the login form, as a browser would.
func Login(c *laraveltest.Client, email, password string) *laraveltest.Client {
	c.Post("/login", url.Values{"email": {email}, "password": {password}})

	return c
}

// UserWithRole creates a user who holds the role with the slug.
func UserWithRole(c *laraveltest.Client, slug string, change ...func(*models.User)) models.User {
	user := c.Create(factories.User, change...)
	role, err := model.Query[models.Role]().WhereEq("slug", slug).First(c.Context())
	if err != nil {
		panic("tests: role " + slug + " is missing: " + err.Error())
	}
	if err := model.Attach(c.Context(), &user, "roles", role.ID); err != nil {
		panic("tests: " + err.Error())
	}

	return user
}

// Post creates a post written by the author. By default it is published an
// hour ago.
func Post(c *laraveltest.Client, author models.User, change ...func(*models.Post)) models.Post {
	published := time.Now().Add(-time.Hour)
	post := models.Post{
		UserID: author.ID, Title: "Tulisan uji", Slug: "tulisan-uji", Content: "Isi tulisan uji.",
		Status: models.StatusPublished, PublishedAt: &published, ReadingMinutes: 1,
	}
	for _, apply := range change {
		apply(&post)
	}
	if err := model.Create(c.Context(), &post); err != nil {
		panic("tests: " + err.Error())
	}

	return post
}
