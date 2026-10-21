CREATE TABLE users (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email text NOT NULL UNIQUE,
  password_hash text NOT NULL,
  role text NOT NULL CHECK (role IN ('customer', 'operator')),
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE system_settings (
  id int PRIMARY KEY CHECK (id = 1),
  product_name text NOT NULL,
  browser_title text NOT NULL,
  customer_console_title text NOT NULL,
  operator_console_title text NOT NULL,
  logo_png bytea,
  favicon bytea,
  favicon_content_type text,
  footer text NOT NULL DEFAULT '',
  show_version boolean NOT NULL DEFAULT true,
  timezone text NOT NULL DEFAULT 'Asia/Shanghai',
  page_size int NOT NULL DEFAULT 20 CHECK (page_size BETWEEN 10 AND 100),
  registration_enabled boolean NOT NULL DEFAULT false,
  email_verification_required boolean NOT NULL DEFAULT false,
  trial_days int NOT NULL DEFAULT 7 CHECK (trial_days > 0),
  trial_device_limit int NOT NULL DEFAULT 10 CHECK (trial_device_limit > 0),
  trial_concurrency int NOT NULL DEFAULT 100 CHECK (trial_concurrency > 0),
  trial_bandwidth_mbps int NOT NULL DEFAULT 10 CHECK (trial_bandwidth_mbps > 0),
  config_epoch bigint NOT NULL DEFAULT 1
);

INSERT INTO system_settings (
  id, product_name, browser_title, customer_console_title, operator_console_title
) VALUES (1, 'SDK', 'SDK', '客户后台', '运营后台');

CREATE TABLE instances (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  customer_id uuid NOT NULL REFERENCES users(id),
  name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 64),
  status text NOT NULL CHECK (status IN ('active', 'expired', 'disabled')),
  expire_at timestamptz NOT NULL,
  device_limit int NOT NULL CHECK (device_limit > 0),
  concurrency_limit int NOT NULL CHECK (concurrency_limit > 0),
  bandwidth_mbps int NOT NULL CHECK (bandwidth_mbps > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (customer_id, name)
);

CREATE TABLE instance_keys (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  instance_id uuid NOT NULL REFERENCES instances(id) ON DELETE CASCADE,
  key_hash text NOT NULL UNIQUE,
  prefix text NOT NULL,
  revoked_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE forward_rules (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  instance_id uuid NOT NULL REFERENCES instances(id) ON DELETE CASCADE,
  name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 64),
  local_port int NOT NULL CHECK (local_port BETWEEN 1024 AND 65535),
  node_port int NOT NULL UNIQUE CHECK (node_port BETWEEN 20000 AND 20999),
  origin_host text NOT NULL CHECK (char_length(origin_host) BETWEEN 1 AND 253),
  origin_port int NOT NULL CHECK (origin_port BETWEEN 1024 AND 65535),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (instance_id, local_port)
);

CREATE TABLE access_nodes (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name text NOT NULL UNIQUE,
  host text NOT NULL UNIQUE,
  dial_addr inet NOT NULL UNIQUE,
  egress_ip inet NOT NULL,
  dial_addr6 inet UNIQUE,
  egress_ip6 inet,
  region text NOT NULL,
  isp text NOT NULL DEFAULT '',
  spki_sha256 text,
  trusted boolean NOT NULL DEFAULT false,
  secret_hash text NOT NULL UNIQUE,
  last_heartbeat_at timestamptz,
  gost_ok boolean NOT NULL DEFAULT false,
  listen_ports integer[] NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  instance_id uuid NOT NULL REFERENCES instances(id) ON DELETE CASCADE,
  cert_serial text NOT NULL UNIQUE,
  expire_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX instances_customer_idx ON instances (customer_id);
CREATE INDEX forward_rules_instance_idx ON forward_rules (instance_id, created_at, id);
CREATE INDEX sessions_instance_idx ON sessions (instance_id);

CREATE TABLE schema_migrations (
  version int PRIMARY KEY
);
