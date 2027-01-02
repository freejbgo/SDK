-- Per-customer cap on how many instances they may create (NULL = use system default).
ALTER TABLE users
  ADD COLUMN IF NOT EXISTS max_instances int CHECK (max_instances IS NULL OR max_instances > 0);

ALTER TABLE system_settings
  ADD COLUMN IF NOT EXISTS trial_max_instances int NOT NULL DEFAULT 10
    CHECK (trial_max_instances > 0);

-- Single visible quota per instance: device slots; keep concurrency in sync for legacy checks.
UPDATE instances SET concurrency_limit = device_limit WHERE concurrency_limit <> device_limit;