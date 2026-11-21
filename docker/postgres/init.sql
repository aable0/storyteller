-- Runs once when the database volume is created.
-- A separate database for the Go tests, so they never touch development data.
CREATE DATABASE storyteller_test OWNER storyteller;
