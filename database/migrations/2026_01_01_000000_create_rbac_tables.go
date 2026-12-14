package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRBACTables(ctx context.Context) error {
	if err := schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.String("description").Nullable()
		table.Boolean("is_system").Default(false)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("label")
		table.String("group_name")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "permission_role", func(table *schema.Blueprint) {
		table.ForeignID("permission_id").Constrained().CascadeOnDelete()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.Primary("permission_id", "role_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "role_user", func(table *schema.Blueprint) {
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Primary("role_id", "user_id")
	})
}
