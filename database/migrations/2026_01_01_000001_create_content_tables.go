package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createContentTables(ctx context.Context) error {
	if err := schema.Create(ctx, "media", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("path").Unique()
		table.String("original_name")
		table.String("mime_type").Length(100)
		table.BigInteger("size").Unsigned()
		table.Integer("width").Nullable()
		table.Integer("height").Nullable()
		table.String("alt_text").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "categories", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.String("description").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "tags", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.ForeignID("category_id").Nullable().References("categories").NullOnDelete()
		table.ForeignID("cover_id").Nullable().References("media").NullOnDelete()
		table.String("title")
		table.String("slug").Unique()
		table.String("excerpt").Length(500).Nullable()
		table.LongText("content")
		table.String("meta_description").Length(300).Nullable()
		table.String("status").Length(20).Default("draft")
		table.Boolean("featured").Default(false)
		table.SmallInteger("reading_minutes").Unsigned().Default(1)
		table.Timestamp("published_at").Nullable()
		table.Timestamps()

		table.Index("status", "published_at")
		table.Index("featured")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "post_tag", func(table *schema.Blueprint) {
		table.ForeignID("post_id").Constrained().CascadeOnDelete()
		table.ForeignID("tag_id").Constrained().CascadeOnDelete()
		table.Primary("post_id", "tag_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "pages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.String("title")
		table.String("slug").Unique()
		table.LongText("content")
		table.String("meta_description").Length(300).Nullable()
		table.String("status").Length(20).Default("draft")
		table.Timestamps()
	})
}
