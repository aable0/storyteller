-- Stories, their members (in turn order) and the contributions written
-- so far. The constraint names are matched in internal/db/stories.go to
-- tell which rule a write broke, so don't rename them.
--
-- References to users use the default ON DELETE behaviour (NO ACTION):
-- deleting a user who hosts, joined or wrote in a story fails, instead of
-- silently deleting story text. Deleting a story removes its members and
-- contributions with it (CASCADE).

-- +goose Up
CREATE TABLE stories (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    host_id       BIGINT      NOT NULL REFERENCES users (id),
    title         TEXT        NOT NULL,
    -- The contribution limit: one word, one sentence, or up to
    -- limit_chars characters. limit_chars is set only for 'chars'.
    limit_type    TEXT        NOT NULL,
    limit_chars   INT,
    status        TEXT        NOT NULL DEFAULT 'active',
    -- Whose turn it is, as a story_members.position. Stored rather than
    -- computed, so a member joining mid-round never takes a turn someone
    -- was already shown (see docs/decisions.md).
    turn_position INT         NOT NULL DEFAULT 1,
    invite_token  TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    finished_at   TIMESTAMPTZ,

    CONSTRAINT stories_invite_token_key UNIQUE (invite_token),
    CONSTRAINT stories_limit_type_check CHECK (limit_type IN ('word', 'sentence', 'chars')),
    -- IS NOT NULL is needed: NULL BETWEEN 10 AND 2000 is NULL, not
    -- false, and a CHECK whose result is NULL passes.
    CONSTRAINT stories_limit_chars_check CHECK (
        (limit_type = 'chars' AND limit_chars IS NOT NULL AND limit_chars BETWEEN 10 AND 2000)
        OR (limit_type <> 'chars' AND limit_chars IS NULL)
    ),
    CONSTRAINT stories_status_check CHECK (status IN ('active', 'finished')),
    CONSTRAINT stories_finished_at_check CHECK ((status = 'finished') = (finished_at IS NOT NULL)),
    CONSTRAINT stories_turn_position_check CHECK (turn_position >= 1)
);

CREATE TABLE story_members (
    story_id  BIGINT      NOT NULL REFERENCES stories (id) ON DELETE CASCADE,
    user_id   BIGINT      NOT NULL REFERENCES users (id),
    -- 1 for the host, then 2, 3, ... in the order people joined. Nobody
    -- can leave yet, so positions have no gaps.
    position  INT         NOT NULL,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    PRIMARY KEY (story_id, user_id),
    CONSTRAINT story_members_story_position_key UNIQUE (story_id, position),
    CONSTRAINT story_members_position_check CHECK (position >= 1)
);

-- "Which stories am I in?" looks members up by user.
CREATE INDEX story_members_user_id_idx ON story_members (user_id);

CREATE TABLE contributions (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    story_id    BIGINT      NOT NULL REFERENCES stories (id) ON DELETE CASCADE,
    author_id   BIGINT      NOT NULL REFERENCES users (id),
    text        TEXT        NOT NULL,
    -- 1, 2, 3, ... per story. The unique rule stops two submissions from
    -- ever taking the same turn.
    turn_number INT         NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT contributions_story_turn_key UNIQUE (story_id, turn_number),
    CONSTRAINT contributions_turn_number_check CHECK (turn_number >= 1)
);

-- +goose Down
DROP TABLE contributions;
DROP TABLE story_members;
DROP TABLE stories;
