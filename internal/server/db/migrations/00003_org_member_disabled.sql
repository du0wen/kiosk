-- +goose Up
ALTER TABLE org_members
    ADD COLUMN disabled_at timestamptz;

-- +goose Down
ALTER TABLE org_members
    DROP COLUMN IF EXISTS disabled_at;
