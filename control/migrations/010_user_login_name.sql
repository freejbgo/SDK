ALTER TABLE users ADD COLUMN login_name text;

UPDATE users
SET login_name = trim(
  both '_' from lower(regexp_replace(email, '[^a-zA-Z0-9]+', '_', 'g'))
);

UPDATE users
SET login_name = left(login_name, 24) || '_' || left(replace(id::text, '-', ''), 7)
WHERE length(login_name) < 3 OR length(login_name) > 32;

ALTER TABLE users ALTER COLUMN login_name SET NOT NULL;
ALTER TABLE users ADD CONSTRAINT users_login_name_key UNIQUE (login_name);