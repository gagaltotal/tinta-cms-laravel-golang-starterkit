// Package adminposts manages posts in the admin area.
package adminposts

import (
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/present"
	"app/support"
)

// Row is a post in the admin table.
type Row struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Slug        string     `json:"slug"`
	State       string     `json:"state"`
	Author      string     `json:"author"`
	Category    *string    `json:"category"`
	Featured    bool       `json:"featured"`
	PublishedAt *time.Time `json:"published_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	CanEdit     bool       `json:"can_edit"`
	CanDelete   bool       `json:"can_delete"`
}

// ToRow builds the table row of a post for a user. Load author and category
// first.
func ToRow(r *web.Request, user *models.User, now time.Time) func(models.Post) Row {
	return func(p models.Post) Row {
		row := Row{
			ID: p.ID, Title: p.Title, Slug: p.Slug, State: p.State(now), Featured: p.Featured,
			PublishedAt: p.PublishedAt, UpdatedAt: p.UpdatedAt,
			CanEdit:   policies.EditPost(&p)(r, user) == nil,
			CanDelete: policies.DeletePost(&p)(r, user) == nil,
		}
		if p.Author != nil {
			row.Author = p.Author.Name
		}
		if p.Category != nil {
			row.Category = &p.Category.Name
		}

		return row
	}
}

// visible limits a query to the posts the user may see: all of them with
// posts.view, otherwise only their own.
func visible(user *models.User, q *model.Builder[models.Post]) *model.Builder[models.Post] {
	if user.Access.Can(models.PermPostsView) {
		return q
	}

	return q.WhereEq("user_id", user.ID)
}

// Counts are the numbers on the status tabs.
type Counts struct {
	All       int `json:"all"`
	Published int `json:"published"`
	Scheduled int `json:"scheduled"`
	Draft     int `json:"draft"`
}

// Filters echo the list filters back to the page.
type Filters struct {
	Q        string `json:"q"`
	Status   string `json:"status"`
	Category string `json:"category"`
	Sort     string `json:"sort"`
	Dir      string `json:"dir"`
}

var sortable = map[string]string{
	"title":     "title",
	"status":    "status",
	"updated":   "updated_at",
	"published": "published_at",
	"created":   "created_at",
}

// Index lists posts with search, filters, sorting, and paging.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	now := date.Now(r)

	filters := Filters{
		Q:        support.Clean(support.Query(r, "q"), 80),
		Status:   support.Query(r, "status"),
		Category: support.Query(r, "category"),
	}
	sorting := support.SortFrom(r, sortable, "updated", "desc")
	filters.Sort, filters.Dir = sorting.Key, sorting.Direction

	query := visible(user, model.Query[models.Post]()).With("author", "category")
	switch filters.Status {
	case "draft":
		query = query.WhereEq("status", models.StatusDraft)
	case "published":
		query = query.WhereEq("status", models.StatusPublished).WhereLe("published_at", now)
	case "scheduled":
		query = query.WhereEq("status", models.StatusPublished).WhereGt("published_at", now)
	default:
		filters.Status = ""
	}
	if id, err := strconv.ParseInt(filters.Category, 10, 64); err == nil && id > 0 {
		query = query.WhereEq("category_id", id)
	} else {
		filters.Category = ""
	}
	if filters.Q != "" {
		pattern := support.Contains(filters.Q)
		query = query.WhereGroup(func(g *model.Builder[models.Post]) *model.Builder[models.Post] {
			return g.WhereLike("title", pattern, false).OrWhereLike("slug", pattern, false)
		})
	}
	if sorting.Desc() {
		query = query.OrderByDesc(sorting.Column)
	} else {
		query = query.OrderBy(sorting.Column)
	}

	paginator, err := query.Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	counts, err := counts(r, user, now)
	if err != nil {
		return web.Fail(err)
	}
	categories, err := categoryOptions(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Tulisan"})

	return inertia.Render("Admin/Posts/Index", inertia.Props{
		"posts":      support.Convert(paginator, ToRow(r, user, now)),
		"filters":    filters,
		"counts":     counts,
		"categories": categories,
	})
}

func counts(r *web.Request, user *models.User, now time.Time) (Counts, error) {
	var c Counts
	var err error
	if c.All, err = visible(user, model.Query[models.Post]()).Count(r); err != nil {
		return c, err
	}
	if c.Draft, err = visible(user, model.Query[models.Post]()).WhereEq("status", models.StatusDraft).Count(r); err != nil {
		return c, err
	}
	if c.Published, err = visible(user, model.Query[models.Post]()).
		WhereEq("status", models.StatusPublished).WhereLe("published_at", now).Count(r); err != nil {
		return c, err
	}
	c.Scheduled = c.All - c.Draft - c.Published

	return c, nil
}

// Option is an entry of a select box.
type Option struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func categoryOptions(r *web.Request) ([]Option, error) {
	categories, err := model.Query[models.Category]().OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}
	options := make([]Option, 0, len(categories))
	for _, c := range categories {
		options = append(options, Option{ID: c.ID, Name: c.Name})
	}

	return options, nil
}

// PostForm is the post editor's form.
type PostForm struct {
	Title           string   `json:"title"`
	Slug            string   `json:"slug"`
	Excerpt         string   `json:"excerpt"`
	Content         string   `json:"content"`
	MetaDescription string   `json:"meta_description"`
	CategoryID      *int64   `json:"category_id"`
	CoverID         *int64   `json:"cover_id"`
	Tags            []string `json:"tags"`
	Status          string   `json:"status"`
	PublishedAt     *string  `json:"published_at"`
	Featured        bool     `json:"featured"`
}

// Rules implements validation.Validator.
func (f *PostForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, support.Required, support.MaxChars(180)).Label("judul"),
		rule.Field(&f.Slug, support.MaxChars(120)).Label("slug"),
		rule.Field(&f.Excerpt, support.MaxChars(500)).Label("ringkasan"),
		rule.Field(&f.Content, support.Required, support.MaxChars(200000)).Label("isi tulisan"),
		rule.Field(&f.MetaDescription, support.MaxChars(300)).Label("deskripsi meta"),
		rule.Field(&f.CategoryID, model.Exists[models.Category]("id").Message("Kategori tidak ditemukan.")).Label("kategori"),
		rule.Field(&f.CoverID, model.Exists[models.Media]("id").Message("Gambar sampul tidak ditemukan.")).Label("gambar sampul"),
		rule.Field(&f.Tags, support.MaxItems(actions.MaxTagsPerPost), rule.Each(support.MaxChars(40)).Label("tag")).Label("tag"),
		rule.Field(&f.Status, support.Required, support.OneOf(models.StatusDraft, models.StatusPublished)).Label("status"),
	)
}

// input copies the validated fields the editor may set.
func (f *PostForm) input() (actions.PostInput, error) {
	in := actions.PostInput{
		Title: f.Title, Slug: f.Slug, Excerpt: f.Excerpt, Content: f.Content,
		MetaDescription: f.MetaDescription, CategoryID: f.CategoryID, CoverID: f.CoverID,
		Tags: f.Tags, Status: f.Status, Featured: f.Featured,
	}
	if f.PublishedAt != nil && strings.TrimSpace(*f.PublishedAt) != "" {
		at, err := time.Parse(time.RFC3339, strings.TrimSpace(*f.PublishedAt))
		if err != nil {
			return in, err
		}
		in.PublishedAt = &at
	}

	return in, nil
}

// FormPost is a post in the editor.
type FormPost struct {
	ID              int64          `json:"id"`
	Title           string         `json:"title"`
	Slug            string         `json:"slug"`
	Excerpt         string         `json:"excerpt"`
	Content         string         `json:"content"`
	MetaDescription string         `json:"meta_description"`
	CategoryID      *int64         `json:"category_id"`
	Cover           *present.Cover `json:"cover"`
	Tags            []string       `json:"tags"`
	Status          string         `json:"status"`
	State           string         `json:"state"`
	PublishedAt     *time.Time     `json:"published_at"`
	Featured        bool           `json:"featured"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

