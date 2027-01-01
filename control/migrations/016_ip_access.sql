ALTER TABLE system_settings
  ADD COLUMN IF NOT EXISTS ip_access_control_mode text NOT NULL DEFAULT 'open'
    CHECK (ip_access_control_mode IN ('open', 'blacklist', 'whitelist')),
  ADD COLUMN IF NOT EXISTS ip_access_session_mode text NOT NULL DEFAULT 'open'
    CHECK (ip_access_session_mode IN ('open', 'blacklist', 'whitelist')),
  ADD COLUMN IF NOT EXISTS ip_access_node_ingress_mode text NOT NULL DEFAULT 'open'
    CHECK (ip_access_node_ingress_mode IN ('open', 'blacklist', 'whitelist'));

CREATE TABLE IF NOT EXISTS ip_access_entries (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  scope text NOT NULL CHECK (scope IN ('control', 'session', 'node_ingress')),
  cidr text NOT NULL,
  note text NOT NULL DEFAULT '' CHECK (char_length(note) <= 128),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (scope, cidr)
);

CREATE INDEX IF NOT EXISTS ip_access_entries_scope_idx ON ip_access_entries (scope);