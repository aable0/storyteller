-- A skipped turn (the host passed over whoever's turn it was) is stored
-- as a contribution row with skipped = true and no text. Keeping skips in
-- this table means turn numbers stay one sequence (1, 2, 3, ...), still
-- guarded by contributions_story_turn_key, and "the next turn" is still
-- MAX(turn_number) + 1. author_id on a skip row is the member whose turn
-- was skipped.
--
-- Anything that shows story text must leave skip rows out (NOT skipped).
-- Blind mode (Phase 6) counts only written turns, so it filters the same
-- way.

-- +goose Up
ALTER TABLE contributions
    ADD COLUMN skipped BOOLEAN NOT NULL DEFAULT false,
    ALTER COLUMN text DROP NOT NULL,
    ADD CONSTRAINT contributions_skipped_text_check CHECK (skipped = (text IS NULL));

-- +goose Down
DELETE FROM contributions WHERE skipped;
ALTER TABLE contributions
    DROP CONSTRAINT contributions_skipped_text_check,
    ALTER COLUMN text SET NOT NULL,
    DROP COLUMN skipped;
