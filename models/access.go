package models

import (
	"context"
	"slices"
	"sort"

	"go.laravel.com/db"
)

// SuperAdminSlug is the slug of the role that holds every permission.
const SuperAdminSlug = "super-admin"

// Access describes what a user may do. It is loaded once per request, when the
// session middleware looks the user up.
type Access struct {
	Super bool
	// Roles holds the slugs of the user's roles and RoleNames their names.
	Roles       []string
	RoleNames   []string
	Permissions map[string]struct{}
}

// Can reports whether the user holds the permission. Super Admins hold every
// permission, including ones added later.
func (a *Access) Can(permission string) bool {
	if a == nil {
		return false
	}
	if a.Super {
		return true
	}
	_, ok := a.Permissions[permission]

	return ok
}

// CanAll reports whether the user holds every permission.
func (a *Access) CanAll(permissions ...string) bool {
	for _, permission := range permissions {
		if !a.Can(permission) {
			return false
		}
	}

	return true
}

// List returns the user's permissions, sorted. A Super Admin gets the whole
// catalogue.
func (a *Access) List() []string {
	if a == nil {
		return []string{}
	}
	if a.Super {
		names := make([]string, 0, len(PermissionCatalogue))
		for _, def := range PermissionCatalogue {
			names = append(names, def.Name)
		}

		return names
	}
	names := make([]string, 0, len(a.Permissions))
	for name := range a.Permissions {
		names = append(names, name)
	}
	sort.Strings(names)

	return names
}

// HasRole reports whether the user holds the role with the slug.
func (a *Access) HasRole(slug string) bool {
	return a != nil && slices.Contains(a.Roles, slug)
}

type accessRow struct {
	Slug       string
	Name       string
	Permission *string
}

// loadAccess reads the roles and permissions of a user with one query.
func loadAccess(ctx context.Context, user *User) error {
	rows, err := db.Table("roles").
		Select("roles.slug as slug", "roles.name as name", "permissions.name as permission").
		Join("role_user", "role_user.role_id", "=", "roles.id").
		LeftJoin("permission_role", "permission_role.role_id", "=", "roles.id").
		LeftJoin("permissions", "permissions.id", "=", "permission_role.permission_id").
		WhereEq("role_user.user_id", user.ID).
		Get[accessRow](ctx)
	if err != nil {
		return err
	}

	access := &Access{Permissions: map[string]struct{}{}}
	for _, row := range rows {
		if !slices.Contains(access.Roles, row.Slug) {
			access.Roles = append(access.Roles, row.Slug)
			access.RoleNames = append(access.RoleNames, row.Name)
		}
		if row.Slug == SuperAdminSlug {
			access.Super = true
		}
		if row.Permission != nil {
			access.Permissions[*row.Permission] = struct{}{}
		}
	}
	user.Access = access

	return nil
}
