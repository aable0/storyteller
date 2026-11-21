-- A public read-only link for a finished story. It's a separate token
-- from invite_token on purpose: anyone holding a read link must never be
-- able to use it to join the story. NULL until a member creates the link
-- (POST /api/stories/:id/share); once set it never changes.

-- +goose Up
ALTER TABLE stories
    ADD COLUMN share_token TEXT,
    ADD CONSTRAINT stories_share_token_key UNIQUE (share_token),
    -- Only finished stories can be shared (README: "Public share links
    -- exist only for finished stories"). A finished story can't become
    -- active again, so this can't be broken later.
    ADD CONSTRAINT stories_share_token_check CHECK (share_token IS NULL OR status = 'finished');

-- +goose Down
ALTER TABLE stories DROP COLUMN share_token;
