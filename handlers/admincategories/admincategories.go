// Package admincategories manages post categories.
package admincategories

import (
	"strings"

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

// Item is a category in the list.
type Item struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description *string `json:"description"`
	Posts       int     `json:"posts"`
}

// CategoryForm is the form for one category.
type CategoryForm struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
}

// Rules implements validation.Validator.
func (f *CategoryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, support.Required, support.MaxChars(80)).Label("nama"),
		rule.Field(&f.Slug, support.MaxChars(100)).Label("slug"),
		rule.Field(&f.Description, support.MaxChars(250)).Label("deskripsi"),
	)
}

// Index lists the categories with their post counts.
func Index(r *web.Request) *web.Response {
	categories, err := model.Query[models.Category]().WithCount("posts").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	items := make([]Item, 0, len(categories))
	for _, c := range categories {
		item := Item{ID: c.ID, Name: c.Name, Slug: c.Slug, Description: c.Description}
		if c.PostsCount != nil {
			item.Posts = *c.PostsCount
		}
		items = append(items, item)
	}
	head.Merge(r, head.Head{Title: "Kategori"})

	return inertia.Render("Admin/Categories/Index", inertia.Props{"categories": items})
}

func description(s string) *string {
	if s = strings.TrimSpace(s); s != "" {
		return &s
	}

	return nil
}

// Store creates a category.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CategoryForm]()
	if err != nil {
		return web.Fail(err)
	}
	name := strings.TrimSpace(form.Name)
	slug, err := support.UniqueSlug(r, "categories", firstNonEmpty(form.Slug, name), 0)
	if err != nil {
		return web.Fail(err)
	}
	category := models.Category{Name: name, Slug: slug, Description: description(form.Description)}
	if err := model.Create(r, &category); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "category.created", Description: "Membuat kategori “" + category.Name + "”",
		SubjectType: "category", SubjectID: category.ID,
	})
	support.Success(r, "Kategori dibuat.")

	return web.Back()
}

// Update changes a category.
func Update(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[CategoryForm]()
	if err != nil {
		return web.Fail(err)
	}
	name := strings.TrimSpace(form.Name)
	slug, err := support.UniqueSlug(r, "categories", firstNonEmpty(form.Slug, name), category.ID)
	if err != nil {
		return web.Fail(err)
	}
	category.Name, category.Slug, category.Description = name, slug, description(form.Description)
	if err := model.Save(r, &category); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "category.updated", Description: "Memperbarui kategori “" + category.Name + "”",
		SubjectType: "category", SubjectID: category.ID,
	})
	support.Success(r, "Kategori diperbarui.")

	return web.Back()
}

// Destroy deletes a category. Its posts stay, without a category.
func Destroy(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &category); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "category.deleted", Description: "Menghapus kategori “" + category.Name + "”",
		SubjectType: "category", SubjectID: category.ID,
	})
	support.Success(r, "Kategori dihapus.")

	return web.Back()
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}

	return ""
}
