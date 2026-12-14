// Package feed serves the RSS feed, the sitemap and robots.txt.
package feed

import (
	"encoding/xml"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const cacheControl = "public, max-age=600"

func baseURL(r *web.Request) string {
	if url := strings.TrimRight(config.From(r).App.URL, "/"); url != "" {
		return url
	}

	return "http://localhost:8000"
}

type rss struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Atom    string     `xml:"xmlns:atom,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title         string    `xml:"title"`
	Link          string    `xml:"link"`
	Description   string    `xml:"description"`
	Language      string    `xml:"language"`
	LastBuildDate string    `xml:"lastBuildDate"`
	AtomLink      atomLink  `xml:"atom:link"`
	Items         []rssItem `xml:"item"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	PubDate     string `xml:"pubDate"`
	Description string `xml:"description"`
	Category    string `xml:"category,omitempty"`
}

// RSS serves the latest posts as an RSS 2.0 feed.
func RSS(r *web.Request) *web.Response {
	settings, err := models.LoadSettings(r, config.From(r).App.Name)
	if err != nil {
		return web.Fail(err)
	}
	posts, err := models.LivePosts(r).With("category").Latest("published_at").Limit(30).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	base := baseURL(r)
	channel := rssChannel{
		Title:         settings.Name,
		Link:          base,
		Description:   settings.Description,
		Language:      "id",
		LastBuildDate: time.Now().UTC().Format(time.RFC1123Z),
		AtomLink:      atomLink{Href: base + "/feed.xml", Rel: "self", Type: "application/rss+xml"},
	}
	for _, post := range posts {
		item := rssItem{
			Title: post.Title,
			Link:  base + "/blog/" + post.Slug,
			GUID:  base + "/blog/" + post.Slug,
		}
		if post.PublishedAt != nil {
			item.PubDate = post.PublishedAt.UTC().Format(time.RFC1123Z)
		}
		if post.Excerpt != nil {
			item.Description = *post.Excerpt
		}
		if post.Category != nil {
			item.Category = post.Category.Name
		}
		channel.Items = append(channel.Items, item)
	}

	body, err := xml.MarshalIndent(rss{Version: "2.0", Atom: "http://www.w3.org/2005/Atom", Channel: channel}, "", "  ")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(xml.Header+string(body)).
		WithHeader("Content-Type", "application/rss+xml; charset=utf-8").
		WithHeader("Cache-Control", cacheControl)
}

type urlSet struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

// Sitemap lists every public page for search engines.
func Sitemap(r *web.Request) *web.Response {
	base := baseURL(r)
	set := urlSet{Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	set.URLs = append(set.URLs, sitemapURL{Loc: base + "/"}, sitemapURL{Loc: base + "/blog"})

	posts, err := models.LivePosts(r).Latest("published_at").Limit(5000).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, post := range posts {
		set.URLs = append(set.URLs, sitemapURL{Loc: base + "/blog/" + post.Slug, LastMod: post.UpdatedAt.UTC().Format("2006-01-02")})
	}

	pages, err := model.Query[models.Page]().WhereEq("status", models.StatusPublished).Limit(500).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, page := range pages {
		set.URLs = append(set.URLs, sitemapURL{Loc: base + "/p/" + page.Slug, LastMod: page.UpdatedAt.UTC().Format("2006-01-02")})
	}

	body, err := xml.MarshalIndent(set, "", "  ")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(xml.Header+string(body)).
		WithHeader("Content-Type", "application/xml; charset=utf-8").
		WithHeader("Cache-Control", cacheControl)
}

// Robots keeps crawlers out of the admin area and points them at the sitemap.
func Robots(r *web.Request) *web.Response {
	body := "User-agent: *\n" +
		"Disallow: /admin\n" +
		"Disallow: /login\n" +
		"Disallow: /register\n" +
		"Disallow: /forgot-password\n" +
		"Disallow: /reset-password\n" +
		"Allow: /\n\n" +
		"Sitemap: " + baseURL(r) + "/sitemap.xml\n"

	return web.Text(body).
		WithHeader("Content-Type", "text/plain; charset=utf-8").
		WithHeader("Cache-Control", cacheControl)
}
