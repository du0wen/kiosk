-- +goose Up
-- Clean Kiosk v2 Postgres baseline schema.
-- All primary keys are application-generated UUIDv7 (uuid) and all timestamps use timestamptz.

CREATE TABLE users (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    email text NOT NULL UNIQUE,
    email_verified boolean NOT NULL DEFAULT false,
    password_hash text,
    avatar_url text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE organizations (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    slug text NOT NULL UNIQUE,
    logo_url text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE user_identities (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider text NOT NULL,
    provider_subject text NOT NULL,
    email text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT user_identities_provider_subject_uq UNIQUE (provider, provider_subject)
);

CREATE INDEX user_identities_user_idx ON user_identities (user_id);

CREATE TABLE sessions (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash text NOT NULL UNIQUE,
    active_organization_id uuid REFERENCES organizations(id) ON DELETE SET NULL,
    ip_address text,
    user_agent text,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX sessions_user_idx ON sessions (user_id);
CREATE INDEX sessions_expires_idx ON sessions (expires_at);

CREATE TABLE oidc_auth_codes (
    id uuid PRIMARY KEY,
    code_hash text NOT NULL UNIQUE,
    client_id text NOT NULL,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    redirect_uri text NOT NULL,
    code_challenge text NOT NULL,
    code_challenge_method text NOT NULL,
    scopes text[] NOT NULL DEFAULT '{}',
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT oidc_auth_codes_method_ck CHECK (code_challenge_method = 'S256')
);

CREATE INDEX oidc_auth_codes_user_idx ON oidc_auth_codes (user_id);

CREATE TABLE oidc_access_tokens (
    id uuid PRIMARY KEY,
    token_hash text NOT NULL UNIQUE,
    client_id text NOT NULL,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    scopes text[] NOT NULL DEFAULT '{}',
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX oidc_access_tokens_user_idx ON oidc_access_tokens (user_id);

CREATE TABLE org_members (
    id uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role text NOT NULL DEFAULT 'member',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT org_members_org_user_uq UNIQUE (organization_id, user_id),
    CONSTRAINT org_members_role_ck CHECK (role IN ('owner', 'admin', 'member'))
);

CREATE INDEX org_members_user_idx ON org_members (user_id);

CREATE TABLE org_invitations (
    id uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    email text NOT NULL,
    role text NOT NULL DEFAULT 'member',
    status text NOT NULL DEFAULT 'pending',
    inviter_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT org_invitations_role_ck CHECK (role IN ('admin', 'member')),
    CONSTRAINT org_invitations_status_ck CHECK (status IN ('pending', 'accepted', 'rejected', 'canceled', 'expired'))
);

CREATE INDEX org_invitations_org_idx ON org_invitations (organization_id);
CREATE INDEX org_invitations_email_idx ON org_invitations (email);

CREATE TABLE api_tokens (
    id uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    created_by uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name text NOT NULL,
    token_hash text NOT NULL UNIQUE,
    token_fingerprint text NOT NULL,
    scopes text[] NOT NULL DEFAULT ARRAY['identity:read', 'pages:read', 'pages:write', 'pages:export'],
    last_used_at timestamptz,
    expires_at timestamptz,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX api_tokens_org_idx ON api_tokens (organization_id);
CREATE INDEX api_tokens_org_active_idx ON api_tokens (organization_id) WHERE revoked_at IS NULL;

CREATE TABLE storage_profiles (
    id uuid PRIMARY KEY,
    name text NOT NULL UNIQUE,
    provider text NOT NULL,
    config jsonb NOT NULL DEFAULT '{}'::jsonb,
    credentials_ciphertext text NOT NULL,
    credentials_iv text NOT NULL,
    credentials_tag text NOT NULL,
    credential_key_version integer NOT NULL DEFAULT 1,
    enabled boolean NOT NULL DEFAULT false,
    is_default boolean NOT NULL DEFAULT false,
    status text NOT NULL DEFAULT 'unverified',
    last_checked_at timestamptz,
    last_error_code text,
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    updated_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT storage_profiles_provider_ck CHECK (provider IN ('filesystem', 's3', 'vercel_blob')),
    CONSTRAINT storage_profiles_status_ck CHECK (status IN ('unverified', 'healthy', 'degraded', 'error'))
);

CREATE UNIQUE INDEX storage_profiles_single_default_uq ON storage_profiles (is_default) WHERE is_default = true;
CREATE INDEX storage_profiles_provider_idx ON storage_profiles (provider);

CREATE TABLE page_content (
    id uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    storage_profile_id uuid NOT NULL REFERENCES storage_profiles(id),
    object_key text NOT NULL,
    content_hash text NOT NULL,
    size_bytes integer NOT NULL,
    status text NOT NULL DEFAULT 'ready',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT page_content_profile_key_uq UNIQUE (storage_profile_id, object_key),
    CONSTRAINT page_content_org_profile_hash_uq UNIQUE (organization_id, storage_profile_id, content_hash),
    CONSTRAINT page_content_hash_ck CHECK (content_hash ~ '^[0-9a-f]{64}$'),
    CONSTRAINT page_content_size_ck CHECK (size_bytes BETWEEN 1 AND 2097152),
    CONSTRAINT page_content_status_ck CHECK (status IN ('ready', 'missing', 'quarantined'))
);

CREATE TABLE storage_migrations (
    id uuid PRIMARY KEY,
    kind text NOT NULL,
    status text NOT NULL DEFAULT 'pending',
    source_profile_id uuid REFERENCES storage_profiles(id),
    target_profile_id uuid REFERENCES storage_profiles(id),
    cursor text,
    options jsonb NOT NULL DEFAULT '{}'::jsonb,
    processed_count integer NOT NULL DEFAULT 0,
    migrated_count integer NOT NULL DEFAULT 0,
    failed_count integer NOT NULL DEFAULT 0,
    total_bytes bigint NOT NULL DEFAULT 0,
    last_error_code text,
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    started_at timestamptz,
    updated_at timestamptz NOT NULL DEFAULT now(),
    completed_at timestamptz,
    CONSTRAINT storage_migrations_kind_ck CHECK (kind IN ('backfill', 'repoint', 'purge', 'orphan_scan', 'orphan_delete')),
    CONSTRAINT storage_migrations_status_ck CHECK (status IN ('pending', 'running', 'completed', 'completed_with_failures', 'failed')),
    CONSTRAINT storage_migrations_counts_ck CHECK (processed_count >= 0 AND migrated_count >= 0 AND failed_count >= 0 AND total_bytes >= 0)
);

CREATE INDEX storage_migrations_status_idx ON storage_migrations (status, created_at);

CREATE TABLE storage_migration_failures (
    id uuid PRIMARY KEY,
    migration_id uuid NOT NULL REFERENCES storage_migrations(id) ON DELETE CASCADE,
    source_type text NOT NULL,
    source_id text NOT NULL,
    error_code text NOT NULL,
    attempts integer NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    last_attempt_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT storage_migration_failures_source_uq UNIQUE (migration_id, source_type, source_id),
    CONSTRAINT storage_migration_failures_source_type_ck CHECK (source_type IN ('page', 'version', 'content', 'object')),
    CONSTRAINT storage_migration_failures_attempts_ck CHECK (attempts > 0)
);

CREATE INDEX storage_migration_failures_run_idx ON storage_migration_failures (migration_id);

CREATE TABLE pages (
    id uuid PRIMARY KEY,
    public_id text NOT NULL UNIQUE,
    organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    created_by uuid NOT NULL REFERENCES users(id),
    title text,
    current_content_id uuid REFERENCES page_content(id) ON DELETE SET NULL,
    size_bytes integer NOT NULL,
    content_hash text,
    view_count integer NOT NULL DEFAULT 0,
    visibility text NOT NULL DEFAULT 'org',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by uuid REFERENCES users(id),
    deleted_at timestamptz,
    deleted_by uuid REFERENCES users(id),
    blocked_at timestamptz,
    blocked_reason text,
    CONSTRAINT pages_visibility_ck CHECK (visibility IN ('org', 'public'))
);

CREATE INDEX pages_org_active_idx ON pages (organization_id) WHERE deleted_at IS NULL;
CREATE INDEX pages_org_updated_idx ON pages (organization_id, updated_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX pages_org_views_idx ON pages (organization_id, view_count DESC) WHERE deleted_at IS NULL;

CREATE TABLE page_versions (
    id uuid PRIMARY KEY,
    page_id uuid NOT NULL REFERENCES pages(id) ON DELETE CASCADE,
    content_id uuid REFERENCES page_content(id) ON DELETE SET NULL,
    title text,
    edited_by uuid REFERENCES users(id),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX page_versions_page_idx ON page_versions (page_id, created_at DESC);

CREATE TABLE org_settings (
    organization_id uuid PRIMARY KEY REFERENCES organizations(id) ON DELETE CASCADE,
    theme_color text,
    export_watermark text,
    watermark_mode text NOT NULL DEFAULT 'footer',
    watermark_scope text NOT NULL DEFAULT 'org_only',
    watermark_include_viewer boolean NOT NULL DEFAULT false,
    watermark_opacity integer NOT NULL DEFAULT 8,
    allow_public_pages boolean NOT NULL DEFAULT true,
    allow_member_export boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT org_settings_watermark_mode_ck CHECK (watermark_mode IN ('off', 'footer', 'fullpage')),
    CONSTRAINT org_settings_watermark_scope_ck CHECK (watermark_scope IN ('org_only', 'all')),
    CONSTRAINT org_settings_watermark_opacity_ck CHECK (watermark_opacity BETWEEN 4 AND 25)
);

CREATE TABLE org_templates (
    id uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    slug text NOT NULL,
    name text NOT NULL,
    category text NOT NULL DEFAULT 'custom',
    description text,
    prompt_guidelines text,
    current_content_id uuid REFERENCES page_content(id) ON DELETE SET NULL,
    current_version integer NOT NULL DEFAULT 1,
    is_default boolean NOT NULL DEFAULT false,
    created_by uuid NOT NULL REFERENCES users(id),
    updated_by uuid REFERENCES users(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    CONSTRAINT org_templates_category_ck CHECK (category IN ('report', 'proposal', 'dashboard', 'doc', 'deck', 'custom'))
);

CREATE UNIQUE INDEX org_templates_org_slug_active_uq ON org_templates (organization_id, slug) WHERE deleted_at IS NULL;
CREATE INDEX org_templates_org_category_idx ON org_templates (organization_id, category) WHERE deleted_at IS NULL;

CREATE TABLE org_template_versions (
    id uuid PRIMARY KEY,
    template_id uuid NOT NULL REFERENCES org_templates(id) ON DELETE CASCADE,
    version_number integer NOT NULL,
    content_id uuid REFERENCES page_content(id) ON DELETE SET NULL,
    prompt_guidelines text,
    change_note text,
    created_by uuid NOT NULL REFERENCES users(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT org_template_versions_tpl_num_uq UNIQUE (template_id, version_number)
);

CREATE TABLE org_audit_logs (
    id uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    actor_user_id uuid REFERENCES users(id) ON DELETE SET NULL,
    actor_email text,
    action text NOT NULL,
    target_type text,
    target_id text,
    summary text,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX org_audit_logs_org_created_idx ON org_audit_logs (organization_id, created_at DESC);
CREATE INDEX org_audit_logs_org_action_idx ON org_audit_logs (organization_id, action);

CREATE TABLE abuse_reports (
    id uuid PRIMARY KEY,
    page_id uuid REFERENCES pages(id) ON DELETE SET NULL,
    public_id text,
    page_url text NOT NULL,
    category text NOT NULL DEFAULT 'phishing',
    details text NOT NULL,
    reporter_ip_hash text,
    status text NOT NULL DEFAULT 'pending',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT abuse_reports_status_ck CHECK (status IN ('pending', 'reviewed', 'resolved', 'dismissed'))
);

CREATE INDEX abuse_reports_page_idx ON abuse_reports (page_id);
CREATE INDEX abuse_reports_status_idx ON abuse_reports (status);
CREATE INDEX abuse_reports_created_idx ON abuse_reports (created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS abuse_reports;
DROP TABLE IF EXISTS org_audit_logs;
DROP TABLE IF EXISTS org_template_versions;
DROP TABLE IF EXISTS org_templates;
DROP TABLE IF EXISTS org_settings;
DROP TABLE IF EXISTS page_versions;
DROP TABLE IF EXISTS pages;
DROP TABLE IF EXISTS storage_migration_failures;
DROP TABLE IF EXISTS storage_migrations;
DROP TABLE IF EXISTS page_content;
DROP TABLE IF EXISTS storage_profiles;
DROP TABLE IF EXISTS api_tokens;
DROP TABLE IF EXISTS org_invitations;
DROP TABLE IF EXISTS org_members;
DROP TABLE IF EXISTS oidc_access_tokens;
DROP TABLE IF EXISTS oidc_auth_codes;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS user_identities;
DROP TABLE IF EXISTS organizations;
DROP TABLE IF EXISTS users;
