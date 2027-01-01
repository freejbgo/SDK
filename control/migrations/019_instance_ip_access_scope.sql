ALTER TABLE instances
  ADD COLUMN IF NOT EXISTS ip_access_node_ingress_mode text NOT NULL DEFAULT 'inherit'
    CHECK (ip_access_node_ingress_mode IN ('inherit', 'open', 'blacklist', 'whitelist'));

ALTER TABLE instance_ip_access_entries
  ADD COLUMN IF NOT EXISTS scope text NOT NULL DEFAULT 'session'
    CHECK (scope IN ('session', 'node_ingress'));

ALTER TABLE instance_ip_access_entries
  DROP CONSTRAINT IF EXISTS instance_ip_access_entries_instance_id_cidr_key;

CREATE UNIQUE INDEX IF NOT EXISTS instance_ip_access_entries_inst_scope_cidr
  ON instance_ip_access_entries (instance_id, scope, cidr);

ALTER TABLE instance_ip_access_geo_entries
  ADD COLUMN IF NOT EXISTS scope text NOT NULL DEFAULT 'session'
    CHECK (scope IN ('session', 'node_ingress'));

ALTER TABLE instance_ip_access_geo_entries
  DROP CONSTRAINT IF EXISTS instance_ip_access_geo_entries_pkey;

ALTER TABLE instance_ip_access_geo_entries
  ADD PRIMARY KEY (instance_id, scope, region_code);