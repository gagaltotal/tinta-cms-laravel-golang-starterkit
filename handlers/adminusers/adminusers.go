// Package adminusers manages user accounts and their roles.
package adminusers

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/policies"
	"app/support"
)

// Row is a user in the table.
type Row struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	Initials    string     `json:"initials"`
	Roles       []string   `json:"roles"`
	IsActive    bool       `json:"is_active"`
	IsSuper     bool       `json:"is_super"`
	IsSelf      bool       `json:"is_self"`
	Posts       int        `json:"posts"`
	LastLoginAt *time.Time `json:"last_login_at"`
	CreatedAt   time.Time  `json:"created_at"`
	CanEdit     bool       `json:"can_edit"`
	CanDelete   bool       `json:"can_delete"`
}

// Filters echo the list filters back to the page.
type Filters struct {
	Q      string `json:"q"`
	Role   string `json:"role"`
	Status string `json:"status"`
	Sort   string `json:"sort"`
	Dir    string `json:"dir"`
}

// RoleOption is a role in the filter and in the form.
type RoleOption struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description *string `json:"description"`
	Grantable   bool    `json:"grantable"`
}

var sortable = map[string]string{
	"name":       "name",
	"email":      "email",
	"created":    "created_at",
	"last_login": "last_login_at",
}

func roleOptions(r *web.Request, actor *models.User) ([]RoleOption, error) {
	roles, err := model.Query[models.Role]().With("permissions").OrderBy("id").Get(r)
	if err != nil {
		return nil, err
	}
	options := make([]RoleOption, 0, len(roles))
	for _, role := range roles {
		options = append(options, RoleOption{
			ID: role.ID, Name: role.Name, Slug: role.Slug, Description: role.Description,
			Grantable: policies.CanGrantRole(actor, role),
		})
	}

	return options, nil
}

// Index lists users with search, filters, sorting, and paging.
func Index(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)

	filters := Filters{
		Q:      support.Clean(support.Query(r, "q"), 80),
		Role:   support.Query(r, "role"),
		Status: support.Query(r, "status"),
	}
	sorting := support.SortFrom(r, sortable, "created", "desc")
	filters.Sort, filters.Dir = sorting.Key, sorting.Direction

	query := model.Query[models.User]().With("roles").WithCount("posts")
	if filters.Q != "" {
		pattern := support.Contains(filters.Q)
		query = query.WhereGroup(func(g *model.Builder[models.User]) *model.Builder[models.User] {
			return g.WhereLike("name", pattern, false).OrWhereLike("email", pattern, false)
		})
	}
	if id, err := strconv.ParseInt(filters.Role, 10, 64); err == nil && id > 0 {
		query = query.WhereExists(db.Table("role_user").
			WhereColumn("role_user.user_id", "=", "users.id").
			WhereEq("role_user.role_id", id))
	} else {
		filters.Role = ""
	}
	switch filters.Status {
	case "active":
		query = query.WhereEq("is_active", true)
	case "inactive":
		query = query.WhereEq("is_active", false)
	default:
		filters.Status = ""
	}
	if sorting.Desc() {
		query = query.OrderByDesc(sorting.Column)
	} else {
		query = query.OrderBy(sorting.Column)
	}

	paginator, err := query.Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}
	roles, err := roleOptions(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: "Pengguna"})

	return inertia.Render("Admin/Users/Index", inertia.Props{
		"users": support.Convert(paginator, func(u models.User) Row {
			row := Row{
				ID: u.ID, Name: u.Name, Email: u.Email, Initials: u.Initials(), IsActive: u.IsActive,
				IsSuper: u.HasRoleSlug(models.SuperAdminSlug), IsSelf: u.ID == actor.ID,
				LastLoginAt: u.LastLoginAt, CreatedAt: u.CreatedAt, Roles: []string{},
				CanEdit:   policies.ManageUser(models.PermUsersEdit, &u)(r, actor) == nil,
				CanDelete: u.ID != actor.ID && policies.ManageUser(models.PermUsersDelete, &u)(r, actor) == nil,
			}
			for _, role := range u.Roles {
				row.Roles = append(row.Roles, role.Name)
			}
			if u.PostsCount != nil {
				row.Posts = *u.PostsCount
			}

			return row
		}),
		"filters": filters,
		"roles":   roles,
	})
}

