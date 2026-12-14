// Package passwords sends password reset links and saves new passwords.
package passwords

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support"
)

// ForgotPassword asks for the address to send the link to.
type ForgotPassword struct {
	Email string `json:"email"`
}

// Rules implements validation.Validator.
func (f *ForgotPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, support.Required, support.Email, support.MaxChars(255)).Label("email"))
}

// NewPassword carries the token from the email and the new password.
type NewPassword struct {
	Token                string `json:"token"`
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

// Rules implements validation.Validator.
func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, support.Required).Label("token"),
		rule.Field(&f.Email, support.Required, support.Email).Label("email"),
		rule.Field(&f.Password, support.Required, rule.Password.Message("Kata sandi minimal 12 karakter dengan huruf besar, huruf kecil, angka, dan simbol."), hash.Password, support.Confirmed).Label("kata sandi"),
	)
}

// ShowForgotPassword shows the form that asks for an email address.
func ShowForgotPassword(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Lupa kata sandi", Robots: "noindex, nofollow"})

	return inertia.Render("Auth/ForgotPassword")
}

// SendResetLink emails a reset link. The answer is the same whether or not the
// address has an account, so the form can't be used to find out who has one.
func SendResetLink(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPassword]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.SendResetLink[models.User](r, form.Email); err != nil {
		return web.Fail(err)
	}

	support.Success(r, "Jika email itu terdaftar, tautan pengaturan ulang sudah dikirim.")

	return web.Back()
}

// ShowResetPassword shows the form that sets a new password.
func ShowResetPassword(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Atur ulang kata sandi", Robots: "noindex, nofollow"})

	return inertia.Render("Auth/ResetPassword", inertia.Props{
		"token": r.PathValue("token"),
		"email": r.URL.Query().Get("email"),
	})
}

// ResetPassword saves the new password. Every other session of the account
// ends, because the password hash that signs sessions has changed.
func ResetPassword(r *web.Request) *web.Response {
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "auth.password_reset", Description: "Kata sandi diatur ulang lewat tautan email",
		SubjectType: "user", SubjectID: user.ID, UserID: &user.ID,
	})

	support.Success(r, "Kata sandi diperbarui. Silakan masuk.")

	return web.RedirectRoute("login")
}
