ALTER TABLE system_settings
  ADD COLUMN IF NOT EXISTS forward_rule_count int NOT NULL DEFAULT 0 CHECK (forward_rule_count >= 0);

UPDATE system_settings
SET forward_rule_count = (SELECT COUNT(*)::int FROM forward_rules)
WHERE id = 1;

CREATE OR REPLACE FUNCTION shield_forward_rules_count_maintain()
RETURNS TRIGGER AS $$
BEGIN
  IF TG_OP = 'INSERT' THEN
    UPDATE system_settings SET forward_rule_count = forward_rule_count + 1 WHERE id = 1;
  ELSIF TG_OP = 'DELETE' THEN
    UPDATE system_settings SET forward_rule_count = forward_rule_count - 1 WHERE id = 1;
  END IF;
  RETURN NULL;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS forward_rules_count_tr ON forward_rules;
CREATE TRIGGER forward_rules_count_tr
  AFTER INSERT OR DELETE ON forward_rules
  FOR EACH ROW EXECUTE FUNCTION shield_forward_rules_count_maintain();