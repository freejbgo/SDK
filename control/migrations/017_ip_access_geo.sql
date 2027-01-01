CREATE TABLE IF NOT EXISTS ip_access_geo_entries (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  scope text NOT NULL CHECK (scope IN ('control', 'session', 'node_ingress')),
  region_code text NOT NULL CHECK (region_code ~ '^(cont|ct):[A-Z]{2}$'),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (scope, region_code)
);

CREATE INDEX IF NOT EXISTS ip_access_geo_entries_scope_idx ON ip_access_geo_entries (scope);