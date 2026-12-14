// Package dashboard renders the admin home page.
package dashboard

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/adminposts"
	"app/models"
)

// Stats are the numbers on the dashboard tiles. A nil number is one the user
// may not see.
type Stats struct {
	Posts      int  `json:"posts"`
	Published  int  `json:"published"`
	Scheduled  int  `json:"scheduled"`
	Drafts     int  `json:"drafts"`
	Pages      *int `json:"pages"`
	Media      *int `json:"media"`
	Users      *int `json:"users"`
	Categories *int `json:"categories"`
}

// Bar is one month of the chart.
type Bar struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

// Entry is one line of the activity feed.
type Entry struct {
	ID          int64     `json:"id"`
	Action      string    `json:"action"`
	Description string    `json:"description"`
	User        string    `json:"user"`
	CreatedAt   time.Time `json:"created_at"`
}

var months = []string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

type createdRow struct {
	CreatedAt time.Time `db:"created_at"`
}

// Show renders the dashboard. Each block appears only for users who may use it.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	now := date.Now(r)
	all := user.Access.Can(models.PermPostsView)

	posts := func() *model.Builder[models.Post] {
		q := model.Query[models.Post]()
		if !all {
			q = q.WhereEq("user_id", user.ID)
		}

		return q
	}

	var stats Stats
	var err error
	if stats.Posts, err = posts().Count(r); err != nil {
		return web.Fail(err)
	}
	if stats.Drafts, err = posts().WhereEq("status", models.StatusDraft).Count(r); err != nil {
		return web.Fail(err)
	}
	if stats.Published, err = posts().WhereEq("status", models.StatusPublished).WhereLe("published_at", now).Count(r); err != nil {
		return web.Fail(err)
	}
	stats.Scheduled = stats.Posts - stats.Drafts - stats.Published

	count := func(show bool, fn func() (int, error)) (*int, error) {
		if !show {
			return nil, nil
		}
		n, err := fn()

		return &n, err
	}
	if stats.Pages, err = count(user.Access.Can(models.PermPagesManage), func() (int, error) {
		return model.Query[models.Page]().Count(r)
	}); err != nil {
		return web.Fail(err)
	}
	if stats.Media, err = count(user.Access.Can(models.PermMediaView), func() (int, error) {
		return model.Query[models.Media]().Count(r)
	}); err != nil {
		return web.Fail(err)
	}
	if stats.Users, err = count(user.Access.Can(models.PermUsersView), func() (int, error) {
		return model.Query[models.User]().Count(r)
	}); err != nil {
		return web.Fail(err)
	}
	if stats.Categories, err = count(user.Access.Can(models.PermCategoriesManage), func() (int, error) {
		return model.Query[models.Category]().Count(r)
	}); err != nil {
		return web.Fail(err)
	}

	recent, err := posts().With("author", "category").OrderByDesc("updated_at").Limit(6).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rows := make([]adminposts.Row, 0, len(recent))
	toRow := adminposts.ToRow(r, user, now)
	for _, post := range recent {
		rows = append(rows, toRow(post))
	}

	chart, err := chart(r, user, all, now)
	if err != nil {
		return web.Fail(err)
	}

	feed := []Entry{}
	if user.Access.Can(models.PermActivityView) {
		if feed, err = activity(r); err != nil {
			return web.Fail(err)
		}
	}

	head.Merge(r, head.Head{Title: "Dasbor"})

	return inertia.Render("Admin/Dashboard", inertia.Props{
		"stats":    stats,
		"recent":   rows,
		"chart":    chart,
		"activity": feed,
	})
}

// chart counts the posts created in each of the last six months.
func chart(r *web.Request, user *models.User, all bool, now time.Time) ([]Bar, error) {
	first := time.Date(now.Year(), now.Month()-5, 1, 0, 0, 0, 0, now.Location())
	query := db.Table("posts").Select("created_at").Where("created_at", ">=", first)
	if !all {
		query = query.WhereEq("user_id", user.ID)
	}
	rows, err := query.Get[createdRow](r)
	if err != nil {
		return nil, err
	}

	bars := make([]Bar, 6)
	index := map[string]int{}
	for i := range bars {
		month := first.AddDate(0, i, 0)
		bars[i].Label = months[month.Month()-1]
		index[month.Format("2006-01")] = i
	}
	for _, row := range rows {
		if i, ok := index[row.CreatedAt.In(now.Location()).Format("2006-01")]; ok {
			bars[i].Count++
		}
	}

	return bars, nil
}

func activity(r *web.Request) ([]Entry, error) {
	logs, err := model.Query[models.ActivityLog]().With("user").OrderByDesc("id").Limit(8).Get(r)
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(logs))
	for _, log := range logs {
		entry := Entry{ID: log.ID, Action: log.Action, Description: log.Description, User: "Sistem", CreatedAt: log.CreatedAt}
		if log.User != nil {
			entry.User = log.User.Name
		}
		entries = append(entries, entry)
	}

	return entries, nil
}
