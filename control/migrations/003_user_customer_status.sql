ALTER TABLE users
  ADD COLUMN status text NOT NULL DEFAULT 'active'
  CHECK (status IN ('active', 'frozen'));

ALTER TABLE instances
  DROP CONSTRAINT instances_customer_id_fkey;

ALTER TABLE instances
  ADD CONSTRAINT instances_customer_id_fkey
  FOREIGN KEY (customer_id) REFERENCES users(id) ON DELETE CASCADE;