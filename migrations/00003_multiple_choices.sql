-- +goose Up
ALTER TABLE polls ADD COLUMN allow_multiple_choices boolean NOT NULL DEFAULT false;
ALTER TABLE votes ADD CONSTRAINT votes_poll_id_id_key UNIQUE (poll_id, id);
CREATE TABLE vote_options (
    vote_id bigint NOT NULL,
    poll_id text NOT NULL,
    option_id text NOT NULL,
    PRIMARY KEY (vote_id, option_id),
    FOREIGN KEY (poll_id, vote_id) REFERENCES votes (poll_id, id) ON DELETE CASCADE,
    FOREIGN KEY (poll_id, option_id) REFERENCES poll_options (poll_id, id) ON DELETE CASCADE
);
CREATE INDEX vote_options_poll_option ON vote_options (poll_id, option_id);
INSERT INTO vote_options (vote_id, poll_id, option_id) SELECT id, poll_id, option_id FROM votes;
ALTER TABLE votes DROP COLUMN option_id;

-- +goose Down
-- Do not silently discard selections on downgrade.
-- +goose StatementBegin
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM vote_options GROUP BY vote_id HAVING count(*) > 1) THEN
        RAISE EXCEPTION 'Cannot downgrade while votes contain multiple choices';
    END IF;
END $$;
-- +goose StatementEnd
ALTER TABLE votes ADD COLUMN option_id text;
UPDATE votes v SET option_id=vo.option_id FROM vote_options vo WHERE vo.vote_id=v.id;
ALTER TABLE votes ALTER COLUMN option_id SET NOT NULL;
ALTER TABLE votes ADD FOREIGN KEY (poll_id, option_id) REFERENCES poll_options (poll_id, id) ON DELETE CASCADE;
CREATE INDEX votes_option ON votes (poll_id, option_id);
DROP TABLE vote_options;
ALTER TABLE votes DROP CONSTRAINT votes_poll_id_id_key;
ALTER TABLE polls DROP COLUMN allow_multiple_choices;
