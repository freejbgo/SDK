-- Per-customer cap on how many instances they may create (NULL = use system default).
ALTER TABLE users
  ADD COLUMN IF NOT EXISTS max_instances int CHECK (max_instances IS NULL OR max_instances > 0);

ALTER TABLE system_settings
  ADD COLUMN IF NOT EXISTS trial_max_instances int NOT NULL DEFAULT 10
    CHECK (trial_max_instances > 0);

-- Product cap is device_limit; concurrency_limit stays equal in DB for API compatibility.
UPDATE instances SET concurrency_limit = device_limit WHERE concurrency_limit IS DISTINCT FROM device_limit;

UPDATE users
SET default_concurrency_limit = default_device_limit
WHERE default_device_limit IS NOT NULL
  AND default_concurrency_limit IS DISTINCT FROM default_device_limit;

UPDATE system_settings
SET trial_concurrency = trial_device_limit
WHERE trial_concurrency IS DISTINCT FROM trial_device_limit;