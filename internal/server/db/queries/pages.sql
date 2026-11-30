-- name: CreateStorageProfile :one
INSERT INTO storage_profiles (
    id, name, provider, config, credentials_ciphertext, credentials_iv, credentials_tag,
    credential_key_version, enabled, is_default, status, created_by, updated_by
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $12)
RETURNING *;

-- name: GetStorageProfileByID :one
SELECT * FROM storage_profiles WHERE id = $1;

-- name: GetDefaultStorageProfile :one
SELECT * FROM storage_profiles WHERE is_default = true LIMIT 1;

-- name: ListStorageProfiles :many
SELECT * FROM storage_profiles ORDER BY created_at ASC;

-- name: UpdateStorageProfile :one
UPDATE storage_profiles
SET name = $2,
    config = $3,
    credentials_ciphertext = $4,
    credentials_iv = $5,
    credentials_tag = $6,
    updated_by = $7,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: RecordStorageProfileHealth :one
UPDATE storage_profiles
SET status = $2,
    last_checked_at = now(),
    last_error_code = $3,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: SetStorageProfileEnabled :one
UPDATE storage_profiles
SET enabled = $2, updated_by = $3, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ClearDefaultStorageProfiles :exec
UPDATE storage_profiles SET is_default = false, updated_at = now() WHERE is_default = true;

-- name: PromoteDefaultStorageProfile :one
UPDATE storage_profiles
SET is_default = true, enabled = true, updated_by = $2, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: CountStorageProfileReferences :one
SELECT count(*)::int FROM page_content WHERE storage_profile_id = $1;

-- name: GetStorageProfileUsage :one
SELECT count(*)::int AS object_count, coalesce(sum(size_bytes), 0)::bigint AS stored_bytes
FROM page_content
WHERE storage_profile_id = $1;

-- name: ListPageContentByProfile :many
SELECT * FROM page_content WHERE storage_profile_id = $1 ORDER BY created_at ASC;

-- name: GetPageContentByOrgProfileHash :one
SELECT * FROM page_content
WHERE organization_id = $1 AND storage_profile_id = $2 AND content_hash = $3 AND status = 'ready';

-- name: ListEnabledPageContentReplicas :many
SELECT pc.*
FROM page_content pc
JOIN storage_profiles sp ON sp.id = pc.storage_profile_id
WHERE pc.organization_id = $1
  AND pc.content_hash = $2
  AND pc.status = 'ready'
  AND sp.enabled = true
ORDER BY sp.is_default DESC, pc.created_at DESC;

-- name: RepointPagesCurrentContent :exec
UPDATE pages SET current_content_id = $2 WHERE current_content_id = $1;

-- name: RepointPageVersionsContent :exec
UPDATE page_versions SET content_id = $2 WHERE content_id = $1;

-- name: RepointTemplatesCurrentContent :exec
UPDATE org_templates SET current_content_id = $2 WHERE current_content_id = $1;

-- name: RepointTemplateVersionsContent :exec
UPDATE org_template_versions SET content_id = $2 WHERE content_id = $1;

-- name: CountPageContentActiveReferences :one
SELECT (
    (SELECT count(*) FROM pages WHERE current_content_id = sqlc.arg('content_id')::uuid) +
    (SELECT count(*) FROM page_versions WHERE content_id = sqlc.arg('content_id')::uuid) +
    (SELECT count(*) FROM org_templates WHERE current_content_id = sqlc.arg('content_id')::uuid) +
    (SELECT count(*) FROM org_template_versions WHERE content_id = sqlc.arg('content_id')::uuid)
)::int AS ref_count;

-- name: DeletePageContentByID :exec
DELETE FROM page_content WHERE id = $1;

-- name: DeleteStorageProfile :execrows
DELETE FROM storage_profiles WHERE id = $1 AND is_default = false;

-- name: UpsertPageContent :one
INSERT INTO page_content (id, organization_id, storage_profile_id, object_key, content_hash, size_bytes, status)
VALUES ($1, $2, $3, $4, $5, $6, 'ready')
ON CONFLICT (organization_id, storage_profile_id, content_hash)
DO UPDATE SET status = 'ready'
RETURNING *;

-- name: GetPageContentByID :one
SELECT * FROM page_content WHERE id = $1;

-- name: CreatePage :one
INSERT INTO pages (
    id, public_id, organization_id, created_by, title, current_content_id,
    size_bytes, content_hash, visibility, updated_by
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $4)
RETURNING *;

-- name: GetPageByPublicIDAndOrg :one
SELECT * FROM pages
WHERE public_id = $1 AND organization_id = $2 AND deleted_at IS NULL;

