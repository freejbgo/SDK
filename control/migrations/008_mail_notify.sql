ALTER TABLE system_settings
  ADD COLUMN mail_enabled boolean NOT NULL DEFAULT false,
  ADD COLUMN smtp_from text NOT NULL DEFAULT '',
  ADD COLUMN console_public_url text NOT NULL DEFAULT '',
  ADD COLUMN operator_notify_email text NOT NULL DEFAULT '';