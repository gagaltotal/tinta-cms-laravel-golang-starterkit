package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAnAuthorOnlySeesAndEditsTheirOwnPosts(t *testing.T) {
	c := tests.New(t)
	mine := tests.UserWithRole(c, "author")
	theirs := tests.UserWithRole(c, "author")
	own := tests.Post(c, mine, func(p *models.Post) { p.Title, p.Slug = "Punya saya", "punya-saya" })
	other := tests.Post(c, theirs, func(p *models.Post) { p.Title, p.Slug = "Punya dia", "punya-dia" })

	tests.Login(c, mine.Email, tests.UserPassword)
	c.Get("/admin/posts").AssertOK().AssertProp("posts.meta.total", 1)
	c.Get("/admin/posts/" + itoa(own.ID) + "/edit").AssertOK().AssertInertia("Admin/Posts/Form")
	c.Get("/admin/posts/" + itoa(other.ID) + "/edit").AssertNotFound()
	c.Delete("/admin/posts/" + itoa(other.ID)).AssertNotFound()
	c.AssertDatabaseHas("posts", db.Values{"id": other.ID})
}

func TestAnEditorEditsAnyPostButManagesNoUsers(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	post := tests.Post(c, writer)
	editor := tests.UserWithRole(c, "editor")

	tests.Login(c, editor.Email, tests.UserPassword)
	c.Get("/admin/posts/" + itoa(post.ID) + "/edit").AssertOK()
	c.Get("/admin/users").AssertForbidden()
	c.Get("/admin/roles").AssertForbidden()
	c.Get("/admin/settings").AssertForbidden()
	c.Get("/admin/activity").AssertForbidden()
}

func TestAMemberHasNoAccessToTheAdminArea(t *testing.T) {
	c := tests.New(t)
	member := tests.UserWithRole(c, "member")

	tests.Login(c, member.Email, tests.UserPassword)
	c.Get("/admin").AssertForbidden()
	c.Get("/admin/posts").AssertForbidden()
}

func TestAnAdministratorCannotTouchTheSuperAdmin(t *testing.T) {
	c := tests.New(t)
	boss, err := model.Query[models.User]().Where("email", "=", tests.AdminEmail).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	manager := tests.UserWithRole(c, "administrator")

	tests.Login(c, manager.Email, tests.UserPassword)
	c.Get("/admin/users/" + itoa(boss.ID) + "/edit").AssertForbidden()
	c.Delete("/admin/users/" + itoa(boss.ID)).AssertForbidden()
	c.AssertDatabaseHas("users", db.Values{"id": boss.ID})
}

func TestAnAdministratorCannotGiveAnyoneTheSuperAdminRole(t *testing.T) {
	c := tests.New(t)
	manager := tests.UserWithRole(c, "administrator")
	super, err := model.Query[models.Role]().WhereEq("slug", models.SuperAdminSlug).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}

	tests.Login(c, manager.Email, tests.UserPassword)
	c.From("/admin/users/create").Post("/admin/users", url.Values{
		"name": {"Eskalasi"}, "email": {"esc@example.com"},
		"password": {"Sandi#Kuat-2026"}, "password_confirmation": {"Sandi#Kuat-2026"},
		"is_active": {"true"}, "roles": {itoa(super.ID)},
	})
	c.AssertDatabaseMissing("role_user", db.Values{"role_id": super.ID, "user_id": manager.ID})
	count, err := model.Query[models.User]().Where("email", "=", "esc@example.com").Count(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("the user was created even though it asked for the Super Admin role")
	}
}

func TestTheSuperAdminRoleCannotBeEditedOrDeleted(t *testing.T) {
	c := tests.New(t)
	super, err := model.Query[models.Role]().WhereEq("slug", models.SuperAdminSlug).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}

	tests.Login(c, tests.AdminEmail, tests.AdminPassword)
	c.From("/admin/roles").Put("/admin/roles/"+itoa(super.ID), url.Values{"name": {"Diubah"}}).AssertForbidden()
	c.From("/admin/roles").Delete("/admin/roles/" + itoa(super.ID))
	c.AssertDatabaseHas("roles", db.Values{"id": super.ID, "slug": models.SuperAdminSlug})
}

func TestSystemRolesCannotBeDeleted(t *testing.T) {
	c := tests.New(t)
	editor, err := model.Query[models.Role]().WhereEq("slug", "editor").First(c.Context())
	if err != nil {
		t.Fatal(err)
	}

	tests.Login(c, tests.AdminEmail, tests.AdminPassword)
	c.From("/admin/roles").Delete("/admin/roles/" + itoa(editor.ID))
	c.AssertDatabaseHas("roles", db.Values{"id": editor.ID})
}

func TestARoleManagerCannotGrantAPermissionTheyLack(t *testing.T) {
	c := tests.New(t)
	root := c.Context()
	role := models.Role{Name: "Pengelola Peran", Slug: "pengelola-peran"}
	if err := model.Create(root, &role); err != nil {
		t.Fatal(err)
	}
	grant := func(names ...string) {
		perms, err := model.Query[models.Permission]().WhereIn("name", toAny(names)).Get(root)
		if err != nil {
			t.Fatal(err)
		}
		ids := make([]int64, 0, len(perms))
		for _, p := range perms {
			ids = append(ids, p.ID)
		}
		if _, err := model.Sync(root, &role, "permissions", ids); err != nil {
			t.Fatal(err)
		}
	}
	grant(models.PermAdminAccess, models.PermRolesManage)
	user := c.Create(factories.User)
	if err := model.Attach(root, &user, "roles", role.ID); err != nil {
		t.Fatal(err)
	}

	posts, err := model.Query[models.Permission]().WhereEq("name", models.PermPostsCreate).First(root)
	if err != nil {
		t.Fatal(err)
	}

	tests.Login(c, user.Email, tests.UserPassword)
	c.From("/admin/roles/create").Post("/admin/roles", url.Values{"name": {"Eskalasi"}, "permissions": {itoa(posts.ID)}})
	count, err := model.Query[models.Role]().WhereEq("name", "Eskalasi").Count(root)
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("a role manager created a role holding a permission they do not have")
	}
}

func TestAUserCannotDeleteTheirOwnAccountFromTheUserList(t *testing.T) {
	c := tests.New(t)
	boss, err := model.Query[models.User]().Where("email", "=", tests.AdminEmail).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}

	tests.Login(c, tests.AdminEmail, tests.AdminPassword)
	c.From("/admin/users").Delete("/admin/users/" + itoa(boss.ID))
	c.AssertDatabaseHas("users", db.Values{"id": boss.ID})
}

func TestMassAssignmentCannotChangeThePostOwner(t *testing.T) {
	c := tests.New(t)
	writer := tests.UserWithRole(c, "author")
	victim := tests.UserWithRole(c, "author")

	tests.Login(c, writer.Email, tests.UserPassword)
	c.From("/admin/posts/create").Post("/admin/posts", url.Values{
		"title": {"Milik saya"}, "content": {"isi"}, "status": {"draft"},
		"user_id": {itoa(victim.ID)}, "id": {"999"},
	})
	post, err := model.Query[models.Post]().WhereEq("title", "Milik saya").First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	if post.UserID != writer.ID || post.ID == 999 {
		t.Fatalf("form fields set columns they must not: user_id=%d id=%d", post.UserID, post.ID)
	}
}
