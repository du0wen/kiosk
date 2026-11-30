-- name: CreateUser :one
INSERT INTO users (id, name, email, email_verified, password_hash, avatar_url)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE lower(email) = lower($1);

-- name: UpsertUserIdentity :one
INSERT INTO user_identities (id, user_id, provider, provider_subject, email)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (provider, provider_subject)
DO UPDATE SET email = EXCLUDED.email, updated_at = now()
RETURNING *;

-- name: GetUserByIdentity :one
SELECT u.*
FROM users u
JOIN user_identities ui ON ui.user_id = u.id
WHERE ui.provider = $1 AND ui.provider_subject = $2;

-- name: CreateSession :one
INSERT INTO sessions (id, user_id, token_hash, active_organization_id, ip_address, user_agent, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetValidSessionByHash :one
SELECT s.*, u.name AS user_name, u.email AS user_email, u.avatar_url AS user_avatar_url
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now();

-- name: SetSessionActiveOrg :exec
UPDATE sessions
SET active_organization_id = $2, updated_at = now()
WHERE id = $1;

-- name: DeleteSessionByHash :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: CreateOIDCAuthCode :one
INSERT INTO oidc_auth_codes (id, code_hash, client_id, user_id, organization_id, redirect_uri, code_challenge, code_challenge_method, scopes, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: ConsumeOIDCAuthCode :one
UPDATE oidc_auth_codes
SET used_at = now()
WHERE code_hash = $1 AND used_at IS NULL AND expires_at > now()
RETURNING *;

-- name: CreateOIDCAccessToken :one
INSERT INTO oidc_access_tokens (id, token_hash, client_id, user_id, organization_id, scopes, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: ConsumeOIDCAccessToken :one
UPDATE oidc_access_tokens
SET used_at = now()
WHERE token_hash = $1 AND used_at IS NULL AND expires_at > now()
RETURNING *;
