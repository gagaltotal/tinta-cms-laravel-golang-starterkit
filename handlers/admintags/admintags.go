// Package admintags manages post tags.
package admintags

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

// Item is a tag in the list.
type Item struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Posts int    `json:"posts"`
}

// TagForm is the form for one tag.
type TagForm struct {
	Name string `json:"name"`
}

// Rules implements validation.Validator.
func (f *TagForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, support.Required, support.MaxChars(40)).Label("nama"))
}

// Index lists the tags with their post counts.
func Index(r *web.Request) *web.Response {
	tags, err := model.Query[models.Tag]().WithCount("posts").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	items := make([]Item, 0, len(tags))
	for _, t := range tags {
		item := Item{ID: t.ID, Name: t.Name, Slug: t.Slug}
		if t.PostsCount != nil {
			item.Posts = *t.PostsCount
		}
		items = append(items, item)
	}
	head.Merge(r, head.Head{Title: "Tag"})

	return inertia.Render("Admin/Tags/Index", inertia.Props{"tags": items})
}

// Store creates a tag.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TagForm]()
	if err != nil {
		return web.Fail(err)
	}
	name := strings.TrimSpace(form.Name)
	slug, err := support.UniqueSlug(r, "tags", name, 0)
	if err != nil {
		return web.Fail(err)
	}
	tag := models.Tag{Name: name, Slug: slug}
	if err := model.Create(r, &tag); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "tag.created", Description: "Membuat tag “" + tag.Name + "”",
		SubjectType: "tag", SubjectID: tag.ID,
	})
	support.Success(r, "Tag dibuat.")

	return web.Back()
}

// Update renames a tag.
func Update(r *web.Request) *web.Response {
	tag, err := model.FromRoute[models.Tag](r, "tag")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[TagForm]()
	if err != nil {
		return web.Fail(err)
	}
	name := strings.TrimSpace(form.Name)
	slug, err := support.UniqueSlug(r, "tags", name, tag.ID)
	if err != nil {
		return web.Fail(err)
	}
	tag.Name, tag.Slug = name, slug
	if err := model.Save(r, &tag); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "tag.updated", Description: "Memperbarui tag “" + tag.Name + "”",
		SubjectType: "tag", SubjectID: tag.ID,
	})
	support.Success(r, "Tag diperbarui.")

	return web.Back()
}

// Destroy deletes a tag and detaches it from its posts.
func Destroy(r *web.Request) *web.Response {
	tag, err := model.FromRoute[models.Tag](r, "tag")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &tag); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "tag.deleted", Description: "Menghapus tag “" + tag.Name + "”",
		SubjectType: "tag", SubjectID: tag.ID,
	})
	support.Success(r, "Tag dihapus.")

	return web.Back()
}
