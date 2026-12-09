package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_08_204022_create_bookmarks_table", Run: createBookmarksTable},
	{Name: "2026_12_08_204026_create_reader_articles_table", Run: createReaderArticlesTable},
	{Name: "2026_12_08_210049_create_narrations_table", Run: createNarrationsTable},
	{Name: "2026_12_08_222153_create_reading_progress_table", Run: createReadingProgressTable},
	{Name: "2026_12_09_103600_add_developer_to_users_table", Run: addDeveloperToUsersTable},
}
