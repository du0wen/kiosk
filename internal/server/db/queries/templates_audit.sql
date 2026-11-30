-- name: CreateOrgTemplate :one
INSERT INTO org_templates (
    id, organization_id, slug, name, category, description,
    prompt_guidelines, current_content_id, current_version, is_default, created_by, updated_by
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 1, $9, $10, $10)
RETURNING *;

-- name: GetOrgTemplateBySlug :one
SELECT * FROM org_templates
WHERE organization_id = $1 AND slug = $2 AND deleted_at IS NULL;

-- name: ListOrgTemplates :many
SELECT * FROM org_templates
WHERE organization_id = $1
  AND deleted_at IS NULL
  AND (sqlc.narg('category')::text IS NULL OR category = sqlc.narg('category')::text)
ORDER BY is_default DESC, name ASC;

-- name: UpdateOrgTemplate :one
UPDATE org_templates
SET name = $3,
    category = $4,
    description = $5,
    prompt_guidelines = $6,
    current_content_id = $7,
    current_version = current_version + 1,
    is_default = coalesce($8, is_default),
    updated_by = $9,
    updated_at = now()
WHERE organization_id = $1 AND slug = $2 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteOrgTemplate :execrows
UPDATE org_templates
SET deleted_at = now(), updated_at = now()
WHERE organization_id = $1 AND slug = $2 AND deleted_at IS NULL;

-- name: CreateOrgTemplateVersion :one
INSERT INTO org_template_versions (id, template_id, version_number, content_id, prompt_guidelines, change_note, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetOrgTemplateVersion :one
SELECT * FROM org_template_versions
WHERE template_id = $1 AND version_number = $2;

-- name: ListOrgTemplateVersions :many
SELECT * FROM org_template_versions
WHERE template_id = $1
ORDER BY version_number DESC;

-- name: InsertOrgAuditLog :exec
INSERT INTO org_audit_logs (id, organization_id, actor_user_id, actor_email, action, target_type, target_id, summary)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: ListOrgAuditLogs :many
SELECT * FROM org_audit_logs
WHERE organization_id = $1
  AND (sqlc.narg('action')::text IS NULL OR action = sqlc.narg('action')::text)
ORDER BY created_at DESC
LIMIT $2;

-- name: CreateAbuseReport :one
INSERT INTO abuse_reports (id, page_id, public_id, page_url, category, details, reporter_ip_hash, status)
VALUES ($1, $2, $3, $4, $5, $6, $7, 'pending')
RETURNING *;

-- name: ListAbuseReports :many
SELECT * FROM abuse_reports
WHERE (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
ORDER BY created_at DESC
LIMIT $1;

-- name: UpdateAbuseReportStatus :one
UPDATE abuse_reports
SET status = $2
WHERE id = $1
RETURNING *;
