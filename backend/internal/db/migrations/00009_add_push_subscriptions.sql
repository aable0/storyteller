-- Web Push (Phase 13). One row per browser that turned notifications on
-- ("this device", on the Settings page). A browser's subscription is an
-- endpoint URL at its push service (Google, Mozilla, Apple…) plus the
-- two keys the message is encrypted for.
--
--   - endpoint is unique: if another user logs in on the same browser
--     and turns notifications on, the row moves to them.
--   - locale is the app's language on that device ("en", "tr"), so the
--     service worker can word the notification in it. It's checked in
--     Go, not here, so adding a language needs no migration.
--   - A row is deleted when its user turns notifications off or logs
--     out there, or when the push service says the endpoint is gone.

-- +goose Up
CREATE TABLE push_subscriptions (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    endpoint   TEXT        NOT NULL UNIQUE,
    p256dh     TEXT        NOT NULL,
    auth       TEXT        NOT NULL,
    locale     TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX push_subscriptions_user_id_idx ON push_subscriptions (user_id);

-- +goose Down
DROP TABLE push_subscriptions;
