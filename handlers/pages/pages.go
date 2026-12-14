// Package pages renders the public static pages, such as "Tentang".
package pages

import (
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/present"
)

// Show renders a published page. A draft is only shown, as a preview, to a
// signed-in user who manages pages.
func Show(r *web.Request) *web.Response {
	page, err := model.Query[models.Page]().WhereEq("slug", strings.ToLower(r.PathValue("slug"))).First(r)
	if err != nil {
		return web.Fail(err)
	}

	meta := head.Head{Title: page.Title, Canonical: head.CurrentURL()}
	if page.MetaDescription != nil {
		meta.Description = *page.MetaDescription
	}
	preview := false
	if page.Status != models.StatusPublished {
		user := models.CurrentUser(r)
		if user == nil || !user.Access.Can(models.PermPagesManage) || !auth.Check(r) {
			return web.Abort(http.StatusNotFound)
		}
		preview = true
		meta.Robots = "noindex, nofollow"
	}
	head.Merge(r, meta)

	return inertia.Render("Page", inertia.Props{
		"page": present.PageDetail{
			ID: page.ID, Title: page.Title, Slug: page.Slug, Content: page.Content,
			UpdatedAt: page.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"), Description: page.MetaDescription,
		},
		"preview": preview,
	})
}
