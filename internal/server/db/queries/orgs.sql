-- name: CreateOrganization :one
INSERT INTO organizations (id, name, slug, logo_url)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetOrganizationByID :one
SELECT * FROM organizations WHERE id = $1;

-- name: UpdateOrganizationName :one
UPDATE organizations
SET name = $2, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteOrganization :exec
DELETE FROM organizations WHERE id = $1;

-- name: ListUserOrganizations :many
SELECT o.id, o.name, o.slug, o.logo_url, o.created_at, m.role
FROM organizations o
JOIN org_members m ON m.organization_id = o.id
WHERE m.user_id = $1 AND m.disabled_at IS NULL
ORDER BY o.created_at ASC;

-- name: CountUserOrganizations :one
SELECT count(*)::int FROM org_members WHERE user_id = $1 AND disabled_at IS NULL;

-- name: AddOrgMember :one
INSERT INTO org_members (id, organization_id, user_id, role)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetOrgMemberByUser :one
SELECT * FROM org_members WHERE organization_id = $1 AND user_id = $2 AND disabled_at IS NULL;

-- name: GetOrgMemberByID :one
SELECT * FROM org_members WHERE organization_id = $1 AND id = $2;

-- name: ListOrgMembers :many
SELECT m.id, m.organization_id, m.user_id, m.role, m.disabled_at, m.created_at, u.name, u.email
FROM org_members m
JOIN users u ON u.id = m.user_id
WHERE m.organization_id = $1
ORDER BY m.created_at ASC;

-- name: UpdateOrgMemberRole :one
UPDATE org_members
SET role = $3
WHERE organization_id = $1 AND id = $2
RETURNING *;

-- name: UpdateOrgMemberDisabled :one
UPDATE org_members
SET disabled_at = $3
WHERE organization_id = $1 AND id = $2
RETURNING *;

-- name: UpdateOrgMemberRoleByUser :exec
UPDATE org_members
SET role = $3
WHERE organization_id = $1 AND user_id = $2;

-- name: DeleteOrgMember :execrows
DELETE FROM org_members WHERE organization_id = $1 AND id = $2;

-- name: CreateOrgInvitation :one
INSERT INTO org_invitations (id, organization_id, email, role, status, inviter_id, expires_at)
VALUES ($1, $2, $3, $4, 'pending', $5, $6)
RETURNING *;

-- name: ListPendingOrgInvitations :many
SELECT * FROM org_invitations
WHERE organization_id = $1 AND status = 'pending'
ORDER BY created_at DESC;

-- name: GetOrgInvitationDetail :one
SELECT i.*, o.name AS organization_name, u.email AS inviter_email
FROM org_invitations i
JOIN organizations o ON o.id = i.organization_id
LEFT JOIN users u ON u.id = i.inviter_id
WHERE i.id = $1;

-- name: UpdateOrgInvitationStatus :one
UPDATE org_invitations
SET status = $2, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: CancelOrgInvitation :execrows
UPDATE org_invitations
SET status = 'canceled', updated_at = now()
WHERE organization_id = $1 AND id = $2 AND status = 'pending';

-- name: CreateAPIToken :one
INSERT INTO api_tokens (id, organization_id, created_by, name, token_hash, token_fingerprint, scopes, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetValidAPITokenByHash :one
SELECT * FROM api_tokens
WHERE token_hash = $1
  AND revoked_at IS NULL
  AND (expires_at IS NULL OR expires_at > now());

-- name: TouchAPIToken :exec
UPDATE api_tokens SET last_used_at = now() WHERE id = $1;

-- name: ListOrgAPITokens :many
SELECT t.*, u.name AS creator_name, u.email AS creator_email
FROM api_tokens t
LEFT JOIN users u ON u.id = t.created_by
WHERE t.organization_id = $1
ORDER BY t.created_at DESC;

-- name: RevokeAPIToken :execrows
UPDATE api_tokens
SET revoked_at = now()
WHERE id = $1 AND organization_id = $2 AND revoked_at IS NULL;

-- name: GetOrgSettings :one
SELECT * FROM org_settings WHERE organization_id = $1;

-- name: UpsertOrgSettings :one
INSERT INTO org_settings (
    organization_id, theme_color, export_watermark, watermark_mode,
    watermark_scope, watermark_include_viewer, watermark_opacity,
    allow_public_pages, allow_member_export, updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, now())
ON CONFLICT (organization_id) DO UPDATE SET
    theme_color = EXCLUDED.theme_color,
    export_watermark = EXCLUDED.export_watermark,
    watermark_mode = EXCLUDED.watermark_mode,
    watermark_scope = EXCLUDED.watermark_scope,
    watermark_include_viewer = EXCLUDED.watermark_include_viewer,
    watermark_opacity = EXCLUDED.watermark_opacity,
    allow_public_pages = EXCLUDED.allow_public_pages,
    allow_member_export = EXCLUDED.allow_member_export,
    updated_at = now()
RETURNING *;

-- name: GetOrgUsageSummary :one
SELECT
    (SELECT count(*)::int FROM pages p WHERE p.organization_id = $1 AND p.deleted_at IS NULL) AS page_count,
    (SELECT coalesce(sum(p.size_bytes), 0)::bigint FROM pages p WHERE p.organization_id = $1 AND p.deleted_at IS NULL) AS storage_bytes,
    (SELECT count(*)::int FROM org_members m WHERE m.organization_id = $1) AS member_count,
    (SELECT count(*)::int FROM api_tokens t WHERE t.organization_id = $1 AND t.revoked_at IS NULL) AS active_token_count;
