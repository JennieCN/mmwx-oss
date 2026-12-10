-- MMWX-OSS Phase 3 C3: Backfill share_limits & share_package_assignments columns
-- Idempotent via internal/storage/migrate.go (tolerates duplicate column name).

ALTER TABLE share_limits ADD COLUMN user_ip_action TEXT NOT NULL DEFAULT '';
ALTER TABLE share_limits ADD COLUMN port_ranges TEXT NOT NULL DEFAULT '';
ALTER TABLE share_limits ADD COLUMN max_inbounds INTEGER NOT NULL DEFAULT 0;
ALTER TABLE share_limits ADD COLUMN allowed_protocols TEXT NOT NULL DEFAULT '[]';
ALTER TABLE share_limits ADD COLUMN deny_forward INTEGER NOT NULL DEFAULT 0;
ALTER TABLE share_limits ADD COLUMN deny_tunnel INTEGER NOT NULL DEFAULT 0;
ALTER TABLE share_limits ADD COLUMN blocked INTEGER NOT NULL DEFAULT 0;
ALTER TABLE share_limits ADD COLUMN blocked_at TIMESTAMP;
ALTER TABLE share_limits ADD COLUMN updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE share_package_assignments ADD COLUMN reset_offsets BIGINT NOT NULL DEFAULT 0;
ALTER TABLE share_package_assignments ADD COLUMN reset_offset BIGINT NOT NULL DEFAULT 0;
