ALTER TABLE instances
  ADD COLUMN IF NOT EXISTS ip_access_session_mode text NOT NULL DEFAULT 'inherit'
    CHECK (ip_access_session_mode IN ('inherit', 'open', 'blacklist', 'whitelist'));

CREATE TABLE IF NOT EXISTS instance_ip_access_entries (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  instance_id uuid NOT NULL REFERENCES instances(id) ON DELETE CASCADE,
  cidr text NOT NULL,
  note text NOT NULL DEFAULT '' CHECK (char_length(note) <= 128),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (instance_id, cidr)
);

CREATE INDEX IF NOT EXISTS instance_ip_access_entries_instance_idx ON instance_ip_access_entries (instance_id);

CREATE TABLE IF NOT EXISTS instance_ip_access_geo_entries (
  instance_id uuid NOT NULL REFERENCES instances(id) ON DELETE CASCADE,
  region_code text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (instance_id, region_code)
);