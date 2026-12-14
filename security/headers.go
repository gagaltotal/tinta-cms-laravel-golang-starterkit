// Package security adds the browser-facing protections: a Content-Security-Policy
// with a fresh nonce for every request, and a set of hardening headers.
package security

import (
	"crypto/rand"
	"encoding/base64"
	"net/url"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/vite"
	"go.laravel.com/web"

	"app/services"
)

// Headers is global middleware. It gives the request a CSP nonce (the root view
// reads it with cspNonce) and sets the security headers on the response.
type Headers struct{}

// Handle implements web.Middleware.
func (Headers) Handle(r *web.Request, next web.Next) *web.Response {
	nonce := newNonce()
	r = r.WithContext(vite.WithCSPNonce(r.Context(), nonce))

	res := next(r)
	apply(r, res, nonce)

	return res
}

func apply(r *web.Request, res *web.Response, nonce string) {
	svc := services.From(r)
	cfg := config.From(r)
	production := cfg.App.Env == config.Production
	header := res.Header

	policyName := "Content-Security-Policy"
	if svc.CSPReportOnly {
		policyName = "Content-Security-Policy-Report-Only"
	}
	if header.Get(policyName) == "" {
		header.Set(policyName, policy(r, svc, nonce, production))
	}

	set(header, "X-Frame-Options", "DENY")
	set(header, "X-Content-Type-Options", "nosniff")
	set(header, "Referrer-Policy", "strict-origin-when-cross-origin")
	set(header, "Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=(), browsing-topics=()")
	set(header, "Cross-Origin-Opener-Policy", "same-origin")
	set(header, "Cross-Origin-Resource-Policy", "same-origin")
	set(header, "X-Permitted-Cross-Domain-Policies", "none")

	// Behind a proxy that ends TLS the request itself looks like plain HTTP, so
	// APP_URL decides as well. Browsers ignore HSTS they receive over HTTP.
	https := r.IsSecure() || strings.HasPrefix(cfg.App.URL, "https://")
	if svc.HSTS && production && https {
		set(header, "Strict-Transport-Security", "max-age=63072000; includeSubDomains")
	}

	if private(r.URL.Path) {
		// Pages with account or admin data must not sit in a shared cache or
		// come back from the browser's cache after sign-out.
		header.Set("Cache-Control", "no-store, private")
		header.Set("Pragma", "no-cache")
	}
}

// private reports whether a path serves account or admin pages.
func private(path string) bool {
	for _, prefix := range []string{"/admin", "/login", "/register", "/forgot-password", "/reset-password", "/logout"} {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}

	return false
}

func set(h interface{ Set(string, string) }, key, value string) {
	h.Set(key, value)
}

func policy(r *web.Request, svc *services.Services, nonce string, production bool) string {
	script := []string{"'self'", "'nonce-" + nonce + "'"}
	style := []string{"'self'", "'unsafe-inline'"}
	img := append([]string{"'self'", "data:", "blob:"}, svc.CSPImgSources...)
	font := []string{"'self'"}
	connect := []string{"'self'"}

	// While `npm run dev` is running, the browser loads scripts, styles, and
	// the hot-reload socket from the Vite dev server.
	if hot, ok := vite.From(r).HotURL(); ok && !production {
		if u, err := url.Parse(hot); err == nil && u.Host != "" {
			origin := u.Scheme + "://" + u.Host
			socket := "ws://" + u.Host
			if u.Scheme == "https" {
				socket = "wss://" + u.Host
			}
			script = append(script, origin)
			style = append(style, origin)
			font = append(font, origin)
			img = append(img, origin)
			connect = append(connect, origin, socket)
		}
	}

	directives := []string{
		"default-src 'self'",
		"script-src " + strings.Join(script, " "),
		"style-src " + strings.Join(style, " "),
		"img-src " + strings.Join(img, " "),
		"font-src " + strings.Join(font, " "),
		"connect-src " + strings.Join(connect, " "),
		"object-src 'none'",
		"base-uri 'self'",
		"form-action 'self'",
		"frame-ancestors 'none'",
		"frame-src 'none'",
		"manifest-src 'self'",
	}
	if production && (r.IsSecure() || strings.HasPrefix(config.From(r).App.URL, "https://")) {
		directives = append(directives, "upgrade-insecure-requests")
	}

	return strings.Join(directives, "; ")
}

func newNonce() string {
	buf := make([]byte, 18)
	if _, err := rand.Read(buf); err != nil {
		panic("security: no randomness available: " + err.Error())
	}

	return base64.StdEncoding.EncodeToString(buf)
}

// EncryptHistory asks Inertia to encrypt the page data it keeps in the
// browser's history, so the back button after sign-out shows nothing. The
// browser only offers encryption on secure connections, so plain HTTP skips it.
type EncryptHistory struct{}

// Handle implements web.Middleware.
func (EncryptHistory) Handle(r *web.Request, next web.Next) *web.Response {
	if r.IsSecure() {
		inertia.EncryptHistory(r, true)
	}

	return next(r)
}
