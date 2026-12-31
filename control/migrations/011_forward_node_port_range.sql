-- Widen global forward listen ports to match MaxGlobalRules (51200 slots: 20000..71199).
ALTER TABLE forward_rules DROP CONSTRAINT IF EXISTS forward_rules_node_port_check;
ALTER TABLE forward_rules
  ADD CONSTRAINT forward_rules_node_port_check
  CHECK (node_port BETWEEN 20000 AND 71199);