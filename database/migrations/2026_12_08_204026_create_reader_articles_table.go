package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// item_id has no foreign key: Reader view is generic over its items, and the
// bookmark.remove synchronization forgets articles instead...
func createReaderArticlesTable(ctx context.Context) error {
	return schema.Create(ctx, "reader_articles", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("item_id").Unique()
		table.Text("url")
		table.String("status")
		table.Text("title").Default("")
		table.Text("byline").Default("")
		table.Text("site_name").Default("")
		table.Text("excerpt").Default("")
		table.Text("content").Default("")
		table.Text("problem").Default("")
		table.Timestamps()
	})
}
