// Package services holds the application's own configuration and dependencies.
package services

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

// DefaultAdminPassword is the password of the seeded admin when
// CMS_ADMIN_PASSWORD is not set. The seeder refuses to use it in production.
const DefaultAdminPassword = "Admin#2026-Tinta"

// Services carries the CMS settings read from the environment.
type Services struct {
	// AdminName, AdminEmail and AdminPassword describe the seeded Super Admin.
	AdminName     string
	AdminEmail    string
	AdminPassword string
	// SeedDemo seeds demo users and demo content outside production.
	SeedDemo bool

	// CSPReportOnly sends the Content-Security-Policy as report-only.
	CSPReportOnly bool
	// CSPImgSources lists extra origins allowed in img-src.
	CSPImgSources []string
	// HSTS enables Strict-Transport-Security on HTTPS requests.
	HSTS bool
}

// New builds the services from the environment.
func New(env *config.Env, app *laravel.App) Services {
	return Services{
		AdminName:     env.String("CMS_ADMIN_NAME", "Administrator"),
		AdminEmail:    strings.ToLower(strings.TrimSpace(env.String("CMS_ADMIN_EMAIL", "admin@example.com"))),
		AdminPassword: env.String("CMS_ADMIN_PASSWORD", DefaultAdminPassword),
		SeedDemo:      env.Bool("CMS_SEED_DEMO", true),
		CSPReportOnly: env.Bool("CMS_CSP_REPORT_ONLY", false),
		CSPImgSources: env.List("CMS_CSP_IMG_SOURCES"),
		HSTS:          env.Bool("CMS_HSTS", true),
	}
}

// From returns the services of the running application.
func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
