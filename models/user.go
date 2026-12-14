package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

// User is a person who can sign in.
type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	Bio             *string    `json:"bio"`
	IsActive        bool       `json:"is_active"`
	LastLoginAt     *time.Time `json:"last_login_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Roles      []Role `json:"roles,omitzero" model:"belongs_to_many"`
	Posts      []Post `json:"-" model:"has_many"`
	PostsCount *int   `json:"posts_count,omitzero" model:"count"`

	// Access is filled in when the session middleware loads the user.
	Access *Access `json:"-" db:"-"`
}

// MailAddress is where password reset emails go.
func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

// Initials returns up to two capital letters for avatars.
func (u User) Initials() string {
	parts := strings.Fields(u.Name)
	switch len(parts) {
	case 0:
		return "?"
	case 1:
		return strings.ToUpper(string([]rune(parts[0])[:1]))
	}

	return strings.ToUpper(string([]rune(parts[0])[:1]) + string([]rune(parts[len(parts)-1])[:1]))
}

// CurrentUser returns the signed-in user, or nil for a guest.
func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// Users finds users for the session middleware. Deactivated accounts are never
// found, so a deactivated user is signed out on their next request.
type Users struct {
	auth.ModelUsers[User]
}

// Find loads an active user together with their roles and permissions.
func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().WhereEq("is_active", true).Find(ctx, id)
	if err != nil {
		return auth.Found(&user, err)
	}
	if user.ID == 0 {
		return nil, nil
	}
	if err := loadAccess(ctx, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

// FindForLogin finds an active user by email address.
func (Users) FindForLogin(ctx context.Context, email string) (*User, error) {
	user, err := model.Query[User]().WhereEq("is_active", true).Where("email", "=", email).First(ctx)

	return auth.Found(&user, err)
}

// ActiveSuperAdmins counts the active Super Admins, not counting one user. It
// guards against removing the last account that can do everything.
func ActiveSuperAdmins(ctx context.Context, excludeID int64) (int, error) {
	query := db.Table("users").
		Join("role_user", "role_user.user_id", "=", "users.id").
		Join("roles", "roles.id", "=", "role_user.role_id").
		WhereEq("roles.slug", SuperAdminSlug).
		WhereEq("users.is_active", true)
	if excludeID != 0 {
		query = query.WhereNe("users.id", excludeID)
	}

	return query.Count(ctx)
}

// HasRoleSlug reports whether the user holds the role, from the loaded roles or
// the loaded access.
func (u *User) HasRoleSlug(slug string) bool {
	for _, role := range u.Roles {
		if role.Slug == slug {
			return true
		}
	}

	return u.Access.HasRole(slug)
}
