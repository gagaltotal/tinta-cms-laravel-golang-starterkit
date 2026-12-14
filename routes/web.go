package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/adminactivity"
	"app/handlers/admincategories"
	"app/handlers/adminmedia"
	"app/handlers/adminpages"
	"app/handlers/adminpermissions"
	"app/handlers/adminposts"
	"app/handlers/adminroles"
	"app/handlers/adminsettings"
	"app/handlers/admintags"
	"app/handlers/adminusers"
	"app/handlers/blog"
	"app/handlers/dashboard"
	"app/handlers/feed"
	"app/handlers/home"
	"app/handlers/pages"
	"app/handlers/passwords"
	"app/handlers/profile"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/models"
	"app/policies"
	"app/security"
)

// Web registers the public site, the account pages, and the admin area.
func Web(route *routing.Router, cfg *config.Config) {
	slug := routing.Matches(`[A-Za-z0-9-]+`)

	// The public site.
	route.Middleware(middleware.ThrottlePerMinute(240).WithBucket("site")).Group(func(route *routing.Router) {
		route.Get("/", home.Show).Name("home")
		route.Get("/blog", blog.Index).Name("blog.index")
		route.Get("/blog/{slug}", blog.Show).Name("blog.show").Where("slug", slug)
		route.Get("/p/{slug}", pages.Show).Name("pages.show").Where("slug", slug)
		route.Get("/feed.xml", feed.RSS).Name("feed")
		route.Get("/sitemap.xml", feed.Sitemap)
		route.Get("/robots.txt", feed.Robots)
	})

	// Sign-in, sign-up and password reset: guests only, and throttled.
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Middleware(middleware.ThrottlePerMinute(20).WithBucket("login"))
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store).Middleware(middleware.ThrottlePerHour(10).WithBucket("register"))
		route.Get("/forgot-password", passwords.ShowForgotPassword).Name("password.request")
		route.Post("/forgot-password", passwords.SendResetLink).Middleware(middleware.ThrottlePerHour(6).WithBucket("forgot"))
		route.Get("/reset-password/{token}", passwords.ShowResetPassword).Name("password.reset")
		route.Post("/reset-password", passwords.ResetPassword).Middleware(middleware.ThrottlePerHour(10).WithBucket("reset"))
	})
	route.Post("/logout", sessions.Destroy).Name("logout").Middleware(auth.Authenticate{})

	// The admin area: signed in, with the admin.access permission. Every route
	// below also names the permission it needs.
	admin := route.
		Middleware(auth.Authenticate{}, policies.Needs(models.PermAdminAccess), security.EncryptHistory{},
			middleware.ThrottlePerMinute(300).WithBucket("admin")).
		WithHead(head.Head{Robots: "noindex, nofollow"})

	admin.Group(func(route *routing.Router) {
		route.Get("/admin", dashboard.Show).Name("dashboard")

		route.Get("/admin/profile", profile.Edit)
		route.Put("/admin/profile", profile.Update)
		route.Put("/admin/profile/password", profile.UpdatePassword).Middleware(middleware.ThrottlePerHour(10).WithBucket("password"))

		// Posts: the handlers check ownership, so the routes only ask for the
		// permission to create.
		route.Get("/admin/posts", adminposts.Index)
		route.Get("/admin/posts/create", adminposts.Create).Middleware(policies.Needs(models.PermPostsCreate))
		route.Post("/admin/posts", adminposts.Store).Middleware(policies.Needs(models.PermPostsCreate))
		route.Get("/admin/posts/{post}/edit", adminposts.Edit)
		route.Put("/admin/posts/{post}", adminposts.Update)
		route.Delete("/admin/posts/{post}", adminposts.Destroy)
	})

	admin.Middleware(policies.Needs(models.PermCategoriesManage)).Group(func(route *routing.Router) {
		route.Get("/admin/categories", admincategories.Index)
		route.Post("/admin/categories", admincategories.Store)
		route.Put("/admin/categories/{category}", admincategories.Update)
		route.Delete("/admin/categories/{category}", admincategories.Destroy)
	})

	admin.Middleware(policies.Needs(models.PermTagsManage)).Group(func(route *routing.Router) {
		route.Get("/admin/tags", admintags.Index)
		route.Post("/admin/tags", admintags.Store)
		route.Put("/admin/tags/{tag}", admintags.Update)
		route.Delete("/admin/tags/{tag}", admintags.Destroy)
	})

	admin.Middleware(policies.Needs(models.PermPagesManage)).Group(func(route *routing.Router) {
		route.Get("/admin/pages", adminpages.Index)
		route.Get("/admin/pages/create", adminpages.Create)
		route.Post("/admin/pages", adminpages.Store)
		route.Get("/admin/pages/{page}/edit", adminpages.Edit)
		route.Put("/admin/pages/{page}", adminpages.Update)
		route.Delete("/admin/pages/{page}", adminpages.Destroy)
	})

	admin.Group(func(route *routing.Router) {
		route.Get("/admin/media", adminmedia.Index).Middleware(policies.Needs(models.PermMediaView))
		route.Get("/admin/media/picker", adminmedia.Picker).Middleware(policies.Needs(models.PermMediaView))
		route.Post("/admin/media", adminmedia.Store).
			Middleware(policies.Needs(models.PermMediaUpload), middleware.ThrottlePerMinute(60).WithBucket("uploads")).
			Limits(web.Limits{Uploads: 12 << 20})
		route.Put("/admin/media/{media}", adminmedia.Update).Middleware(policies.Needs(models.PermMediaUpload))
		route.Delete("/admin/media/{media}", adminmedia.Destroy).Middleware(policies.Needs(models.PermMediaDelete))
	})

	admin.Group(func(route *routing.Router) {
		route.Get("/admin/users", adminusers.Index).Middleware(policies.Needs(models.PermUsersView))
		route.Get("/admin/users/create", adminusers.Create).Middleware(policies.Needs(models.PermUsersCreate))
		route.Post("/admin/users", adminusers.Store).Middleware(policies.Needs(models.PermUsersCreate))
		route.Get("/admin/users/{user}/edit", adminusers.Edit).Middleware(policies.Needs(models.PermUsersEdit))
		route.Put("/admin/users/{user}", adminusers.Update).Middleware(policies.Needs(models.PermUsersEdit))
		route.Delete("/admin/users/{user}", adminusers.Destroy).Middleware(policies.Needs(models.PermUsersDelete))
	})

	admin.Middleware(policies.Needs(models.PermRolesManage)).Group(func(route *routing.Router) {
		route.Get("/admin/roles", adminroles.Index)
		route.Get("/admin/roles/create", adminroles.Create)
		route.Post("/admin/roles", adminroles.Store)
		route.Get("/admin/roles/{role}/edit", adminroles.Edit)
		route.Put("/admin/roles/{role}", adminroles.Update)
		route.Delete("/admin/roles/{role}", adminroles.Destroy)

		// The permissions a role may hold. Editing the list itself is limited
		// to Super Admins inside the handlers.
		route.Get("/admin/roles/permissions", adminpermissions.Index)
		route.Get("/admin/roles/permissions/create", adminpermissions.Create)
		route.Post("/admin/roles/permissions", adminpermissions.Store)
		route.Get("/admin/roles/permissions/{permission}/edit", adminpermissions.Edit)
		route.Put("/admin/roles/permissions/{permission}", adminpermissions.Update)
		route.Delete("/admin/roles/permissions/{permission}", adminpermissions.Destroy)
	})

	admin.Middleware(policies.Needs(models.PermSettingsManage)).Group(func(route *routing.Router) {
		route.Get("/admin/settings", adminsettings.Edit)
		route.Put("/admin/settings", adminsettings.Update)
	})

	admin.Middleware(policies.Needs(models.PermActivityView)).Group(func(route *routing.Router) {
		route.Get("/admin/activity", adminactivity.Index)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
