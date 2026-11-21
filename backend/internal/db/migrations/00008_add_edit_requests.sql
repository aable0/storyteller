-- Contribution edits (Phase 7). Nothing is ever deleted from a story:
-- an edit replaces a contribution's text in place.
--
--   - The host's edits to their own contributions apply at once.
--   - Other members send an edit request with the proposed text, and the
--     host approves (the text is copied into the contribution) or
--     rejects it.
--
-- edited_at marks a contribution whose text was changed, for the
-- "edited" note on the story page.
--
-- A request's status:
--   'pending':  waiting for the host;
--   'approved', 'rejected': the host decided;
--   'dropped':  the story ended first, or (blind mode) its contribution
--               dropped out of view before the host answered.
-- Sending a new request for a contribution that already has a pending
-- one deletes the old row and inserts a new one, so the new text gets a
-- new ID (a host answering from a stale page can't approve text they
-- never saw). Removing a member deletes their pending requests too.

-- +goose Up
ALTER TABLE contributions ADD COLUMN edited_at TIMESTAMPTZ;

CREATE TABLE edit_requests (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    contribution_id BIGINT      NOT NULL REFERENCES contributions (id) ON DELETE CASCADE,
    requester_id    BIGINT      NOT NULL REFERENCES users (id),
    proposed_text   TEXT        NOT NULL,
    status          TEXT        NOT NULL DEFAULT 'pending',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    decided_at      TIMESTAMPTZ,

    CONSTRAINT edit_requests_status_check CHECK (status IN ('pending', 'approved', 'rejected', 'dropped')),
    CONSTRAINT edit_requests_decided_at_check CHECK ((status = 'pending') = (decided_at IS NULL))
);

-- At most one pending request per contribution.
CREATE UNIQUE INDEX edit_requests_one_pending_key ON edit_requests (contribution_id) WHERE status = 'pending';

-- +goose Down
DROP TABLE edit_requests;
ALTER TABLE contributions DROP COLUMN edited_at;
