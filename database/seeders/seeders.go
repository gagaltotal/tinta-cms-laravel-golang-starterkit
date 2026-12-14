package seeders

import (
	"context"
	"database/sql"
	"errors"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// All lists the seeders. `db:seed` runs them, and running them again is safe.
var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	svc := services.From(ctx)
	production := config.From(ctx).App.Env == config.Production

	if production && svc.AdminPassword == services.DefaultAdminPassword {
		return errors.New("set CMS_ADMIN_PASSWORD in .env to a password of your own before seeding in production")
	}

	if err := syncPermissions(ctx); err != nil {
		return err
	}
	roles, err := syncRoles(ctx)
	if err != nil {
		return err
	}

	if _, err := ensureUser(ctx, svc.AdminName, svc.AdminEmail, svc.AdminPassword, "", roles[models.SuperAdminSlug]); err != nil {
		return err
	}

	if exists, err := model.Query[models.Setting]().Exists(ctx); err != nil {
		return err
	} else if !exists {
		if err := models.SaveSettings(ctx, models.DefaultSettings(config.From(ctx).App.Name)); err != nil {
			return err
		}
	}

	if svc.SeedDemo && !production {
		return seedDemo(ctx, svc.AdminEmail, svc.AdminPassword, roles)
	}

	return nil
}

// syncPermissions makes the permissions table match models.PermissionCatalogue.
func syncPermissions(ctx context.Context) error {
	for _, def := range models.PermissionCatalogue {
		_, _, err := model.UpdateOrCreate[models.Permission](ctx,
			db.Values{"name": def.Name},
			db.Values{"label": def.Label, "group_name": def.Group})
		if err != nil {
			return err
		}
	}

	return nil
}

// syncRoles creates the default roles and gives each its permissions. Roles
// that already exist keep the permissions an admin chose for them, except Super
// Admin, which always holds the whole catalogue.
func syncRoles(ctx context.Context) (map[string]models.Role, error) {
	permissions, err := model.Query[models.Permission]().Get(ctx)
	if err != nil {
		return nil, err
	}
	ids := map[string]int64{}
	all := make([]int64, 0, len(permissions))
	for _, p := range permissions {
		ids[p.Name] = p.ID
		all = append(all, p.ID)
	}

	roles := map[string]models.Role{}
	for _, def := range models.DefaultRoles {
		role, created, err := model.FirstOrCreate[models.Role](ctx,
			db.Values{"slug": def.Slug},
			db.Values{"name": def.Name, "description": def.Description, "is_system": def.System})
		if err != nil {
			return nil, err
		}
		roles[def.Slug] = role

		wanted := all
		if def.Slug != models.SuperAdminSlug {
			if !created {
				continue
			}
			wanted = make([]int64, 0, len(def.Permissions))
			for _, name := range def.Permissions {
				wanted = append(wanted, ids[name])
			}
		}
		if _, err := model.Sync(ctx, &role, "permissions", wanted); err != nil {
			return nil, err
		}
	}

	return roles, nil
}

// ensureUser creates the user if no account has the email, and gives a new
// account its role. An existing account is left exactly as it is.
func ensureUser(ctx context.Context, name, email, password, bio string, role models.Role) (models.User, error) {
	user, err := model.Query[models.User]().Where("email", "=", email).First(ctx)
	if err == nil {
		return user, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return user, err
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return user, err
	}
	user = models.User{Name: name, Email: email, Password: hashed, IsActive: true, EmailVerifiedAt: new(date.Now(ctx))}
	if bio != "" {
		user.Bio = &bio
	}
	if err := model.Create(ctx, &user); err != nil {
		return user, err
	}

	return user, model.Attach(ctx, &user, "roles", role.ID)
}
