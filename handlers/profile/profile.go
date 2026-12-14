// Package profile lets a signed-in user edit their own account.
package profile

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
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

// ProfileForm is the form for name, email, and bio.
type ProfileForm struct {
	Name            string `json:"name"`
	Email           string `json:"email"`
	Bio             string `json:"bio"`
	CurrentPassword string `json:"current_password"`
}

// Rules implements validation.Validator.
func (f *ProfileForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, support.Required, support.MaxChars(100)).Label("nama"),
		rule.Field(&f.Email, support.Required, support.Email, support.MaxChars(255)).Label("email"),
		rule.Field(&f.Bio, support.MaxChars(500)).Label("bio"),
	)
}

// PasswordForm is the form that changes the password.
type PasswordForm struct {
	CurrentPassword      string `json:"current_password"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

// Rules implements validation.Validator.
func (f *PasswordForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, support.Required, rule.Message(auth.CurrentPassword, "Kata sandi saat ini salah.")).Label("kata sandi saat ini"),
		rule.Field(&f.Password, support.Required,
			rule.Password.Message("Kata sandi minimal 12 karakter dengan huruf besar, huruf kecil, angka, dan simbol."),
			hash.Password, support.Confirmed).Label("kata sandi baru"),
	)
}

// Edit shows the account page.
func Edit(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Akun saya"})

	user := models.CurrentUser(r)
	bio := ""
	if user.Bio != nil {
		bio = *user.Bio
	}

	return inertia.Render("Admin/Profile/Edit", inertia.Props{
		"profile": map[string]any{
			"name": user.Name, "email": user.Email, "bio": bio,
			"last_login_at": user.LastLoginAt, "created_at": user.CreatedAt,
		},
	})
}

// Update saves name, email, and bio. Changing the email asks for the password.
func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[ProfileForm]()
	if err != nil {
		return web.Fail(err)
	}

	email := strings.ToLower(strings.TrimSpace(form.Email))
	if email != strings.ToLower(user.Email) {
		if !auth.CheckPassword(r, form.CurrentPassword) {
			return web.Invalid("current_password", "Masukkan kata sandi saat ini untuk mengganti email.")
		}
		taken, err := model.Query[models.User]().WhereEq("email", email).WhereNe("id", user.ID).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if taken {
			return web.Invalid("email", "Email ini sudah dipakai akun lain.")
		}
	}

	values := db.Values{"name": strings.TrimSpace(form.Name), "email": email, "bio": nil}
	if bio := strings.TrimSpace(form.Bio); bio != "" {
		values["bio"] = bio
	}
	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "user.profile_updated", Description: "Memperbarui profil",
		SubjectType: "user", SubjectID: user.ID,
	})
	support.Success(r, "Profil diperbarui.")

	return web.Back()
}

// UpdatePassword changes the password and signs out every other device.
func UpdatePassword(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[PasswordForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "user.password_changed", Description: "Mengganti kata sandi",
		SubjectType: "user", SubjectID: user.ID,
	})
	support.Success(r, "Kata sandi diganti. Perangkat lain sudah dikeluarkan.")

	return web.Back()
}
