package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_01_01_000000_create_rbac_tables", Run: createRBACTables},
	{Name: "2026_01_01_000001_create_content_tables", Run: createContentTables},
	{Name: "2026_01_01_000002_create_settings_and_activity_tables", Run: createSettingsAndActivityTables},
}
