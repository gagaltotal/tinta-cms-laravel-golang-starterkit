package commands

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// CMSAdmin creates a Super Admin, or resets the password of an existing user.
// It is the way back in when everyone is locked out. Run it interactively, or
// set CMS_NEW_PASSWORD for a script.
type CMSAdmin struct {
	email string
	name  string
}

func (*CMSAdmin) Name() string { return "cms:admin" }
func (*CMSAdmin) Description() string {
	return "Create a Super Admin, or reset the password of an existing user and make them Super Admin"
}

func (c *CMSAdmin) Flags(flags *flag.FlagSet) {
	flags.StringVar(&c.email, "email", "", "Email address of the account")
	flags.StringVar(&c.name, "name", "Administrator", "Name for a new account")
}

func (c *CMSAdmin) Run(ctx context.Context, out *console.Console) error {
	email := strings.ToLower(strings.TrimSpace(c.email))
	if email == "" {
		answer, err := out.Ask(ctx, "Email address", console.Required())
		if err != nil {
			return err
		}
		email = strings.ToLower(strings.TrimSpace(answer))
	}

	// Scripts and containers have no one to answer a prompt: they pass the
	// password in the environment instead of on the command line, where other
	// users of the machine could read it.
	password := os.Getenv("CMS_NEW_PASSWORD")
	if password == "" {
		var err error
		if password, err = out.Secret(ctx, "New password (12+ characters)", console.Required()); err != nil {
			return err
		}
	}
	if len([]rune(password)) < 12 {
		return errors.New("the password must have at least 12 characters")
	}
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	role, err := model.Query[models.Role]().WhereEq("slug", models.SuperAdminSlug).First(ctx)
	if err != nil {
		return errors.New("the Super Admin role does not exist yet: run `migrate` and `db:seed` first")
	}

	user, err := model.Query[models.User]().With("roles").Where("email", "=", email).First(ctx)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		user = models.User{Name: c.name, Email: email, Password: hashed, IsActive: true, EmailVerifiedAt: new(date.Now(ctx))}
		if err := model.Create(ctx, &user); err != nil {
			return err
		}
		if err := model.Attach(ctx, &user, "roles", role.ID); err != nil {
			return err
		}
		out.Successf("Created Super Admin %s.", email)
	case err != nil:
		return err
	default:
		values := db.Values{"password": hashed, "is_active": true}
		if err := model.Update(ctx, &user, values); err != nil {
			return err
		}
		if !user.HasRoleSlug(models.SuperAdminSlug) {
			if err := model.Attach(ctx, &user, "roles", role.ID); err != nil {
				return err
			}
		}
		out.Successf("Reset the password of %s and made them Super Admin.", email)
	}

	return nil
}

var _ laravel.Command = (*CMSAdmin)(nil)
