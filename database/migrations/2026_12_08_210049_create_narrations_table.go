package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNarrationsTable(ctx context.Context) error {
	return schema.Create(ctx, "narrations", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("item_id").Unique()
		table.String("job_id")
		table.Timestamps()
	})
}
