-- +goose Up
ALTER TABLE polls ADD COLUMN timezone text NOT NULL DEFAULT 'America/Sao_Paulo';

-- +goose Down
ALTER TABLE polls DROP COLUMN timezone;
