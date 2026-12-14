package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestGuestsAreSentToTheLoginPageFromTheAdminArea(t *testing.T) {
	c := tests.New(t)

	c.Get("/admin").AssertRedirect("/login")
	c.Get("/admin/users").AssertRedirect("/login")
}

func TestTheSeededAdminCanSignInAndSeeTheDashboard(t *testing.T) {
	c := tests.New(t)

	tests.Login(c, tests.AdminEmail, tests.AdminPassword)
	c.Get("/admin").AssertOK().AssertInertia("Admin/Dashboard").
		AssertProp("auth.user.email", tests.AdminEmail).
		AssertPropMissing("auth.user.password")
}

func TestAWrongPasswordDoesNotSignIn(t *testing.T) {
	c := tests.New(t)

	c.Post("/login", url.Values{"email": {tests.AdminEmail}, "password": {"salah"}})
	c.Get("/admin").AssertRedirect("/login")
}

func TestAnUnknownEmailAndAWrongPasswordLookTheSame(t *testing.T) {
	c := tests.New(t)

	message := "Email atau kata sandi tidak cocok dengan data kami."

	c.From("/login").Post("/login", url.Values{"email": {"tidak-ada@example.com"}, "password": {"salah"}}).
		AssertInvalidMessage("email", message)
	c.From("/login").Post("/login", url.Values{"email": {tests.AdminEmail}, "password": {"salah"}}).
		AssertInvalidMessage("email", message)
}

func TestADeactivatedUserCannotSignIn(t *testing.T) {
	c := tests.New(t)
	user := tests.UserWithRole(c, "editor", func(u *models.User) { u.IsActive = false })

	tests.Login(c, user.Email, tests.UserPassword)
	c.Get("/admin").AssertRedirect("/login")
}

func TestDeactivatingASignedInUserEndsTheirSession(t *testing.T) {
	c := tests.New(t)
	user := tests.UserWithRole(c, "editor")

	tests.Login(c, user.Email, tests.UserPassword)
	c.Get("/admin").AssertOK()

	if err := model.Update(c.Context(), &user, db.Values{"is_active": false}); err != nil {
		t.Fatal(err)
	}
	c.Get("/admin").AssertRedirect("/login")
}

func TestTooManyFailedSignInsAreBlocked(t *testing.T) {
	c := tests.New(t)

	for range 5 {
		c.From("/login").Post("/login", url.Values{"email": {tests.AdminEmail}, "password": {"salah"}}).AssertInvalid("email")
	}
	c.From("/login").Post("/login", url.Values{"email": {tests.AdminEmail}, "password": {"salah"}}).
		AssertInvalidMessage("email", "Terlalu banyak percobaan masuk. Coba lagi beberapa saat lagi.")
	// Even the right password is refused while the account is blocked.
	c.From("/login").Post("/login", url.Values{"email": {tests.AdminEmail}, "password": {tests.AdminPassword}})
	c.Get("/admin").AssertRedirect("/login")
}

func TestSigningOutEndsTheSession(t *testing.T) {
	c := tests.New(t)

	tests.Login(c, tests.AdminEmail, tests.AdminPassword)
	c.Get("/admin").AssertOK()
	c.Post("/logout", url.Values{})
	c.Get("/admin").AssertRedirect("/login")
}

func TestRegistrationIsClosedUntilAnAdminOpensIt(t *testing.T) {
	c := tests.New(t)

	c.Get("/register").AssertNotFound()
	c.Post("/register", url.Values{
		"name": {"Tamu"}, "email": {"tamu@example.com"},
		"password": {"Sandi#Kuat-2026"}, "password_confirmation": {"Sandi#Kuat-2026"},
	}).AssertNotFound()
	c.AssertDatabaseMissing("users", db.Values{"email": "tamu@example.com"})
}

func TestARegisteredVisitorIsAMemberWithoutAdminAccess(t *testing.T) {
	c := tests.New(t)
	if err := models.SaveSettings(c.Context(), func() models.SiteSettings {
		s := models.DefaultSettings("Tinta")
		s.AllowRegistration = true

		return s
	}()); err != nil {
		t.Fatal(err)
	}

	c.Get("/register").AssertOK()
	c.Post("/register", url.Values{
		"name": {"Tamu"}, "email": {"TAMU@example.com"},
		"password": {"Sandi#Kuat-2026"}, "password_confirmation": {"Sandi#Kuat-2026"},
	})
	c.AssertDatabaseHas("users", db.Values{"email": "tamu@example.com"})

	user, err := model.Query[models.User]().Where("email", "=", "tamu@example.com").With("roles").First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(user.Roles) != 1 || user.Roles[0].Slug != "member" {
		t.Fatalf("a new account must hold only the member role, got %+v", user.Roles)
	}
	c.Get("/admin").AssertForbidden()
}

func TestWeakPasswordsAreRefusedAtRegistration(t *testing.T) {
	c := tests.New(t)
	s := models.DefaultSettings("Tinta")
	s.AllowRegistration = true
	if err := models.SaveSettings(c.Context(), s); err != nil {
		t.Fatal(err)
	}

	c.Post("/register", url.Values{
		"name": {"Tamu"}, "email": {"tamu@example.com"}, "password": {"password"}, "password_confirmation": {"password"},
	})
	c.AssertDatabaseMissing("users", db.Values{"email": "tamu@example.com"})
}

func TestPasswordResetEmailsAreAnsweredTheSameForUnknownAddresses(t *testing.T) {
	c := tests.New(t)

	known := c.Post("/forgot-password", url.Values{"email": {tests.AdminEmail}})
	unknown := c.Post("/forgot-password", url.Values{"email": {"tidak-ada@example.com"}})

	if strings.TrimSpace(known.Header.Get("Location")) != strings.TrimSpace(unknown.Header.Get("Location")) {
		t.Fatalf("the two answers differ: %q and %q", known.Header.Get("Location"), unknown.Header.Get("Location"))
	}
}
