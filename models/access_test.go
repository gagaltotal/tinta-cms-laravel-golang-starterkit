package models_test

import (
	"testing"

	"app/models"
)

func TestAccessChecksPermissions(t *testing.T) {
	access := &models.Access{Permissions: map[string]struct{}{models.PermPostsCreate: {}}}

	if !access.Can(models.PermPostsCreate) || access.Can(models.PermUsersDelete) {
		t.Fatal("Can must be true only for permissions the user holds")
	}
	if !access.CanAll(models.PermPostsCreate) || access.CanAll(models.PermPostsCreate, models.PermUsersDelete) {
		t.Fatal("CanAll must need every permission")
	}
}

func TestSuperAdminsHoldEveryPermissionIncludingFutureOnes(t *testing.T) {
	access := &models.Access{Super: true}

	if !access.Can("something.added.later") {
		t.Fatal("a Super Admin must pass every check")
	}
	if got := len(access.List()); got != len(models.PermissionCatalogue) {
		t.Fatalf("List has %d permissions, the catalogue has %d", got, len(models.PermissionCatalogue))
	}
}

func TestANilAccessGrantsNothing(t *testing.T) {
	var access *models.Access

	if access.Can(models.PermAdminAccess) || access.HasRole("author") || len(access.List()) != 0 {
		t.Fatal("a nil Access must deny everything")
	}
}

func TestEveryPermissionOfADefaultRoleIsInTheCatalogue(t *testing.T) {
	known := map[string]bool{}
	for _, def := range models.PermissionCatalogue {
		if known[def.Name] {
			t.Errorf("permission %q is listed twice", def.Name)
		}
		known[def.Name] = true
	}
	for _, role := range models.DefaultRoles {
		for _, name := range role.Permissions {
			if !known[name] {
				t.Errorf("role %q holds %q, which is not in the catalogue", role.Slug, name)
			}
		}
	}
}

func TestInitials(t *testing.T) {
	cases := map[string]string{"Raka Penulis": "RP", "Sekar": "S", "  ": "?", "ayu putri lestari": "AL"}
	for name, want := range cases {
		if got := (models.User{Name: name}).Initials(); got != want {
			t.Errorf("Initials(%q) = %q, want %q", name, got, want)
		}
	}
}
