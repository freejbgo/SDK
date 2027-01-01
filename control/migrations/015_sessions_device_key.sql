ALTER TABLE sessions
  ADD COLUMN IF NOT EXISTS platform text NOT NULL DEFAULT 'windows',
  ADD COLUMN IF NOT EXISTS device_key char(64) NOT NULL DEFAULT '';

UPDATE sessions
SET device_key = cert_serial
WHERE device_key = '';

ALTER TABLE sessions
  ALTER COLUMN device_key DROP DEFAULT;

CREATE INDEX IF NOT EXISTS sessions_instance_device_key_idx ON sessions (instance_id, device_key);