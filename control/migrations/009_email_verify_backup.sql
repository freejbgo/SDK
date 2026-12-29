ALTER TABLE users
  ADD COLUMN email_verified boolean NOT NULL DEFAULT true;

ALTER TABLE system_settings
  ADD COLUMN backup_enabled boolean NOT NULL DEFAULT false,
  ADD COLUMN backup_directory text NOT NULL DEFAULT '',
  ADD COLUMN backup_time_local text NOT NULL DEFAULT '03:00',
  ADD COLUMN backup_retention_days int NOT NULL DEFAULT 7 CHECK (backup_retention_days >= 1 AND backup_retention_days <= 90),
  ADD COLUMN backup_last_success_at timestamptz;