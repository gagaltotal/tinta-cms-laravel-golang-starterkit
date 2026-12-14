package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSettingsAndActivityTables(ctx context.Context) error {
	if err := schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Text("value").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "activity_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("action").Length(100)
		table.String("subject_type").Length(100).Nullable()
		table.BigInteger("subject_id").Unsigned().Nullable()
		table.String("description")
		table.String("ip").Length(45)
		table.String("user_agent").Length(255).Nullable()
		table.Timestamps()

		table.Index("created_at")
		table.Index("action")
	})
}
