ALTER TABLE system_settings
  ADD COLUMN smtp_host text NOT NULL DEFAULT '',
  ADD COLUMN smtp_port int NOT NULL DEFAULT 587 CHECK (smtp_port BETWEEN 1 AND 65535),
  ADD COLUMN smtp_user text NOT NULL DEFAULT '',
  ADD COLUMN smtp_password text NOT NULL DEFAULT '';