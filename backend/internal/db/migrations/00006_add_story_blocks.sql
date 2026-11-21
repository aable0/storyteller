-- Removing a member deletes their story_members row, so every
-- membership check already treats them as a stranger, and their
-- contributions keep their name (contributions.author_id references
-- users, not story_members).
--
-- When the host removes someone with "block", a row here makes the
-- invite link refuse them. Removing with "allow rejoining" leaves no
-- trace: they can join again like anyone else, at the end of the order.

-- +goose Up
CREATE TABLE story_blocks (
    story_id   BIGINT      NOT NULL REFERENCES stories (id) ON DELETE CASCADE,
    user_id    BIGINT      NOT NULL REFERENCES users (id),
    blocked_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    PRIMARY KEY (story_id, user_id)
);

-- +goose Down
DROP TABLE story_blocks;
