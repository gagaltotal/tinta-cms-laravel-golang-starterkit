// Package adminroles manages roles and the permissions they hold.
package adminroles

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support"
)

// Row is a role in the list.
type Row struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description *string `json:"description"`
	IsSystem    bool    `json:"is_system"`
	IsSuper     bool    `json:"is_super"`
	Users       int     `json:"users"`
	Permissions int     `json:"permissions"`
}

// Index lists the roles.
func Index(r *web.Request) *web.Response {
	roles, err := model.Query[models.Role]().WithCount("users", "permissions").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	rows := make([]Row, 0, len(roles))
	for _, role := range roles {
		row := Row{
			ID: role.ID, Name: role.Name, Slug: role.Slug, Description: role.Description,
			IsSystem: role.IsSystem, IsSuper: role.Slug == models.SuperAdminSlug,
		}
		if role.UsersCount != nil {
			row.Users = *role.UsersCount
		}
		if role.PermissionsCount != nil {
			row.Permissions = *role.PermissionsCount
		}
		if row.IsSuper {
			// Super Admin holds every permission, including ones added later.
			total, err := model.Query[models.Permission]().Count(r)
			if err == nil {
				row.Permissions = total
			}
		}
		rows = append(rows, row)
	}
	head.Merge(r, head.Head{Title: "Peran"})

	return inertia.Render("Admin/Roles/Index", inertia.Props{"roles": rows})
}

// PermissionItem is a permission in the role form.
type PermissionItem struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Label string `json:"label"`
	// Held is true when the signed-in user holds the permission, which is
	// required to give it to a role.
	Held bool `json:"held"`
}

// PermissionGroup is a group of permissions.
type PermissionGroup struct {
	Group string           `json:"group"`
	Items []PermissionItem `json:"items"`
}

// FormRole is a role in the form.
type FormRole struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description string  `json:"description"`
	IsSystem    bool    `json:"is_system"`
	IsSuper     bool    `json:"is_super"`
	Permissions []int64 `json:"permissions"`
}

func groups(r *web.Request, actor *models.User) ([]PermissionGroup, error) {
	permissions, err := model.Query[models.Permission]().OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}
	var result []PermissionGroup
	for _, permission := range permissions {
		item := PermissionItem{ID: permission.ID, Name: permission.Name, Label: permission.Label, Held: actor.Access.Can(permission.Name)}
		if i := slices.IndexFunc(result, func(g PermissionGroup) bool { return g.Group == permission.GroupName }); i >= 0 {
			result[i].Items = append(result[i].Items, item)
		} else {
			result = append(result, PermissionGroup{Group: permission.GroupName, Items: []PermissionItem{item}})
		}
	}

	return result, nil
}

func renderForm(r *web.Request, role *FormRole, title string) *web.Response {
	groups, err := groups(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: title})

	return inertia.Render("Admin/Roles/Form", inertia.Props{"role": role, "groups": groups})
}

// Create shows the empty form.
func Create(r *web.Request) *web.Response {
	return renderForm(r, nil, "Peran baru")
}

func find(r *web.Request) (models.Role, error) {
	id, err := r.PathInt("role")
	if err != nil {
		return models.Role{}, err
	}

	return model.Query[models.Role]().With("permissions").Find(r, id)
}

// Edit shows the form for a role.
func Edit(r *web.Request) *web.Response {
	role, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form := FormRole{
		ID: role.ID, Name: role.Name, Slug: role.Slug, IsSystem: role.IsSystem,
		IsSuper: role.Slug == models.SuperAdminSlug, Permissions: []int64{},
	}
	if role.Description != nil {
		form.Description = *role.Description
	}
	for _, permission := range role.Permissions {
		form.Permissions = append(form.Permissions, permission.ID)
	}

	return renderForm(r, &form, "Edit peran: "+role.Name)
}

// RoleForm is the role form.
type RoleForm struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Permissions []int64 `json:"permissions"`
}