func formPost(p models.Post, now time.Time) FormPost {
	fp := FormPost{
		ID: p.ID, Title: p.Title, Slug: p.Slug, Content: p.Content, CategoryID: p.CategoryID,
		Cover: present.MediaCover(p.Cover), Status: p.Status, State: p.State(now),
		PublishedAt: p.PublishedAt, Featured: p.Featured, UpdatedAt: p.UpdatedAt,
		Tags: make([]string, 0, len(p.Tags)),
	}
	if p.Excerpt != nil {
		fp.Excerpt = *p.Excerpt
	}
	if p.MetaDescription != nil {
		fp.MetaDescription = *p.MetaDescription
	}
	for _, tag := range p.Tags {
		fp.Tags = append(fp.Tags, tag.Name)
	}

	return fp
}

func renderForm(r *web.Request, post *FormPost, title string) *web.Response {
	user := models.CurrentUser(r)
	categories, err := categoryOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	tags, err := model.Query[models.Tag]().OrderBy("name").Limit(300).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	names := make([]string, 0, len(tags))
	for _, tag := range tags {
		names = append(names, tag.Name)
	}

	head.Merge(r, head.Head{Title: title})

	return inertia.Render("Admin/Posts/Form", inertia.Props{
		"post":       post,
		"categories": categories,
		"tagOptions": names,
		"canPublish": user.Access.Can(models.PermPostsPublish),
	})
}