-- name: GetPublicServingPage :one
SELECT * FROM pages
WHERE public_id = $1 AND deleted_at IS NULL AND blocked_at IS NULL;

-- name: UpdatePageContent :one
UPDATE pages
SET current_content_id = $3,
    size_bytes = $4,
    content_hash = $5,
    title = coalesce(sqlc.narg('title')::text, title),
    visibility = coalesce(sqlc.narg('visibility')::text, visibility),
    updated_by = $6,
    updated_at = now()
WHERE public_id = $1 AND organization_id = $2 AND deleted_at IS NULL
RETURNING *;

-- name: PatchPageMetadata :one
UPDATE pages
SET visibility = coalesce(sqlc.narg('visibility')::text, visibility),
    title = coalesce(sqlc.narg('title')::text, title),
    updated_by = $3,
    updated_at = now()
WHERE public_id = $1 AND organization_id = $2 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeletePage :execrows
UPDATE pages
SET deleted_at = now(), deleted_by = $3, updated_at = now()
WHERE public_id = $1 AND organization_id = $2 AND deleted_at IS NULL;

-- name: AdminBlockPage :execrows
UPDATE pages
SET blocked_at = now(), blocked_reason = $2, updated_at = now()
WHERE public_id = $1 AND deleted_at IS NULL;

-- name: AdminListInactivePages :many
SELECT
    p.public_id,
    p.title,
    p.organization_id,
    o.name AS organization_name,
    p.visibility,
    p.size_bytes,
    p.deleted_at,
    du.email AS deleted_by_email,
    p.blocked_at,
    p.blocked_reason,
    p.updated_at
FROM pages p
JOIN organizations o ON o.id = p.organization_id
LEFT JOIN users du ON du.id = p.deleted_by
WHERE (p.deleted_at IS NOT NULL OR p.blocked_at IS NOT NULL)
  AND (
      sqlc.narg('query')::text IS NULL
      OR p.public_id ILIKE '%' || sqlc.narg('query')::text || '%'
      OR coalesce(p.title, '') ILIKE '%' || sqlc.narg('query')::text || '%'
      OR o.name ILIKE '%' || sqlc.narg('query')::text || '%'
  )
ORDER BY coalesce(p.deleted_at, p.blocked_at, p.updated_at) DESC
LIMIT $1;

-- name: AdminRestorePage :one
UPDATE pages
SET deleted_at = NULL,
    deleted_by = NULL,
    blocked_at = NULL,
    blocked_reason = NULL,
    updated_by = $2,
    updated_at = now()
WHERE public_id = $1 AND (deleted_at IS NOT NULL OR blocked_at IS NOT NULL)
RETURNING *;

-- name: IncrementPageViewCount :exec
UPDATE pages SET view_count = view_count + 1 WHERE id = $1;

-- name: GetPagesWorkspaceSummary :one
SELECT
    count(*)::int AS total,
    count(*) FILTER (WHERE visibility = 'public')::int AS public_count,
    count(*) FILTER (WHERE visibility = 'org')::int AS org_count,
    coalesce(sum(view_count), 0)::int AS total_views
FROM pages
WHERE organization_id = $1 AND deleted_at IS NULL;

-- name: CreatePageVersion :one
INSERT INTO page_versions (id, page_id, content_id, title, edited_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListPageVersions :many
SELECT pv.id, pv.page_id, pv.content_id, pv.title, pv.created_at, u.email AS editor_email, u.name AS editor_name
FROM page_versions pv
LEFT JOIN users u ON u.id = pv.edited_by
WHERE pv.page_id = $1
ORDER BY pv.created_at DESC;

-- name: GetPageVersionByID :one
SELECT * FROM page_versions WHERE id = $1 AND page_id = $2;

-- name: CreateStorageMigration :one
INSERT INTO storage_migrations (id, kind, status, source_profile_id, target_profile_id, options, created_by)
VALUES ($1, $2, 'pending', $3, $4, $5, $6)
RETURNING *;

-- name: ListStorageMigrations :many
SELECT * FROM storage_migrations ORDER BY created_at DESC LIMIT 100;

-- name: GetStorageMigrationByID :one
SELECT * FROM storage_migrations WHERE id = $1;

-- name: UpdateStorageMigrationProgress :one
UPDATE storage_migrations
SET status = $2,
    processed_count = $3,
    migrated_count = $4,
    failed_count = $5,
    total_bytes = $6,
    last_error_code = $7,
    started_at = coalesce(started_at, now()),
    completed_at = $8,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ListStorageMigrationFailures :many
SELECT * FROM storage_migration_failures WHERE migration_id = $1 ORDER BY last_attempt_at DESC;
