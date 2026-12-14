// Package adminpages manages static pages such as "Tentang".
package adminpages

import (
	"strconv"
	"strings"
	"time"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support"
)

// Row is a page in the list.
type Row struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Slug      string    `json:"slug"`
	Status    string    `json:"status"`
	Author    string    `json:"author"`
	UpdatedAt time.Time `json:"updated_at"`
}

// FormPage is a page in the editor.
type FormPage struct {
	ID              int64  `json:"id"`
	Title           string `json:"title"`
	Slug            string `json:"slug"`
	Content         string `json:"content"`
	MetaDescription string `json:"meta_description"`
	Status          string `json:"status"`
}

// PageForm is the page editor's form.
type PageForm struct {
	Title           string `json:"title"`
	Slug            string `json:"slug"`
	Content         string `json:"content"`
	MetaDescription string `json:"meta_description"`
	Status          string `json:"status"`
}

// Rules implements validation.Validator.
func (f *PageForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, support.Required, support.MaxChars(180)).Label("judul"),
		rule.Field(&f.Slug, support.MaxChars(120)).Label("slug"),
		rule.Field(&f.Content, support.Required, support.MaxChars(200000)).Label("isi halaman"),
		rule.Field(&f.MetaDescription, support.MaxChars(300)).Label("deskripsi meta"),
		rule.Field(&f.Status, support.Required, support.OneOf(models.StatusDraft, models.StatusPublished)).Label("status"),
	)
}

// Index lists the pages.
func Index(r *web.Request) *web.Response {
	pages, err := model.Query[models.Page]().With("author").OrderByDesc("updated_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rows := make([]Row, 0, len(pages))
	for _, p := range pages {
		row := Row{ID: p.ID, Title: p.Title, Slug: p.Slug, Status: p.Status, UpdatedAt: p.UpdatedAt}
		if p.Author != nil {
			row.Author = p.Author.Name
		}
		rows = append(rows, row)
	}
	head.Merge(r, head.Head{Title: "Halaman"})

	return inertia.Render("Admin/Pages/Index", inertia.Props{"pages": rows})
}

// Create shows the empty editor.
func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Halaman baru"})

	return inertia.Render("Admin/Pages/Form", inertia.Props{"page": nil})
}

// Edit shows the editor for a page.
func Edit(r *web.Request) *web.Response {
	page, err := model.FromRoute[models.Page](r, "page")
	if err != nil {
		return web.Fail(err)
	}
	fp := FormPage{ID: page.ID, Title: page.Title, Slug: page.Slug, Content: page.Content, Status: page.Status}
	if page.MetaDescription != nil {
		fp.MetaDescription = *page.MetaDescription
	}
	head.Merge(r, head.Head{Title: "Edit: " + page.Title})

	return inertia.Render("Admin/Pages/Form", inertia.Props{"page": fp})
}

func fill(r *web.Request, page *models.Page, form *PageForm) error {
	title := strings.TrimSpace(form.Title)
	source := strings.TrimSpace(form.Slug)
	if source == "" {
		source = title
	}
	slug, err := support.UniqueSlug(r, "pages", source, page.ID)
	if err != nil {
		return err
	}
	page.Title, page.Slug = title, slug
	page.Content = strings.ReplaceAll(form.Content, "\r\n", "\n")
	page.Status = form.Status
	page.MetaDescription = nil
	if meta := strings.TrimSpace(form.MetaDescription); meta != "" {
		page.MetaDescription = &meta
	}

	return nil
}

// Store creates a page.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PageForm]()
	if err != nil {
		return web.Fail(err)
	}
	page := models.Page{UserID: models.CurrentUser(r).ID}
	if err := fill(r, &page, &form); err != nil {
		return web.Fail(err)
	}
	if err := model.Create(r, &page); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "page.created", Description: "Membuat halaman “" + page.Title + "”",
		SubjectType: "page", SubjectID: page.ID,
	})
	support.Success(r, "Halaman dibuat.")

	return web.Redirect("/admin/pages/" + strconv.FormatInt(page.ID, 10) + "/edit")
}

// Update saves a page.
func Update(r *web.Request) *web.Response {
	page, err := model.FromRoute[models.Page](r, "page")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[PageForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := fill(r, &page, &form); err != nil {
		return web.Fail(err)
	}
	if err := model.Save(r, &page); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "page.updated", Description: "Memperbarui halaman “" + page.Title + "”",
		SubjectType: "page", SubjectID: page.ID,
	})
	support.Success(r, "Halaman disimpan.")

	return web.Redirect("/admin/pages/" + strconv.FormatInt(page.ID, 10) + "/edit")
}

// Destroy deletes a page.
func Destroy(r *web.Request) *web.Response {
	page, err := model.FromRoute[models.Page](r, "page")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &page); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "page.deleted", Description: "Menghapus halaman “" + page.Title + "”",
		SubjectType: "page", SubjectID: page.ID,
	})
	support.Success(r, "Halaman dihapus.")

	return web.Redirect("/admin/pages")
}