// UserForm is the form for one user.
type UserForm struct {
	Name                 string  `json:"name"`
	Email                string  `json:"email"`
	Bio                  string  `json:"bio"`
	Password             string  `json:"password"`
	PasswordConfirmation string  `json:"password_confirmation"`
	IsActive             bool    `json:"is_active"`
	Roles                []int64 `json:"roles"`
}

// Rules implements validation.Validator. The password is optional here: Store
// asks for it, Update leaves it alone when it is blank.
func (f *UserForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, support.Required, support.MaxChars(100)).Label("nama"),
		rule.Field(&f.Email, support.Required, support.Email, support.MaxChars(255)).Label("email"),
		rule.Field(&f.Bio, support.MaxChars(500)).Label("bio"),
		rule.Field(&f.Password,
			rule.Password.Message("Kata sandi minimal 12 karakter dengan huruf besar, huruf kecil, angka, dan simbol."),
			hash.Password, support.Confirmed).Label("kata sandi"),
		rule.Field(&f.Roles, support.MaxItems(20), rule.Each(model.Exists[models.Role]("id").Message("Peran tidak ditemukan.")).Label("peran")).Label("peran"),
	)
}

// FormUser is a user in the form.
type FormUser struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Email    string  `json:"email"`
	Bio      string  `json:"bio"`
	IsActive bool    `json:"is_active"`
	IsSelf   bool    `json:"is_self"`
	IsSuper  bool    `json:"is_super"`
	Roles    []int64 `json:"roles"`
}

func renderForm(r *web.Request, user *FormUser, title string) *web.Response {
	roles, err := roleOptions(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: title})

	return inertia.Render("Admin/Users/Form", inertia.Props{"user": user, "roles": roles})
}

// Create shows the empty form.
func Create(r *web.Request) *web.Response {
	return renderForm(r, nil, "Pengguna baru")
}

func find(r *web.Request) (models.User, error) {
	id, err := r.PathInt("user")
	if err != nil {
		return models.User{}, err
	}

	return model.Query[models.User]().With("roles").Find(r, id)
}

// Edit shows the form for a user.
func Edit(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	target, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageUser(models.PermUsersEdit, &target)); err != nil {
		return web.Fail(err)
	}

	form := FormUser{
		ID: target.ID, Name: target.Name, Email: target.Email, IsActive: target.IsActive,
		IsSelf: target.ID == actor.ID, IsSuper: target.HasRoleSlug(models.SuperAdminSlug), Roles: []int64{},
	}
	if target.Bio != nil {
		form.Bio = *target.Bio
	}
	for _, role := range target.Roles {
		form.Roles = append(form.Roles, role.ID)
	}

	return renderForm(r, &form, "Edit: "+target.Name)
}

func emailTaken(ctx context.Context, email string, ignoreID int64) (bool, error) {
	return model.Query[models.User]().WhereEq("email", email).WhereNe("id", ignoreID).Exists(ctx)
}

func roleError(err error) (*web.Response, bool) {
	if grant, ok := errors.AsType[*actions.GrantError](err); ok {
		return web.Invalid("roles", grant.Error()), true
	}

	return nil, false
}

// Store creates a user.
func Store(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	form, err := r.Validate[UserForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Password == "" {
		return web.Invalid("password", "Kata sandi wajib diisi.")
	}
	email := strings.ToLower(strings.TrimSpace(form.Email))
	if taken, err := emailTaken(r, email, 0); err != nil {
		return web.Fail(err)
	} else if taken {
		return web.Invalid("email", "Email ini sudah terdaftar.")
	}
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: strings.TrimSpace(form.Name), Email: email, Password: hashed, IsActive: form.IsActive}
	if bio := strings.TrimSpace(form.Bio); bio != "" {
		user.Bio = &bio
	}
	user.EmailVerifiedAt = new(date.Now(r))

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &user); err != nil {
			return err
		}

		return actions.SyncUserRoles(ctx, actor, &user, form.Roles)
	})
	if err != nil {
		if res, ok := roleError(err); ok {
			return res
		}

		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "user.created", Description: "Menambah pengguna " + user.Email,
		SubjectType: "user", SubjectID: user.ID,
	})
	support.Success(r, "Pengguna ditambahkan.")

	return web.Redirect("/admin/users")
}

