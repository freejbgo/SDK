CREATE TABLE node_groups (
  id uuid PRIMARY KEY,
  name text NOT NULL UNIQUE CHECK (char_length(name) BETWEEN 1 AND 64),
  shared boolean NOT NULL DEFAULT false
);

INSERT INTO node_groups (id, name, shared)
VALUES ('00000000-0000-4000-8000-000000000001', 'public', true);

ALTER TABLE access_nodes
  ADD COLUMN node_group_id uuid NOT NULL
  REFERENCES node_groups(id)
  DEFAULT '00000000-0000-4000-8000-000000000001';

ALTER TABLE access_nodes ALTER COLUMN node_group_id DROP DEFAULT;

ALTER TABLE instances
  ADD COLUMN node_group_id uuid REFERENCES node_groups(id);