// Create shows the empty editor.
func Create(r *web.Request) *web.Response {
	return renderForm(r, nil, "Tulisan baru")
}

// Store creates a post.
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[PostForm]()
	if err != nil {
		return web.Fail(err)
	}
	in, err := form.input()
	if err != nil {
		return web.Invalid("published_at", "Format tanggal terbit tidak valid.")
	}

	post := models.Post{}
	if err := actions.SavePost(r, user, &post, in); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "post.created", Description: "Membuat tulisan “" + post.Title + "”",
		SubjectType: "post", SubjectID: post.ID,
	})
	support.Success(r, "Tulisan dibuat.")

	return web.Redirect("/admin/posts/" + strconv.FormatInt(post.ID, 10) + "/edit")
}

func find(r *web.Request, load ...string) (models.Post, error) {
	id, err := r.PathInt("post")
	if err != nil {
		return models.Post{}, err
	}
	query := model.Query[models.Post]()
	if len(load) > 0 {
		query = query.With(load...)
	}

	return query.Find(r, id)
}

// Edit shows the editor for a post.
func Edit(r *web.Request) *web.Response {
	post, err := find(r, "cover", "tags")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewPost(&post)); err != nil {
		return web.Fail(err)
	}
	fp := formPost(post, date.Now(r))

	return renderForm(r, &fp, "Edit: "+post.Title)
}

// Update saves a post.
func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	post, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.EditPost(&post)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[PostForm]()
	if err != nil {
		return web.Fail(err)
	}
	in, err := form.input()
	if err != nil {
		return web.Invalid("published_at", "Format tanggal terbit tidak valid.")
	}

	if err := actions.SavePost(r, user, &post, in); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "post.updated", Description: "Memperbarui tulisan “" + post.Title + "”",
		SubjectType: "post", SubjectID: post.ID,
	})
	support.Success(r, "Perubahan disimpan.")

	return web.Redirect("/admin/posts/" + strconv.FormatInt(post.ID, 10) + "/edit")
}

// Destroy deletes a post.
func Destroy(r *web.Request) *web.Response {
	post, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeletePost(&post)); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &post); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "post.deleted", Description: "Menghapus tulisan “" + post.Title + "”",
		SubjectType: "post", SubjectID: post.ID,
	})
	support.Success(r, "Tulisan dihapus.")

	// Deleted from the editor, the page we came from no longer exists. Deleted
	// from the list, go back to it with its filters.
	if strings.Contains(r.Header.Get("Referer"), "/edit") {
		return web.Redirect("/admin/posts")
	}

	return web.Back()
}
