// Package registrations lets visitors create an account when an admin allows it.
package registrations

import (
	"net/http"
	"strings"

	"go.laravel.com/auth"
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

// Register is the sign-up form.
type Register struct {
	Name                 string `json:"name"`
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

// Rules implements validation.Validator.
func (f *Register) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, support.Required, support.MaxChars(100)).Label("nama"),
		rule.Field(&f.Email, support.Required, support.Email, support.MaxChars(255),
			model.Unique[models.User]().IgnoreCase().Message("Email ini sudah terdaftar.")).Label("email"),
		rule.Field(&f.Password, support.Required, rule.Password.Message("Kata sandi minimal 12 karakter dengan huruf besar, huruf kecil, angka, dan simbol."), hash.Password, support.Confirmed).Label("kata sandi"),
	)
}

func allowed(r *web.Request) (bool, error) {
	settings, err := models.LoadSettings(r, "")

	return settings.AllowRegistration, err
}

// Create shows the sign-up page, or a 404 while registration is closed.
func Create(r *web.Request) *web.Response {
	open, err := allowed(r)
	if err != nil {
		return web.Fail(err)
	}
	if !open {
		return web.Abort(http.StatusNotFound)
	}
	head.Merge(r, head.Head{Title: "Daftar", Robots: "noindex, nofollow"})

	return inertia.Render("Auth/Register")
}

// Store creates a member account and signs it in. Members have no access to
// the admin area; an administrator can give them a role later.
func Store(r *web.Request) *web.Response {
	open, err := allowed(r)
	if err != nil {
		return web.Fail(err)
	}
	if !open {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[Register]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "member").First(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{
		Name:     strings.TrimSpace(form.Name),
		Email:    strings.ToLower(strings.TrimSpace(form.Email)),
		Password: hashed,
		IsActive: true,
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}
	if err := model.Attach(r, &user, "roles", role.ID); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "user.registered", Description: "Mendaftar sebagai " + user.Email,
		SubjectType: "user", SubjectID: user.ID, UserID: &user.ID,
	})

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}
