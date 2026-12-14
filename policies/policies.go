// Package policies decides what a signed-in user may do. Handlers call
// auth.Authorize(r, policies.X(...)); routes use Require.
package policies

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

const forbidden = "Anda tidak memiliki izin untuk melakukan tindakan ini."

// Can allows users who hold the permission.
func Can(permission string) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.Access.Can(permission) {
			return nil
		}

		return auth.Deny(forbidden)
	}
}

// Require is route middleware that lets only users with the permission through.
// Put auth.Authenticate{} before it so guests are sent to the login page.
type Require struct {
	Permission string
}

// Handle implements web.Middleware.
func (m Require) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, Can(m.Permission)); err != nil {
		return web.Fail(err)
	}

	return next(r)
}

// Needs builds the middleware for a permission.
func Needs(permission string) Require { return Require{Permission: permission} }

// ViewPost allows users who may see the post in the admin area. A post that a
// user may not see answers as if it did not exist.
func ViewPost(post *models.Post) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.Access.Can(models.PermPostsView) || post.UserID == user.ID {
			return nil
		}

		return auth.DenyAsNotFound()
	}
}

// EditPost allows editing the user's own posts, or any post with posts.edit_any.
func EditPost(post *models.Post) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.Access.Can(models.PermPostsEditAny) {
			return nil
		}
		if post.UserID == user.ID && user.Access.Can(models.PermPostsEdit) {
			return nil
		}
		if post.UserID != user.ID && !user.Access.Can(models.PermPostsView) {
			return auth.DenyAsNotFound()
		}

		return auth.Deny(forbidden)
	}
}

// DeletePost allows deleting the user's own posts, or any post with
// posts.delete_any.
func DeletePost(post *models.Post) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if user.Access.Can(models.PermPostsDeleteAny) {
			return nil
		}
		if post.UserID == user.ID && user.Access.Can(models.PermPostsDelete) {
			return nil
		}
		if post.UserID != user.ID && !user.Access.Can(models.PermPostsView) {
			return auth.DenyAsNotFound()
		}

		return auth.Deny(forbidden)
	}
}

// ManageUser guards edits of one account. Only a Super Admin may touch another
// Super Admin, so a user manager can never take over the top account.
func ManageUser(permission string, target *models.User) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if !user.Access.Can(permission) {
			return auth.Deny(forbidden)
		}
		if target.HasRoleSlug(models.SuperAdminSlug) && !user.Access.Super {
			return auth.Deny("Hanya Super Admin yang dapat mengubah akun Super Admin.")
		}

		return nil
	}
}

// CanGrantRole reports whether the user may give a role to someone, or take it
// away. Only a Super Admin may handle the Super Admin role, and nobody may hand
// out a role that holds a permission they lack themselves. Load the role's
// permissions first.
func CanGrantRole(user *models.User, role models.Role) bool {
	if user.Access.Super {
		return true
	}
	if role.Slug == models.SuperAdminSlug {
		return false
	}
	for _, permission := range role.Permissions {
		if !user.Access.Can(permission.Name) {
			return false
		}
	}

	return true
}
