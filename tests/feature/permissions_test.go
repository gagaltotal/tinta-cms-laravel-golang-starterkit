package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

// permissiont returns the permission with the name.
func permissiont(t *testing.T, c *laraveltest.Client, name string) models.Permission {
	t.Helper()
	found, err := model.Query[models.Permission]().WhereEq("name", name).First(c.Context())
	if err != nil {
		t.Fatalf("permission %q: %v", name, err)
	}

	return found
}

func TestTheSuperAdminListsThePermissions(t *testing.T) {
	c := tests.New(t)

	tests.Login(c, tests.AdminEmail, tests.AdminPassword)
	c.Get("/admin/roles/permissions").AssertOK().AssertInertia("Admin/Permissions/Index")
	c.Get("/admin/roles/permissions/create").AssertOK().AssertInertia("Admin/Permissions/Form")
}

// The list is paged six at a time so the column never grows without end.
func TestThePermissionListIsPagedSixAtATime(t *testing.T) {
	c := tests.New(t)

	tests.Login(c, tests.AdminEmail, tests.AdminPassword)
	c.Get("/admin/roles/permissions").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Equals("meta.current_page", 1).
				Equals("meta.per_page", 6).
				Equals("meta.from", 1).
				Equals("meta.to", 6).
				Count("permissions", 6).
				Etc()
		})
	c.Get("/admin/roles/permissions?page=2").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Equals("meta.current_page", 2).Equals("meta.from", 7).Count("permissions", 6).Etc()
		})
}

func TestTheSuperAdminAddsAPermission(t *testing.T) {
	c := tests.New(t)

	tests.Login(c, tests.AdminEmail, tests.AdminPassword)
	c.From("/admin/roles/permissions").Post("/admin/roles/permissions", url.Values{
		"name": {"reports.export"}, "label": {"Ekspor laporan"}, "group": {"Laporan"},
	}).AssertRedirect("/admin/roles/permissions")

	c.AssertDatabaseHas("permissions", db.Values{
		"name": "reports.export", "label": "Ekspor laporan", "group_name": "Laporan",
	})
}

func TestAPermissionNameMustBeUnique(t *testing.T) {
	c := tests.New(t)

	tests.Login(c, tests.AdminEmail, tests.AdminPassword)
	c.From("/admin/roles/permissions").Post("/admin/roles/permissions", url.Values{
		"name": {models.PermPostsView}, "label": {"Ganda"}, "group": {"Tulisan"},
	}).AssertInvalid("name")
}

func TestAPermissionNameUsesOnlySafeCharacters(t *testing.T) {
	c := tests.New(t)

	tests.Login(c, tests.AdminEmail, tests.AdminPassword)
	c.From("/admin/roles/permissions").Post("/admin/roles/permissions", url.Values{
		"name": {"posts view; DROP TABLE"}, "label": {"Aneh"}, "group": {"Tulisan"},
	}).AssertInvalid("name")
}

func TestTheSuperAdminEditsAPermission(t *testing.T) {
	c := tests.New(t)
	permission := permissiont(t, c, models.PermPostsPublish)

	tests.Login(c, tests.AdminEmail, tests.AdminPassword)
	c.Get("/admin/roles/permissions/" + itoa(permission.ID) + "/edit").AssertOK().AssertInertia("Admin/Permissions/Form")
	c.From("/admin/roles/permissions").Put("/admin/roles/permissions/"+itoa(permission.ID), url.Values{
		"name": {models.PermPostsPublish}, "label": {"Menerbitkan dan menjadwalkan"}, "group": {"Tulisan"},
	}).AssertRedirect("/admin/roles/permissions")

	c.AssertDatabaseHas("permissions", db.Values{"id": permission.ID, "label": "Menerbitkan dan menjadwalkan"})
}

