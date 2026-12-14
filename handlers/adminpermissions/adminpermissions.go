// Package adminpermissions manages the permissions a role may hold.
package adminpermissions

import (
	"sort"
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

const (
	listPath = "/admin/roles/permissions"

	// perPage keeps the list short on phones. The permission catalogue grows
	// slowly, so a small page is easier to scan than one long column.
	perPage = 6
)

// Row is a permission in the list.
type Row struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Label string `json:"label"`
	Group string `json:"group"`
	Roles int    `json:"roles"`
	Core  bool   `json:"core"`
}

// PermForm is the form for one permission.
type PermForm struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Label string `json:"label"`
	Group string `json:"group"`
}

// rules builds the validation rules. A permission that is being edited ignores
// its own row when checking the name, so saving without a rename is allowed.
func rules(form *PermForm, ignoreID int64) []validation.FieldRules {
	unique := model.Unique[models.Permission]("name").Message("Nama hak akses ini sudah dipakai.")
	if ignoreID != 0 {
		unique = unique.Ignore(ignoreID)
	}

	return []validation.FieldRules{
		rule.Field(&form.Name, support.Required, support.MaxChars(100), unique,
			rule.Regex(`^[a-z0-9]+([._-][a-z0-9]+)*$`).
				Message(":Attribute hanya boleh berisi huruf kecil, angka, titik, garis bawah, atau strip.")).
			Label("nama hak akses"),
		rule.Field(&form.Label, support.Required, support.MaxChars(100)).Label("label"),
		rule.Field(&form.Group, support.Required, support.MaxChars(60)).Label("grup"),
	}
}

// Index lists one page of permissions with the number of roles that hold each one.
func Index(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	query := model.Query[models.Permission]().WithCount("roles").OrderBy("group_name").OrderBy("label")
	paginator, err := query.Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: "Hak akses"})

	page := support.Convert(paginator, func(permission models.Permission) Row {
		row := Row{
			ID: permission.ID, Name: permission.Name, Label: permission.Label,
			Group: permission.GroupName, Core: isCore(permission.Name),
		}
		if permission.RolesCount != nil {
			row.Roles = *permission.RolesCount
		}

		return row
	})

	return inertia.Render("Admin/Permissions/Index", inertia.Props{
		"permissions": page.Data,
		"meta":        page.Meta,
		"canManage":   actor.Access.Super,
	})
}

func isCore(name string) bool {
	for _, def := range models.PermissionCatalogue {
		if def.Name == name {
			return true
		}
	}

	return false
}

// requireSuper keeps permission management to the accounts that hold every
// permission, because adding or renaming one affects what the whole app allows.
func requireSuper(r *web.Request) error {
	if models.CurrentUser(r).Access.Super {
		return nil
	}

	return auth.Deny("Hanya Super Admin yang dapat mengelola daftar hak akses.")
}

func find(r *web.Request) (models.Permission, error) {
	id, err := r.PathInt("permission")
	if err != nil {
		return models.Permission{}, err
	}

	return model.Find[models.Permission](r, id)
}

func renderForm(r *web.Request, permission *PermForm, groups []string, title string, locked bool) *web.Response {
	head.Merge(r, head.Head{Title: title})

	return inertia.Render("Admin/Permissions/Form", inertia.Props{
		"permission": permission,
		"groups":     groups,
		"locked":     locked,
	})
}

// Create shows the empty form.
func Create(r *web.Request) *web.Response {
	if err := requireSuper(r); err != nil {
		return web.Fail(err)
	}

	return renderForm(r, nil, groupNames(r), "Hak akses baru", false)
}

// Edit shows the form for a permission.
func Edit(r *web.Request) *web.Response {
	if err := requireSuper(r); err != nil {
		return web.Fail(err)
	}
	permission, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form := PermForm{
		ID: permission.ID, Name: permission.Name, Label: permission.Label, Group: permission.GroupName,
	}

	return renderForm(r, &form, groupNames(r), "Edit hak akses: "+permission.Label, isCore(permission.Name))
}

// groupNames lists the groups already in use, so the form can suggest them.
func groupNames(r *web.Request) []string {
	rows, err := model.Query[models.Permission]().OrderBy("group_name").Get(r)
	if err != nil {
		return nil
	}
	names := make([]string, 0)
	for _, permission := range rows {
		names = append(names, permission.GroupName)
	}
	for _, def := range models.PermissionCatalogue {
		names = append(names, def.Group)
	}
	seen := map[string]struct{}{}
	unique := make([]string, 0, len(names))
	for _, name := range names {
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		unique = append(unique, name)
	}
	sort.Strings(unique)

	return unique
}

// Store creates a permission.
func Store(r *web.Request) *web.Response {
	if err := requireSuper(r); err != nil {
		return web.Fail(err)
	}
	var form PermForm
	if err := r.ValidateInto(&form, rules(&form, 0)...); err != nil {
		return web.Fail(err)
	}
	permission := models.Permission{
		Name:      strings.TrimSpace(form.Name),
		Label:     strings.TrimSpace(form.Label),
		GroupName: strings.TrimSpace(form.Group),
	}
	if err := model.Create(r, &permission); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "permission.created", Description: "Menambah hak akses “" + permission.Name + "”",
		SubjectType: "permission", SubjectID: permission.ID,
	})
	support.Success(r, "Hak akses dibuat.")

	return web.Redirect(listPath)
}

// Update saves a permission. The name of a permission that ships with the
// application is fixed, because the code checks it by name; only its label and
// group may change.
func Update(r *web.Request) *web.Response {
	if err := requireSuper(r); err != nil {
		return web.Fail(err)
	}
	permission, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	var form PermForm
	if err := r.ValidateInto(&form, rules(&form, permission.ID)...); err != nil {
		return web.Fail(err)
	}
	if !isCore(permission.Name) {
		permission.Name = strings.TrimSpace(form.Name)
	}
	permission.Label = strings.TrimSpace(form.Label)
	permission.GroupName = strings.TrimSpace(form.Group)
	if err := model.Save(r, &permission); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "permission.updated", Description: "Memperbarui hak akses “" + permission.Name + "”",
		SubjectType: "permission", SubjectID: permission.ID,
	})
	support.Success(r, "Hak akses disimpan.")

	return web.Redirect(listPath)
}

// Destroy deletes a permission no role holds. Permissions the application ships
// with stay, because the seeder recreates them.
func Destroy(r *web.Request) *web.Response {
	if err := requireSuper(r); err != nil {
		return web.Fail(err)
	}
	permission, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if isCore(permission.Name) {
		support.Failure(r, "Hak akses bawaan aplikasi tidak dapat dihapus.")

		return web.Back()
	}
	holders, err := db.Table("permission_role").WhereEq("permission_id", permission.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if holders > 0 {
		support.Failure(r, "Hak akses ini masih dipakai peran. Lepaskan dari peran terlebih dahulu.")

		return web.Back()
	}
	if err := model.Delete(r, &permission); err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "permission.deleted", Description: "Menghapus hak akses “" + permission.Name + "”",
		SubjectType: "permission", SubjectID: permission.ID,
	})
	support.Success(r, "Hak akses dihapus.")

	return web.Redirect(listPath)
}
