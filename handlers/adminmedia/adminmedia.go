// Package adminmedia manages the media library.
package adminmedia

import (
	"errors"
	"strings"
	"time"

	"go.laravel.com/auth"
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

// Item is one image of the library.
type Item struct {
	ID        int64     `json:"id"`
	URL       string    `json:"url"`
	Name      string    `json:"name"`
	Mime      string    `json:"mime"`
	Size      int64     `json:"size"`
	Width     *int      `json:"width"`
	Height    *int      `json:"height"`
	Alt       string    `json:"alt"`
	Uploader  string    `json:"uploader"`
	CreatedAt time.Time `json:"created_at"`
}

func toItem(m models.Media) Item {
	item := Item{
		ID: m.ID, URL: m.URL(), Name: m.OriginalName, Mime: m.MimeType, Size: m.Size,
		Width: m.Width, Height: m.Height, CreatedAt: m.CreatedAt,
	}
	if m.AltText != nil {
		item.Alt = *m.AltText
	}
	if m.Uploader != nil {
		item.Uploader = m.Uploader.Name
	}

	return item
}

func search(q string) *model.Builder[models.Media] {
	query := model.Query[models.Media]().With("uploader").OrderByDesc("id")
	if q != "" {
		query = query.WhereLike("original_name", support.Contains(q), false)
	}

	return query
}

// Index shows the library as a grid.
func Index(r *web.Request) *web.Response {
	q := support.Clean(support.Query(r, "q"), 80)
	paginator, err := search(q).Paginate(r, r.Page(24))
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: "Media"})

	return inertia.Render("Admin/Media/Index", inertia.Props{
		"media":   support.Convert(paginator, toItem),
		"filters": map[string]string{"q": q},
	})
}

// Picker lists recent images as JSON, for the editor's image picker.
func Picker(r *web.Request) *web.Response {
	items, err := search(support.Clean(support.Query(r, "q"), 80)).Limit(60).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	data := make([]Item, 0, len(items))
	for _, m := range items {
		data = append(data, toItem(m))
	}

	return web.JSON(map[string]any{"data": data}).WithHeader("Cache-Control", "no-store")
}

// UploadForm is the upload form. The rules look at the file's content, so a
// script renamed to .png is refused. SVG is refused too, because it can carry
// script.
type UploadForm struct {
	File *web.Upload `json:"file"`
	Alt  string      `json:"alt"`
}

// Rules implements validation.Validator.
func (f *UploadForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File,
			rule.Required.Message("Pilih sebuah gambar."),
			rule.Image.Message("Berkas harus berupa gambar."),
			rule.Mimes("jpg", "png", "gif", "webp").Message("Gambar harus berformat JPEG, PNG, GIF, atau WebP."),
			rule.Max(5120).Message("Ukuran gambar maksimal 5 MB."),
		).Label("gambar"),
		rule.Field(&f.Alt, support.MaxChars(200)).Label("teks alternatif"),
	)
}

func wantsJSON(r *web.Request) bool {
	return r.Header.Get("X-Inertia") == "" && strings.Contains(r.Header.Get("Accept"), "application/json")
}

// Store saves an uploaded image. Plain requests are sent back to the library;
// requests that ask for JSON get the new item.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[UploadForm]()
	if err != nil {
		return web.Fail(err)
	}
	media, err := actions.StoreImage(r, form.File, models.CurrentUser(r), form.Alt)
	if err != nil {
		if errors.Is(err, actions.ErrImageTooLarge) {
			return web.Invalid("file", "Dimensi gambar terlalu besar.")
		}

		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "media.uploaded", Description: "Mengunggah gambar “" + media.OriginalName + "”",
		SubjectType: "media", SubjectID: media.ID,
	})

	if wantsJSON(r) {
		return web.Created(toItem(media))
	}
	support.Success(r, "Gambar diunggah.")

	return web.Back()
}

// AltForm is the form that edits an image's description.
type AltForm struct {
	Alt string `json:"alt"`
}

// Rules implements validation.Validator.
func (f *AltForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Alt, support.MaxChars(200)).Label("teks alternatif"))
}

func find(r *web.Request) (models.Media, error) {
	id, err := r.PathInt("media")
	if err != nil {
		return models.Media{}, err
	}

	return model.Query[models.Media]().Find(r, id)
}

// Update saves an image's alternative text.
func Update(r *web.Request) *web.Response {
	media, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[AltForm]()
	if err != nil {
		return web.Fail(err)
	}
	media.AltText = nil
	if alt := strings.TrimSpace(form.Alt); alt != "" {
		media.AltText = &alt
	}
	if err := model.Save(r, &media); err != nil {
		return web.Fail(err)
	}
	support.Success(r, "Teks alternatif disimpan.")

	return web.Back()
}

// Destroy deletes an image and its file. Posts that use it as a cover lose the
// cover; images embedded in Markdown stay as broken links until edited.
func Destroy(r *web.Request) *web.Response {
	media, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if user := models.CurrentUser(r); !user.Access.Can(models.PermMediaDelete) {
		return web.Fail(auth.Deny("Anda tidak memiliki izin untuk menghapus media."))
	}
	if err := actions.DeleteMedia(r, &media); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "media.deleted", Description: "Menghapus gambar “" + media.OriginalName + "”",
		SubjectType: "media", SubjectID: media.ID,
	})
	support.Success(r, "Gambar dihapus.")

	return web.Back()
}
