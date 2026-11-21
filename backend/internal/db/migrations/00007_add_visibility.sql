-- A story's visibility mode, chosen at creation and never changed:
--   'full':  every member sees the whole story at all times;
--   'blind': while the story is active, members (the host included) see
--            only the last blind_window written contributions. The
--            whole story shows once it's finished.
-- The filtering happens when a story is loaded (loadStory in
-- internal/db/stories.go), so hidden text never leaves the API.
--
-- Existing stories become 'full', which is how they've always worked.

-- +goose Up
ALTER TABLE stories
    ADD COLUMN visibility   TEXT NOT NULL DEFAULT 'full',
    ADD COLUMN blind_window INT,
    ADD CONSTRAINT stories_visibility_check CHECK (visibility IN ('full', 'blind')),
    -- IS NOT NULL is needed for the same reason as in
    -- stories_limit_chars_check: a CHECK whose result is NULL passes.
    ADD CONSTRAINT stories_blind_window_check CHECK (
        (visibility = 'blind' AND blind_window IS NOT NULL AND blind_window BETWEEN 1 AND 10)
        OR (visibility <> 'blind' AND blind_window IS NULL)
    );

-- +goose Down
ALTER TABLE stories
    DROP CONSTRAINT stories_blind_window_check,
    DROP CONSTRAINT stories_visibility_check,
    DROP COLUMN blind_window,
    DROP COLUMN visibility;
