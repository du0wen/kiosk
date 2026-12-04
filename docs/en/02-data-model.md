# 02 - Data Model and Storage

[简体中文](../zh-CN/02-数据模型与存储.md)

The [baseline migration](../../internal/server/db/migrations/00001_initial_schema.sql) defines the schema. [embed.go](../../internal/server/db/embed.go) embeds migrations in the binary. sqlc generates type-safe queries in `internal/server/db/sqlc/`.

Primary keys use application-generated UUIDv7 values. Timestamps use `timestamptz`. Pages have unique 12-character base62 public IDs for URLs and REST identifiers. Page, version, and template HTML uses content-addressed storage through `page_content`.

| Table | Purpose and constraints |
|---|---|
| `users` | Unique email and optional password hash |
| `user_identities` | Unique provider and subject pair for OAuth or OIDC accounts |
| `sessions` | Unique token hash and the active organization |
| `oidc_auth_codes` | PKCE authorization codes requiring `S256` |
| `oidc_access_tokens` | Short-lived CLI exchange tokens |
| `organizations` | Unique slug |
| `org_members` | Unique organization and user pair with `owner`, `admin`, or `member` role and optional `disabled_at` for organization-level suspension |
| `org_invitations` | Admin and member invitations with a five-state lifecycle |
| `api_tokens` | Unique token hash, fingerprint, scopes, and an active-token partial index |
| `storage_profiles` | Filesystem, S3-compatible, and Vercel Blob backends with AES-GCM-encrypted credentials and one global default |
| `page_content` | SHA-256 addressing, 1 byte to 2 MiB per object, deduplicated by organization, profile, and hash, with automatic read fallback across enabled replicas |
| `storage_migrations` | Backfill (copies objects and registers target `page_content` replicas), repoint (switches page, version, and template references), purge (removes unreferenced source replicas once verified on target), orphan scan, and orphan deletion |
| `storage_migration_failures` | Retry details keyed by migration, source type, and source ID |
| `pages` | Unique public ID, organization or public visibility, soft deletion, blocking, and active-page indexes |
| `page_versions` | Append-only snapshots referencing content and editor |
| `org_settings` | Branding, watermark mode and opacity, public sharing, and member export policy |
| `org_templates` | Six template categories with unique active slugs per organization |
| `org_template_versions` | Unique version numbers per template |
| `org_audit_logs` | Audit events for pages, templates, organizations, members, and tokens |
| `abuse_reports` | Hashed reporter IP and pending, reviewed, resolved, or dismissed status |
