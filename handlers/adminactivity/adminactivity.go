// Package adminactivity shows the activity log.
package adminactivity

import (
	"time"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support"
)

// Row is one line of the log.
type Row struct {
	ID          int64     `json:"id"`
	Action      string    `json:"action"`
	Description string    `json:"description"`
	User        string    `json:"user"`
	IP          string    `json:"ip"`
	UserAgent   string    `json:"user_agent"`
	CreatedAt   time.Time `json:"created_at"`
}

// scopes are the groups of actions the filter offers.
var scopes = map[string]bool{
	"auth": true, "post": true, "page": true, "media": true,
	"category": true, "tag": true, "user": true, "role": true, "settings": true,
}

// Index lists the log, newest first.
func Index(r *web.Request) *web.Response {
	q := support.Clean(support.Query(r, "q"), 80)
	scope := support.Query(r, "scope")
	if !scopes[scope] {
		scope = ""
	}

	query := model.Query[models.ActivityLog]().With("user").OrderByDesc("id")
	if scope != "" {
		query = query.WhereLike("action", scope+".%", false)
	}
	if q != "" {
		pattern := support.Contains(q)
		query = query.WhereGroup(func(g *model.Builder[models.ActivityLog]) *model.Builder[models.ActivityLog] {
			return g.WhereLike("description", pattern, false).OrWhereLike("ip", pattern, false)
		})
	}
	paginator, err := query.Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: "Log aktivitas"})

	return inertia.Render("Admin/Activity/Index", inertia.Props{
		"logs": support.Convert(paginator, func(l models.ActivityLog) Row {
			row := Row{ID: l.ID, Action: l.Action, Description: l.Description, User: "Sistem", IP: l.IP, CreatedAt: l.CreatedAt}
			if l.User != nil {
				row.User = l.User.Name
			}
			if l.UserAgent != nil {
				row.UserAgent = *l.UserAgent
			}

			return row
		}),
		"filters": map[string]string{"q": q, "scope": scope},
	})
}
