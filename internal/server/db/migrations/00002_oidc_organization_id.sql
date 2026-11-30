-- +goose Up
ALTER TABLE oidc_auth_codes
    ADD COLUMN organization_id uuid REFERENCES organizations(id) ON DELETE CASCADE;

ALTER TABLE oidc_access_tokens
    ADD COLUMN organization_id uuid REFERENCES organizations(id) ON DELETE CASCADE;

-- +goose Down
ALTER TABLE oidc_access_tokens
    DROP COLUMN IF EXISTS organization_id;

ALTER TABLE oidc_auth_codes
    DROP COLUMN IF EXISTS organization_id;
