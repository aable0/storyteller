-- Usernames and emails are unique regardless of case ("Alice" and
-- "alice" are the same account), but usernames keep the case they were
-- typed with. The index names are matched in db.CreateUser to report
-- which field is taken, so don't rename them.

-- +goose Up
ALTER TABLE users DROP CONSTRAINT users_username_key;
ALTER TABLE users DROP CONSTRAINT users_email_key;
CREATE UNIQUE INDEX users_username_lower_key ON users (lower(username));
CREATE UNIQUE INDEX users_email_lower_key ON users (lower(email));

-- +goose Down
DROP INDEX users_email_lower_key;
DROP INDEX users_username_lower_key;
ALTER TABLE users ADD CONSTRAINT users_email_key UNIQUE (email);
ALTER TABLE users ADD CONSTRAINT users_username_key UNIQUE (username);
