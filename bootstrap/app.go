package bootstrap

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/models"
	"app/present"
	"app/resources"
	"app/routes"
	"app/security"
	"app/services"
)

// trustedProxies holds TRUSTED_PROXIES, read while the configuration loads.
var trustedProxies []string

// Options describes the application to Laravel.
func Options() laravel.Options {
	return laravel.Options{
		Configure: func(_ *config.Config, env *config.Env) {
			trustedProxies = env.List("TRUSTED_PROXIES")
		},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Behind a reverse proxy, trust its X-Forwarded-* headers so the
			// visitor's real address (for rate limits and the audit log) and
			// https are known. Left empty, the headers are ignored.
			if len(trustedProxies) > 0 {
				m.Proxies = trustedProxies
			}

			// CSP nonce and security headers on every response.
			m.Global.Append(security.Headers{})

			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		// Passwords need 12+ characters with upper and lower case, numbers,
		// and symbols. The forms phrase the message in Indonesian.
		Password: rule.Password.Min(12).Letters().MixedCase().Numbers().Symbols(),

		Head: head.Config{
			Defaults: head.Head{
				Type:        "website",
				TwitterCard: "summary_large_image",
				Canonical:   head.CurrentURL(),
				Feeds:       []head.Feed{head.RSS("/feed.xml", "Umpan RSS")},
			},
		},

		Drivers:    []db.Driver{mysql.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},

		Commands: commands.All,

		Services: laravel.BuildServices(services.New),
	}
}

// share gives every page the site settings, the signed-in user and their
// permissions. Only what the interface needs is sent: never the password hash,
// never other users' details.
func share(r *web.Request) (inertia.Props, error) {
	settings, err := models.LoadSettings(r, config.From(r).App.Name)
	if err != nil {
		return nil, err
	}

	// The favicon is the one link the head owns, so a favicon picked in the
	// settings replaces the built-in one everywhere it is rendered.
	head.Merge(r, head.Head{
		Icons: []head.Icon{{Href: settings.FaviconURL, Rel: "icon", Type: settings.FaviconMime}},
	})

	props := inertia.Props{
		"site":        settings,
		"auth":        nil,
		"footerPages": inertia.Lazy(footerPages),
	}
	if user := models.CurrentUser(r); user != nil {
		props["auth"] = map[string]any{
			"user": map[string]any{
				"id":       user.ID,
				"name":     user.Name,
				"email":    user.Email,
				"initials": user.Initials(),
				"roles":    user.Access.RoleNames,
			},
			"permissions": user.Access.List(),
		}
	}

	return props, nil
}

func footerPages(ctx context.Context) ([]present.NavPage, error) {
	pages, err := model.Query[models.Page]().
		WhereEq("status", models.StatusPublished).
		OrderBy("title").
		Limit(6).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	links := make([]present.NavPage, 0, len(pages))
	for _, page := range pages {
		links = append(links, present.NavPage{Title: page.Title, Slug: page.Slug})
	}

	return links, nil
}
