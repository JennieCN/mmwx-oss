-- MMWX-OSS Phase 0 Incremental Migration (0002_alter.sql)
--
-- Reconciliation against v0.6.3 56 ALTER TABLE statements:
--   All runtime ADD COLUMN alterations (users, packages, xray_servers, invite_codes,
--   user_email_traffic, etc.) and table-rebuild migrations (certificates, custom_rules,
--   subscribe_files, firewall_whitelist, node_traffic_snapshots) are ALREADY incorporated
--   into the post-migration table definitions in 0001_init.sql.
--
-- Therefore, on a fresh database initialized via 0001_init.sql, no additional
-- ALTER TABLE statements are required in 0002_alter.sql.
--
-- Note: The Go migrator (internal/storage/migrate.go) tracks applied migrations in
-- schema_migrations and also safely tolerates duplicate-column errors if an
-- ALTER TABLE ADD COLUMN statement is ever re-executed.

SELECT 1;
