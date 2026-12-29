ALTER TABLE users ADD COLUMN default_trial_days int CHECK (default_trial_days IS NULL OR default_trial_days > 0);
ALTER TABLE users ADD COLUMN default_device_limit int CHECK (default_device_limit IS NULL OR default_device_limit > 0);
ALTER TABLE users ADD COLUMN default_concurrency_limit int CHECK (default_concurrency_limit IS NULL OR default_concurrency_limit > 0);
ALTER TABLE users ADD COLUMN default_bandwidth_mbps int CHECK (default_bandwidth_mbps IS NULL OR default_bandwidth_mbps > 0);