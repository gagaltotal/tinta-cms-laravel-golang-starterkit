package policies_test

import (
	"testing"

	"app/models"
	"app/policies"
)

func user(permissions ...string) *models.User {
	set := map[string]struct{}{}
	for _, p := range permissions {
		set[p] = struct{}{}
	}

	return &models.User{ID: 1, Access: &models.Access{Permissions: set}}
}

func role(slug string, permissions ...string) models.Role {
	r := models.Role{Slug: slug}
	for _, name := range permissions {
		r.Permissions = append(r.Permissions, models.Permission{Name: name})
	}

	return r
}

func TestOnlyASuperAdminMayGrantTheSuperAdminRole(t *testing.T) {
	super := &models.User{Access: &models.Access{Super: true}}
	everything := user(models.PermUsersEdit, models.PermRolesManage)

	if !policies.CanGrantRole(super, role(models.SuperAdminSlug)) {
		t.Error("a Super Admin may grant the Super Admin role")
	}
	if policies.CanGrantRole(everything, role(models.SuperAdminSlug)) {
		t.Error("nobody else may grant the Super Admin role")
	}
}

func TestARoleCannotBeGrantedByAUserWhoLacksItsPermissions(t *testing.T) {
	actor := user(models.PermPostsCreate)

	if !policies.CanGrantRole(actor, role("a", models.PermPostsCreate)) {
		t.Error("a role within the actor's own permissions may be granted")
	}
	if policies.CanGrantRole(actor, role("b", models.PermPostsCreate, models.PermUsersDelete)) {
		t.Error("a role with a permission the actor lacks must be refused")
	}
}

func TestPostPoliciesFollowOwnershipAndPermissions(t *testing.T) {
	own := &models.Post{UserID: 1}
	foreign := &models.Post{UserID: 2}
	author := user(models.PermPostsEdit, models.PermPostsDelete)
	editor := user(models.PermPostsEdit, models.PermPostsEditAny, models.PermPostsDelete, models.PermPostsDeleteAny, models.PermPostsView)

	if policies.EditPost(own)(nil, author) != nil {
		t.Error("an author may edit their own post")
	}
	if policies.EditPost(foreign)(nil, author) == nil {
		t.Error("an author may not edit someone else's post")
	}
	if policies.EditPost(foreign)(nil, editor) != nil || policies.DeletePost(foreign)(nil, editor) != nil {
		t.Error("an editor may edit and delete any post")
	}
	if policies.ViewPost(foreign)(nil, author) == nil {
		t.Error("an author may not see someone else's post in the admin area")
	}
}

func TestOnlyASuperAdminMayManageASuperAdmin(t *testing.T) {
	target := &models.User{ID: 9, Roles: []models.Role{{Slug: models.SuperAdminSlug}}}
	manager := user(models.PermUsersEdit)
	super := &models.User{ID: 2, Access: &models.Access{Super: true}}

	if policies.ManageUser(models.PermUsersEdit, target)(nil, manager) == nil {
		t.Error("a user manager may not edit a Super Admin")
	}
	if policies.ManageUser(models.PermUsersEdit, target)(nil, super) != nil {
		t.Error("a Super Admin may edit a Super Admin")
	}
}
