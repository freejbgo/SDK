-- Greenfield schema step 2: dial/egress in child tables only.
-- Not an in-place upgrade from old deployments: use empty DB + recreate nodes via API.
-- (No copy from legacy dial_addr* columns.)

CREATE TABLE node_dial_addresses (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  node_id uuid NOT NULL REFERENCES access_nodes(id) ON DELETE CASCADE,
  addr inet NOT NULL UNIQUE,
  sort_order int NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX node_dial_addresses_node_idx ON node_dial_addresses (node_id, sort_order);

CREATE TABLE node_egress_addresses (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  node_id uuid NOT NULL REFERENCES access_nodes(id) ON DELETE CASCADE,
  addr inet NOT NULL,
  sort_order int NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX node_egress_addresses_node_idx ON node_egress_addresses (node_id, sort_order);

ALTER TABLE access_nodes
  DROP COLUMN IF EXISTS dial_addr,
  DROP COLUMN IF EXISTS egress_ip,
  DROP COLUMN IF EXISTS dial_addr6,
  DROP COLUMN IF EXISTS egress_ip6;