// Package sessions signs users in and out.
package sessions

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support"
)

// Login is the sign-in form.
type Login struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

// Rules implements validation.Validator.
func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, support.Required, support.Email, support.MaxChars(255)).Label("email"),
		rule.Field(&f.Password, support.Required, support.MaxChars(200)).Label("kata sandi"),
	)
}

const badCredentials = "Email atau kata sandi tidak cocok dengan data kami."

// Create shows the sign-in page.
func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Masuk", Robots: "noindex, nofollow"})

	return inertia.Render("Auth/Login")
}

// Store signs the user in. Failed attempts are counted per account and address
// (5 a minute) and per address alone (20 an hour), so one attacker can neither
// hammer one account nor try many accounts from one place.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	email := strings.ToLower(strings.TrimSpace(form.Email))
	accountKey := "login:" + email + "|" + r.IP()
	addressKey := "login-ip:" + r.IP()
	accountLimit, addressLimit := rate.PerMinute(5), rate.PerHour(20)

	for _, check := range []struct {
		key   string
		limit rate.Limit
	}{{accountKey, accountLimit}, {addressKey, addressLimit}} {
		if _, err := rate.Check(r, check.key, check.limit); err != nil {
			if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
				actions.Record(r, actions.Activity{Action: "auth.throttled", Description: "Login diblokir sementara: " + email})

				return web.Fail(tooMany.On("email", "Terlalu banyak percobaan masuk. Coba lagi beberapa saat lagi."))
			}

			return web.Fail(err)
		}
	}

	user, err := auth.Validate[models.User](r, email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		_ = rate.Hit(r, accountKey, accountLimit)
		_ = rate.Hit(r, addressKey, addressLimit)
		actions.Record(r, actions.Activity{Action: "auth.failed", Description: "Percobaan masuk gagal: " + email})

		return web.Invalid("email", badCredentials)
	}

	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}
	_ = rate.Clear(r, accountKey)
	_ = model.Update(r, user, db.Values{"last_login_at": date.Now(r)})
	actions.Record(r, actions.Activity{Action: "auth.login", Description: "Masuk ke sistem", UserID: &user.ID})

	return auth.RedirectIntended("/admin")
}

// Destroy signs the user out.
func Destroy(r *web.Request) *web.Response {
	if user := models.CurrentUser(r); user != nil {
		actions.Record(r, actions.Activity{Action: "auth.logout", Description: "Keluar dari sistem", UserID: &user.ID})
	}
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}