// lastSuperAdmin reports whether changing the target would leave the system
// without an active Super Admin.
func lastSuperAdmin(ctx context.Context, target *models.User) (bool, error) {
	if !target.HasRoleSlug(models.SuperAdminSlug) {
		return false, nil
	}
	others, err := models.ActiveSuperAdmins(ctx, target.ID)

	return others == 0, err
}

// Update saves a user. An administrator can't deactivate themselves or change
// their own roles here; the account page covers their own password.
func Update(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	target, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ManageUser(models.PermUsersEdit, &target)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UserForm]()
	if err != nil {
		return web.Fail(err)
	}

	self := target.ID == actor.ID
	email := strings.ToLower(strings.TrimSpace(form.Email))
	if taken, err := emailTaken(r, email, target.ID); err != nil {
		return web.Fail(err)
	} else if taken {
		return web.Invalid("email", "Email ini sudah terdaftar.")
	}

	values := db.Values{"name": strings.TrimSpace(form.Name), "email": email, "bio": nil}
	if bio := strings.TrimSpace(form.Bio); bio != "" {
		values["bio"] = bio
	}
	if form.Password != "" && !self {
		hashed, err := hash.Make(r, form.Password)
		if err != nil {
			return web.Fail(err)
		}
		values["password"] = hashed
	}

	if !self {
		values["is_active"] = form.IsActive
		if !form.IsActive {
			if last, err := lastSuperAdmin(r, &target); err != nil {
				return web.Fail(err)
			} else if last {
				return web.Invalid("is_active", "Akun Super Admin terakhir tidak dapat dinonaktifkan.")
			}
		}
		super, err := model.Query[models.Role]().WhereEq("slug", models.SuperAdminSlug).First(r)
		if err != nil {
			return web.Fail(err)
		}
		keepsSuper := false
		for _, id := range form.Roles {
			keepsSuper = keepsSuper || id == super.ID
		}
		if !keepsSuper {
			if last, err := lastSuperAdmin(r, &target); err != nil {
				return web.Fail(err)
			} else if last {
				return web.Invalid("roles", "Peran Super Admin tidak dapat dicabut dari akun Super Admin terakhir.")
			}
		}
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &target, values); err != nil {
			return err
		}
		if self {
			return nil
		}

		return actions.SyncUserRoles(ctx, actor, &target, form.Roles)
	})
	if err != nil {
		if res, ok := roleError(err); ok {
			return res
		}

		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "user.updated", Description: "Memperbarui pengguna " + email,
		SubjectType: "user", SubjectID: target.ID,
	})
	support.Success(r, "Pengguna diperbarui.")

	return web.Redirect("/admin/users")
}

// Destroy deletes a user. Their posts and pages move to the administrator who
// deletes them, so no content is lost.
func Destroy(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	target, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if target.ID == actor.ID {
		support.Failure(r, "Anda tidak dapat menghapus akun Anda sendiri.")

		return web.Back()
	}
	if err := auth.Authorize(r, policies.ManageUser(models.PermUsersDelete, &target)); err != nil {
		return web.Fail(err)
	}
	if last, err := lastSuperAdmin(r, &target); err != nil {
		return web.Fail(err)
	} else if last {
		support.Failure(r, "Akun Super Admin terakhir tidak dapat dihapus.")

		return web.Back()
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		for _, table := range []string{"posts", "pages"} {
			if _, err := db.Table(table).WhereEq("user_id", target.ID).Update(ctx, db.Values{"user_id": actor.ID}); err != nil {
				return err
			}
		}

		return model.Delete(ctx, &target)
	})
	if err != nil {
		return web.Fail(err)
	}
	actions.Record(r, actions.Activity{
		Action: "user.deleted", Description: "Menghapus pengguna " + target.Email,
		SubjectType: "user", SubjectID: target.ID,
	})
	support.Success(r, "Pengguna dihapus. Tulisan dan halamannya dipindahkan ke Anda.")

	return web.Redirect("/admin/users")
}
