-- Product cap is device_limit; keep concurrency_limit aligned for legacy rows and defaults.
UPDATE instances
SET concurrency_limit = device_limit
WHERE concurrency_limit IS DISTINCT FROM device_limit;

UPDATE users
SET default_concurrency_limit = default_device_limit
WHERE default_device_limit IS NOT NULL
  AND default_concurrency_limit IS DISTINCT FROM default_device_limit;