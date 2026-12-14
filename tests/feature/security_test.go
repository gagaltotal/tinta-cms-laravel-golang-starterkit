package feature_test

import (
	"context"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func toAny(values []string) []any {
	out := make([]any, len(values))
	for i, v := range values {
		out[i] = v
	}

	return out
}

func TestEveryResponseCarriesAContentSecurityPolicyWithAFreshNonce(t *testing.T) {
	c := tests.New(t)
	nonce := regexp.MustCompile(`'nonce-([^']+)'`)

	first := c.Get("/").Header.Get("Content-Security-Policy")
	second := c.Get("/").Header.Get("Content-Security-Policy")

	for _, policy := range []string{first, second} {
		for _, want := range []string{"default-src 'self'", "object-src 'none'", "frame-ancestors 'none'", "base-uri 'self'", "form-action 'self'"} {
			if !strings.Contains(policy, want) {
				t.Errorf("policy %q lacks %q", policy, want)
			}
		}
		if strings.Contains(policy, "'unsafe-eval'") {
			t.Errorf("policy %q allows eval", policy)
		}
	}
	a, b := nonce.FindStringSubmatch(first), nonce.FindStringSubmatch(second)
	if a == nil || b == nil || a[1] == b[1] {
		t.Fatalf("each response needs its own nonce, got %v and %v", a, b)
	}
}

func TestResponsesCarryTheHardeningHeaders(t *testing.T) {
	c := tests.New(t)

	c.Get("/").AssertOK().
		AssertHeader("X-Frame-Options", "DENY").
		AssertHeader("X-Content-Type-Options", "nosniff").
		AssertHeader("Referrer-Policy", "strict-origin-when-cross-origin").
		AssertHeader("Cross-Origin-Opener-Policy", "same-origin")
}

func TestAdminAndLoginPagesAreNeverCached(t *testing.T) {
	c := tests.New(t)

	if got := c.Get("/login").Header.Get("Cache-Control"); !strings.Contains(got, "no-store") {
		t.Errorf("/login Cache-Control = %q", got)
	}
	tests.Login(c, tests.AdminEmail, tests.AdminPassword)
	if got := c.Get("/admin").Header.Get("Cache-Control"); !strings.Contains(got, "no-store") {
		t.Errorf("/admin Cache-Control = %q", got)
	}
}

func TestHostileTextIsNeverRenderedAsMarkupByTheServer(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	payload := `<script>alert('xss')</script><img src=x onerror=alert(1)>`
	post := tests.Post(c, writer, func(p *models.Post) {
		p.Title, p.Slug, p.Content = payload, "xss", payload+"\n\n[x](javascript:alert(1))"
		p.Excerpt = &payload
	})

	body := c.Get("/blog/" + post.Slug).AssertOK()
	// The page data is JSON inside a non-executable script tag, with < escaped.
	body.AssertDontSeeHTML("<script>alert").AssertDontSeeHTML("<img src=x").AssertDontSeeHTML("</script><script")
	c.Get("/").AssertOK().AssertDontSeeHTML("<script>alert").AssertDontSeeHTML("<img src=x")
	c.Get("/blog").AssertOK().AssertDontSeeHTML("<script>alert").AssertDontSeeHTML("<img src=x")
}

func TestSortAndFilterParametersCannotReachTheDatabase(t *testing.T) {
	c := tests.New(t)
	tests.Login(c, tests.AdminEmail, tests.AdminPassword)

	for _, query := range []struct {
		path   string
		params url.Values
	}{
		{"/admin/posts", url.Values{"sort": {"id);drop table users;--"}, "dir": {"asc"}}},
		{"/admin/posts", url.Values{"sort": {"title desc,(select sleep(5))"}, "dir": {";--"}}},
		{"/admin/posts", url.Values{"category": {"1 or 1=1"}, "status": {"' or '1'='1"}}},
		{"/admin/users", url.Values{"sort": {"password"}, "role": {"1) union select 1,2,3--"}}},
		{"/admin/users", url.Values{"q": {"' or '1'='1"}}},
		{"/blog", url.Values{"q": {"' union select password from users--"}}},
	} {
		c.Get(query.path + "?" + query.params.Encode()).AssertOK()
	}
	c.AssertDatabaseHas("users", db.Values{"email": tests.AdminEmail})
}

func TestSortOnlyAcceptsKnownColumns(t *testing.T) {
	c := tests.New(t)
	tests.Login(c, tests.AdminEmail, tests.AdminPassword)

	c.Get("/admin/users?sort=password&dir=asc").AssertOK().AssertProp("filters.sort", "created")
	c.Get("/admin/users?sort=name&dir=sideways").AssertOK().AssertProp("filters.dir", "desc")
}

func TestUploadsAcceptImagesAndRefuseEverythingElse(t *testing.T) {
	c := tests.New(t)
	tests.Login(c, tests.AdminEmail, tests.AdminPassword)

	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89\x00\x00\x00\rIDATx\x9cc\xf8\xff\xff?\x00\x05\xfe\x02\xfe\xa7\x9a\xa0\xa0\x00\x00\x00\x00IEND\xaeB`\x82")
	c.From("/admin/media").Upload("/admin/media", nil, webtest.File{Field: "file", Name: "foto.png", Content: png}).AssertRedirect("/admin/media")
	count, err := countMedia(c)
	if err != nil || count != 1 {
		t.Fatalf("one image should be stored, got %d (%v)", count, err)
	}

	for name, content := range map[string][]byte{
		"shell.png":    []byte("<?php system($_GET['c']); ?>"),
		"vektor.svg":   []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`),
		"halaman.html": []byte("<script>alert(1)</script>"),
		"arsip.zip":    []byte("PK\x03\x04"),
	} {
		c.From("/admin/media").Upload("/admin/media", nil, webtest.File{Field: "file", Name: name, Content: content})
	}
	if count, err := countMedia(c); err != nil || count != 1 {
		t.Fatalf("no disguised file may be stored, got %d media (%v)", count, err)
	}
}

func countMedia(c interface{ Context() context.Context }) (int, error) {
	return model.Query[models.Media]().Count(c.Context())
}
