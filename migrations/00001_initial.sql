-- +goose Up
CREATE TABLE polls (
    id text PRIMARY KEY,
    question text NOT NULL CHECK (length(btrim(question)) BETWEEN 1 AND 500),
    type text NOT NULL CHECK (type IN ('text', 'schedule')),
    anonymous boolean NOT NULL DEFAULT true,
    allow_multiple boolean NOT NULL DEFAULT false,
    admin_hash bytea NOT NULL CHECK (octet_length(admin_hash) = 32),
    expires_at timestamptz,
    closed_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    UNIQUE (id, type),
    UNIQUE (id, allow_multiple, anonymous)
);

CREATE TABLE poll_options (
    id text PRIMARY KEY,
    poll_id text NOT NULL,
    type text NOT NULL,
    position smallint NOT NULL CHECK (position BETWEEN 0 AND 9),
    text text,
    starts_at timestamptz,
    ends_at timestamptz,
    FOREIGN KEY (poll_id, type) REFERENCES polls (id, type) ON DELETE CASCADE,
    UNIQUE (poll_id, id),
    UNIQUE (poll_id, position),
    CHECK ((type = 'text' AND text IS NOT NULL AND length(btrim(text)) BETWEEN 1 AND 300 AND starts_at IS NULL AND ends_at IS NULL)
        OR (type = 'schedule' AND text IS NULL AND starts_at IS NOT NULL AND (ends_at IS NULL OR ends_at > starts_at)))
);

CREATE TABLE votes (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    poll_id text NOT NULL,
    option_id text NOT NULL,
    browser_id text NOT NULL CHECK (length(browser_id) = 43),
    allow_multiple boolean NOT NULL,
    anonymous boolean NOT NULL,
    name text,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    FOREIGN KEY (poll_id, option_id) REFERENCES poll_options (poll_id, id) ON DELETE CASCADE,
    FOREIGN KEY (poll_id, allow_multiple, anonymous) REFERENCES polls (id, allow_multiple, anonymous) ON DELETE CASCADE,
    CHECK ((anonymous AND name IS NULL) OR (NOT anonymous AND name IS NOT NULL AND length(btrim(name)) BETWEEN 1 AND 100))
);

CREATE UNIQUE INDEX votes_single_browser ON votes (poll_id, browser_id) WHERE NOT allow_multiple;
CREATE INDEX votes_browser ON votes (poll_id, browser_id, id DESC);
CREATE INDEX votes_option ON votes (poll_id, option_id);

-- +goose Down
DROP TABLE votes;
DROP TABLE poll_options;
DROP TABLE polls;
