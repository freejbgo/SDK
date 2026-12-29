-- Greenfield: dial/egress live in child tables only (no dual-write).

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

INSERT INTO node_dial_addresses (node_id, addr, sort_order)
SELECT id, dial_addr, 0 FROM access_nodes;

INSERT INTO node_dial_addresses (node_id, addr, sort_order)
SELECT id, dial_addr6, 1 FROM access_nodes WHERE dial_addr6 IS NOT NULL;

INSERT INTO node_egress_addresses (node_id, addr, sort_order)
SELECT id, egress_ip, 0 FROM access_nodes;

INSERT INTO node_egress_addresses (node_id, addr, sort_order)
SELECT id, egress_ip6, 1 FROM access_nodes WHERE egress_ip6 IS NOT NULL;

ALTER TABLE access_nodes
  DROP COLUMN dial_addr,
  DROP COLUMN egress_ip,
  DROP COLUMN dial_addr6,
  DROP COLUMN egress_ip6;