func TestTheNameOfAPermissionThatShipsWithTheAppCannotChange(t *testing.T) {
	c := tests.New(t)
	permission := permissiont(t, c, models.PermPostsPublish)

	tests.Login(c, tests.AdminEmail, tests.AdminPassword)
	c.From("/admin/roles/permissions").Put("/admin/roles/permissions/"+itoa(permission.ID), url.Values{
		"name": {"tulisan.terbit"}, "label": {"Terbit"}, "group": {"Tulisan"},
	})

	c.AssertDatabaseHas("permissions", db.Values{"id": permission.ID, "name": models.PermPostsPublish})
	c.AssertDatabaseMissing("permissions", db.Values{"id": permission.ID, "name": "tulisan.terbit"})
}

func TestAPermissionThatShipsWithTheAppCannotBeDeleted(t *testing.T) {
	c := tests.New(t)
	permission := permissiont(t, c, models.PermPostsPublish)

	tests.Login(c, tests.AdminEmail, tests.AdminPassword)
	c.From("/admin/roles/permissions").Delete("/admin/roles/permissions/" + itoa(permission.ID))

	c.AssertDatabaseHas("permissions", db.Values{"id": permission.ID})
}

func TestAPermissionCannotBeDeletedWhileARoleHoldsIt(t *testing.T) {
	c := tests.New(t)
	custom := models.Permission{Name: "reports.view", Label: "Melihat laporan", GroupName: "Laporan"}
	if err := model.Create(c.Context(), &custom); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "administrator").First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Attach(c.Context(), &role, "permissions", custom.ID); err != nil {
		t.Fatal(err)
	}

	tests.Login(c, tests.AdminEmail, tests.AdminPassword)
	c.From("/admin/roles/permissions").Delete("/admin/roles/permissions/" + itoa(custom.ID))

	c.AssertDatabaseHas("permissions", db.Values{"id": custom.ID})
}

func TestTheSuperAdminDeletesAnUnusedPermission(t *testing.T) {
	c := tests.New(t)
	custom := models.Permission{Name: "reports.view", Label: "Melihat laporan", GroupName: "Laporan"}
	if err := model.Create(c.Context(), &custom); err != nil {
		t.Fatal(err)
	}

	tests.Login(c, tests.AdminEmail, tests.AdminPassword)
	c.From("/admin/roles/permissions").Delete("/admin/roles/permissions/" + itoa(custom.ID)).
		AssertRedirect("/admin/roles/permissions")

	c.AssertDatabaseMissing("permissions", db.Values{"id": custom.ID})
}

func TestOnlyTheSuperAdminManagesThePermissionList(t *testing.T) {
	c := tests.New(t)
	manager := tests.UserWithRole(c, "administrator")
	permission := permissiont(t, c, models.PermPostsView)

	tests.Login(c, manager.Email, tests.UserPassword)
	c.Get("/admin/roles/permissions").AssertForbidden()
	c.Get("/admin/roles/permissions/create").AssertForbidden()
	c.From("/admin/roles/permissions").Post("/admin/roles/permissions", url.Values{
		"name": {"reports.export"}, "label": {"Ekspor"}, "group": {"Laporan"},
	}).AssertForbidden()
	c.From("/admin/roles/permissions").Put("/admin/roles/permissions/"+itoa(permission.ID), url.Values{
		"name": {models.PermPostsView}, "label": {"Diubah"}, "group": {"Tulisan"},
	}).AssertForbidden()

	c.AssertDatabaseMissing("permissions", db.Values{"name": "reports.export"})
	c.AssertDatabaseHas("permissions", db.Values{"id": permission.ID, "label": "Melihat semua tulisan"})
}

func TestANewPermissionShowsUpInTheRoleForm(t *testing.T) {
	c := tests.New(t)
	custom := models.Permission{Name: "reports.view", Label: "Melihat laporan", GroupName: "Laporan"}
	if err := model.Create(c.Context(), &custom); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "editor").First(c.Context())
	if err != nil {
		t.Fatal(err)
	}

	tests.Login(c, tests.AdminEmail, tests.AdminPassword)
	c.Get("/admin/roles/" + itoa(role.ID) + "/edit").AssertOK().AssertSee("reports.view")
}
