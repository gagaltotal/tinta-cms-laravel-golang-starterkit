package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/session"
)

func createUsersTable(ctx context.Context) error {
	err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password")
		table.RememberToken()
		table.String("bio").Length(500).Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamp("last_login_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return session.CreateTable(ctx)
}
