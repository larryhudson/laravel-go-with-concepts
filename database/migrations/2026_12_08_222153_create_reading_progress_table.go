package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createReadingProgressTable(ctx context.Context) error {
	return schema.Create(ctx, "reading_progress", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("item_id").Unique()
		table.Integer("paragraph").Default(0)
		table.Integer("within").Default(0)
		table.Integer("percent").Default(0)
		table.Timestamp("finished_at").Nullable()
		table.Timestamps()
	})
}