// Rules implements validation.Validator.
func (f *RoleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, support.Required, support.MaxChars(60)).Label("nama peran"),
		rule.Field(&f.Description, support.MaxChars(200)).Label("deskripsi"),
		rule.Field(&f.Permissions, support.MaxItems(100),
			rule.Each(model.Exists[models.Permission]("id").Message("Hak akses tidak ditemukan.")).Label("hak akses")).Label("hak akses"),
	)
}

// checkGrantable makes sure the actor holds every permission they add to the
// role, so a role manager can't hand out powers they don't have.
func checkGrantable(r *web.Request, actor *models.User, current, requested []int64) *web.Response {
	added := make([]int64, 0)
	for _, id := range requested {
		if !slices.Contains(current, id) {
			added = append(added, id)
		}
	}
	if len(added) == 0 {
		return nil
	}
	permissions, err := model.Query[models.Permission]().WhereIn("id", added).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, permission := range permissions {
		if !actor.Access.Can(permission.Name) {
			return web.Invalid("permissions", "Anda tidak dapat memberikan hak akses “"+permission.Label+"” karena Anda sendiri tidak memilikinya.")
		}
	}

	return nil
}

func description(s string) *string {
	if s = strings.TrimSpace(s); s != "" {
		return &s
	}

	return nil
}

// Store creates a role.
func Store(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	form, err := r.Validate[RoleForm]()
	if err != nil {
		return web.Fail(err)
	}
	if res := checkGrantable(r, actor, nil, form.Permissions); res != nil {
		return res
	}
	name := strings.TrimSpace(form.Name)
	slug, err := support.UniqueSlug(r, "roles", name, 0)
	if err != nil {
		return web.Fail(err)
	}

	role := models.Role{Name: name, Slug: slug, Description: description(form.Description)}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &role); err != nil {
			return err
		}
		_, err := model.Sync(ctx, &role, "permissions", form.Permissions)

		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "role.created", Description: "Membuat peran “" + role.Name + "”",
		SubjectType: "role", SubjectID: role.ID,
	})
	support.Success(r, "Peran dibuat.")

	return web.Redirect("/admin/roles")
}

// Update saves a role. The Super Admin role can't be edited, because it holds
// every permission by definition.
func Update(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	role, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if role.Slug == models.SuperAdminSlug {
		return web.Fail(auth.Deny("Peran Super Admin tidak dapat diubah."))
	}
	form, err := r.Validate[RoleForm]()
	if err != nil {
		return web.Fail(err)
	}
	current := make([]int64, 0, len(role.Permissions))
	for _, permission := range role.Permissions {
		current = append(current, permission.ID)
	}
	if res := checkGrantable(r, actor, current, form.Permissions); res != nil {
		return res
	}

	if !role.IsSystem {
		role.Name = strings.TrimSpace(form.Name)
	}
	role.Description = description(form.Description)
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Save(ctx, &role); err != nil {
			return err
		}
		_, err := model.Sync(ctx, &role, "permissions", form.Permissions)

		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "role.updated", Description: "Memperbarui peran “" + role.Name + "”",
		SubjectType: "role", SubjectID: role.ID,
	})
	support.Success(r, "Peran disimpan.")

	return web.Redirect("/admin/roles")
}

// Destroy deletes a role that no one holds. System roles stay.
func Destroy(r *web.Request) *web.Response {
	role, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if role.IsSystem {
		support.Failure(r, "Peran bawaan sistem tidak dapat dihapus.")

		return web.Back()
	}
	holders, err := db.Table("role_user").WhereEq("role_id", role.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if holders > 0 {
		support.Failure(r, "Peran ini masih dipakai pengguna. Pindahkan penggunanya terlebih dahulu.")

		return web.Back()
	}
	if err := model.Delete(r, &role); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "role.deleted", Description: "Menghapus peran “" + role.Name + "”",
		SubjectType: "role", SubjectID: role.ID,
	})
	support.Success(r, "Peran dihapus.")

	return web.Redirect("/admin/roles")
}
