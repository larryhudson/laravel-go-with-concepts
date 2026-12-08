package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBookmarksTable(ctx context.Context) error {
	return schema.Create(ctx, "bookmarks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Text("url")
		table.Timestamps()

		table.Index("user_id", "created_at")
	})
}
