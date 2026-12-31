-- Fit 51200 global rule slots in valid TCP port range (14336..65535).
ALTER TABLE forward_rules DROP CONSTRAINT IF EXISTS forward_rules_node_port_check;
ALTER TABLE forward_rules
  ADD CONSTRAINT forward_rules_node_port_check
  CHECK (node_port BETWEEN 14336 AND 65535);