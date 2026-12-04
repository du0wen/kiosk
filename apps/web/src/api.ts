import { getLocale, type Locale } from "./i18n.ts";
import { buildQuery } from "./router.ts";

export class ApiClientError extends Error {
  status: number;
  code: string;
  quota?: string;
  current?: number;
  limit?: number;

  constructor(status: number, code: string, message: string, quota?: string, current?: number, limit?: number) {
    super(message);
    this.name = "ApiClientError";
    this.status = status;
    this.code = code;
    this.quota = quota;
    this.current = current;
    this.limit = limit;
  }
}

export interface AuthProviders {
  emailPassword: boolean;
  github: boolean;
  google: boolean;
  oidc: boolean;
  oidcDisplayName: string | null;
  allowPublicSignup: boolean;
}

export interface UserSummary {
  id: string;
  name: string;
  email: string;
  avatarUrl?: string | null;
}

export interface MeResponse {
  user: UserSummary | null;
  organization: { id: string; name: string; slug: string } | null;
  role: "owner" | "admin" | "member";
  isSystemAdmin?: boolean;
}

export interface OrganizationSummary {
  id: string;
  name: string;
  slug: string;
  logoUrl?: string | null;
  role: "owner" | "admin" | "member";
  isActive: boolean;
  createdAt: string;
}

export interface PageItem {
  id: string;
  url: string;
  rawUrl: string;
  title: string | null;
  visibility: "org" | "public";
  sizeBytes: number;
  viewCount: number;
  createdBy?: string;
  creatorName?: string | null;
  createdAt: string;
  updatedAt: string;
}

export interface PageListResponse {
  pages: PageItem[];
  nextCursor: string | null;
  total?: number;
  summary?: {
    total: number;
    publicCount: number;
    orgCount: number;
    totalViews: number;
  };
}

export interface PageVersionItem {
  id: string;
  title: string | null;
  editor: string | null;
  createdAt: string;
  current: boolean;
}

export interface OrgMember {
  id: string;
  userId: string;
  name: string | null;
  email: string;
  role: "owner" | "admin" | "member";
  status?: "active" | "disabled";
  disabledAt?: string | null;
  joinedAt: string;
}

export interface OrgInvitation {
  id: string;
  email: string;
  role: "admin" | "member";
  status: string;
  expiresAt: string;
  createdAt: string;
}

export interface OrgSettings {
  organizationName: string;
  themeColor: string | null;
  exportWatermark: string | null;
  watermarkMode: "off" | "footer" | "fullpage";
  watermarkScope: "org_only" | "all";
  watermarkIncludeViewer: boolean;
  watermarkOpacity: number;
  allowPublicPages: boolean;
  allowMemberExport: boolean;
}

export interface OrgUsage {
  pageCount: number;
  storageBytes: number;
  memberCount: number;
  activeTokenCount: number;
}

export interface OrgQuotas {
  maxPages: number;
  maxStorageBytes: number;
  maxMembers: number;
  maxActiveTokens: number;
}

export interface ApiTokenItem {
  id: string;
  name: string;
  tokenFingerprint: string;
  scopes: string[];
  expiresAt: string | null;
  lastUsedAt: string | null;
  revokedAt: string | null;
  createdAt: string;
  creator: string;
}

export interface TemplateItem {
  id: string;
  slug: string;
  name: string;
  category: string;
  description: string | null;
  promptGuidelines: string | null;
  version: number;
  isDefault: boolean;
  updatedAt: string;
}

export interface TemplateVersionItem {
  versionNumber: number;
  changeNote: string | null;
  createdAt: string;
}

export interface AuditLogEntry {
  id: string;
  actorUserId: string | null;
  actorEmail: string | null;
  action: string;
  targetType: string | null;
  targetId: string | null;
  summary: string | null;
  createdAt: string;
}

export interface AdminInactivePage {
  publicId: string;
  title: string | null;
  organizationId: string;
  organizationName: string;
  visibility: "org" | "public";
  sizeBytes: number;
  state: "deleted" | "blocked";
  deletedAt: string | null;
  deletedByEmail: string | null;
  blockedAt: string | null;
  blockedReason: string | null;
  updatedAt: string;
}

export interface StorageProfile {
  id: string;
  name: string;
  provider: "filesystem" | "s3" | "vercel_blob";
  config: Record<string, unknown>;
  enabled: boolean;
  isDefault: boolean;
  status: string;
  lastCheckedAt: string | null;
  lastErrorCode: string | null;
  objectCount?: number;
  storedBytes?: number;
}

export interface StorageMigrationItem {
  id: string;
  kind: "backfill" | "repoint" | "purge" | "orphan_scan" | "orphan_delete";
  status: string;
  sourceProfileId: string | null;
  targetProfileId: string | null;
  processedCount: number;
  migratedCount: number;
  failedCount: number;
  totalBytes: number;
  lastErrorCode: string | null;
  createdAt: string;
  updatedAt: string;
}

export function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

export function formatDateTime(iso: string, localeOverride?: Locale): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  const loc = (localeOverride ?? getLocale()) === "zh" ? "zh-CN" : "en-US";
  return d.toLocaleString(loc, { dateStyle: "medium", timeStyle: "short" });
}

export function createApiClient(baseUrl = "", fetchImpl: typeof fetch = fetch) {
  async function req<T>(method: string, path: string, body?: unknown, extraHeaders?: Record<string, string>): Promise<T> {
    const headers: Record<string, string> = { ...extraHeaders };
    let payload: BodyInit | undefined;
    if (body !== undefined) {
      if (typeof body === "string") {
        payload = body;
      } else {
        headers["Content-Type"] = "application/json";
        payload = JSON.stringify(body);
      }
    }
    const res = await fetchImpl(`${baseUrl}${path}`, {
      method,
      headers,
      body: payload,
      credentials: "same-origin",
    });
    if (!res.ok) {
      let code = "http_error";
      let message = `HTTP ${res.status}`;
      let quota: string | undefined;
      let current: number | undefined;
      let limit: number | undefined;
      try {
        const errJson = (await res.json()) as {
          error?: { code?: string; message?: string; quota?: string; current?: number; limit?: number };
        };
        if (errJson.error) {
          code = errJson.error.code ?? code;
          message = errJson.error.message ?? message;
          quota = errJson.error.quota;
          current = errJson.error.current;
          limit = errJson.error.limit;
        }
      } catch {
        // ignore non-json body
      }
      throw new ApiClientError(res.status, code, message, quota, current, limit);
    }
    if (res.status === 204) return undefined as T;
    return (await res.json()) as T;
  }

  return {
    getAuthProviders: () => req<AuthProviders>("GET", "/api/auth/providers"),
    signIn: (email: string, password: string) =>
      req<{ user: UserSummary; activeOrganizationId: string }>("POST", "/api/auth/sign-in", { email, password }),
    signUp: (name: string, email: string, password: string) =>
      req<{ user: UserSummary; activeOrganizationId: string }>("POST", "/api/auth/sign-up", { name, email, password }),
    signOut: () => req<void>("POST", "/api/auth/sign-out"),
    authorizeOidcClient: (payload: {
      clientId: string;
      redirectUri: string;
      state: string;
      codeChallenge: string;
      codeChallengeMethod: string;
      scope: string;
      resource?: string;
      organizationId?: string;
      decision: "approve" | "deny";
    }) => req<{ redirectUrl: string }>("POST", "/api/auth/oauth2/authorize", payload),
    getMe: () => req<MeResponse>("GET", "/api/v1/me"),

    listOrgs: () => req<{ organizations: OrganizationSummary[] }>("GET", "/api/v1/orgs"),
    createOrg: (name: string) => req<OrganizationSummary>("POST", "/api/v1/orgs", { name }),
    setActiveOrg: (organizationId: string) => req<OrganizationSummary>("POST", "/api/v1/orgs/active", { organizationId }),
    getOrg: (orgId: string) =>
      req<{ organization: OrganizationSummary; usage: OrgUsage; quotas: OrgQuotas }>("GET", `/api/v1/orgs/${orgId}`),
    renameOrg: (orgId: string, name: string) => req<OrganizationSummary>("PATCH", `/api/v1/orgs/${orgId}`, { name }),
    deleteOrg: (orgId: string, confirmName: string) => req<void>("DELETE", `/api/v1/orgs/${orgId}`, { confirmName }),
    transferOrg: (orgId: string, targetUserId: string) =>
      req<{ ok: boolean }>("POST", `/api/v1/orgs/${orgId}/transfer`, { targetUserId }),

    listMembers: (orgId: string) =>
      req<{ members: OrgMember[]; invitations: OrgInvitation[] }>("GET", `/api/v1/orgs/${orgId}/members`),
    updateMember: (orgId: string, memberId: string, body: { role?: string; disabled?: boolean }) =>
      req<OrgMember>("PATCH", `/api/v1/orgs/${orgId}/members/${memberId}`, body),
    updateMemberRole: (orgId: string, memberId: string, role: string) =>
      req<OrgMember>("PATCH", `/api/v1/orgs/${orgId}/members/${memberId}`, { role }),
    removeMember: (orgId: string, memberId: string) =>
      req<void>("DELETE", `/api/v1/orgs/${orgId}/members/${memberId}`),
    inviteMember: (orgId: string, email: string, role: string) =>
      req<OrgInvitation>("POST", `/api/v1/orgs/${orgId}/invitations`, { email, role }),
    cancelInvitation: (orgId: string, invId: string) =>
      req<void>("DELETE", `/api/v1/orgs/${orgId}/invitations/${invId}`),
    getInvitation: (invId: string) =>
      req<{ id: string; organizationName: string; email: string; role: string; status: string }>("GET", `/api/v1/invitations/${invId}`),
    acceptInvitation: (invId: string) => req<OrganizationSummary>("POST", `/api/v1/invitations/${invId}/accept`),
    rejectInvitation: (invId: string) => req<{ ok: boolean }>("POST", `/api/v1/invitations/${invId}/reject`),

    listPages: (params: { q?: string; visibility?: string; owner?: string; sort?: string; page?: number }) =>
      req<PageListResponse>("GET", `/api/v1/pages${buildQuery(params)}`),
    publishPage: (html: string, title: string, visibility: "org" | "public") =>
      req<{ id: string; url: string }>("POST", "/api/v1/pages", html, {
        "Content-Type": "text/html; charset=utf-8",
        "X-Kiosk-Title": encodeURIComponent(title),
        "X-Kiosk-Title-Encoding": "uri",
        "X-Kiosk-Visibility": visibility,
      }),
    patchPage: (id: string, body: { visibility?: "org" | "public"; title?: string }) =>
      req<PageItem>("PATCH", `/api/v1/pages/${encodeURIComponent(id)}`, body),
    deletePage: (id: string) => req<void>("DELETE", `/api/v1/pages/${encodeURIComponent(id)}`),
    listPageVersions: (id: string) =>
      req<{ versions: PageVersionItem[] }>("GET", `/api/v1/pages/${encodeURIComponent(id)}/versions`),
    restorePageVersion: (id: string, versionId: string) =>
      req<{ id: string }>("POST", `/api/v1/pages/${encodeURIComponent(id)}/versions/${encodeURIComponent(versionId)}/restore`),

    getSettings: () =>
      req<{ settings: OrgSettings; usage: OrgUsage; quotas: OrgQuotas }>("GET", "/api/v1/settings"),
    updateSettings: (body: Partial<OrgSettings>) => req<OrgSettings>("PATCH", "/api/v1/settings", body),

    listTokens: () => req<{ tokens: ApiTokenItem[] }>("GET", "/api/v1/tokens"),
    createToken: (name: string, scopes: string[], expiresInDays: number | null) =>
      req<{ token: string; metadata: ApiTokenItem }>("POST", "/api/v1/tokens", { name, scopes, expiresInDays }),
    revokeToken: (id: string) => req<void>("DELETE", `/api/v1/tokens/${encodeURIComponent(id)}`),

    listTemplates: () => req<{ templates: TemplateItem[] }>("GET", "/api/v1/templates"),
    getTemplate: (slug: string) => req<TemplateItem>("GET", `/api/v1/templates/${encodeURIComponent(slug)}`),
    createTemplate: (body: Record<string, unknown>) => req<TemplateItem>("POST", "/api/v1/templates", body),
    updateTemplate: (slug: string, body: Record<string, unknown>) =>
      req<TemplateItem>("PUT", `/api/v1/templates/${encodeURIComponent(slug)}`, body),
    deleteTemplate: (slug: string) => req<void>("DELETE", `/api/v1/templates/${encodeURIComponent(slug)}`),
    listTemplateVersions: (slug: string) =>
      req<{ versions: TemplateVersionItem[] }>("GET", `/api/v1/templates/${encodeURIComponent(slug)}/versions`),
    restoreTemplateVersion: (slug: string, versionNumber: number) =>
      req<TemplateItem>("POST", `/api/v1/templates/${encodeURIComponent(slug)}/versions/${versionNumber}/restore`),
    importStarters: () => req<{ importedCount: number }>("POST", "/api/v1/templates/import-starters"),

    listAuditLogs: (action?: string) =>
      req<{ logs: AuditLogEntry[] }>("GET", `/api/v1/audit-logs${buildQuery({ action, limit: 100 })}`),
    submitReport: (pageUrl: string, reason: string, category: string) =>
      req<{ id: string; status: string }>("POST", "/api/v1/reports", { pageUrl, reason, category }),

    getReadiness: () =>
      req<{ status: string; dependencies: Record<string, { status: string; latencyMs: number }> }>("GET", "/api/admin/readiness"),
    getSignupPolicy: () => req<{ allowPublicSignup: boolean }>("GET", "/api/admin/signup-policy"),
    setSignupPolicy: (allowPublicSignup: boolean) =>
      req<{ allowPublicSignup: boolean }>("PATCH", "/api/admin/signup-policy", { allowPublicSignup }),
    adminUnpublish: (publicId: string, reason: string) =>
      req<{ ok: boolean }>("POST", "/api/admin/unpublish", { publicId, reason }),
    listAdminDeletedPages: (q?: string) =>
      req<{ pages: AdminInactivePage[] }>("GET", `/api/admin/pages/deleted${buildQuery({ q })}`),
    adminRestorePage: (publicId: string) =>
      req<{ ok: boolean }>("POST", `/api/admin/pages/${encodeURIComponent(publicId)}/restore`),
    listAdminReports: () =>
      req<{ reports: Array<{ id: string; publicId: string | null; pageUrl: string; category: string; details: string; status: string; createdAt: string }> }>("GET", "/api/admin/reports"),
    updateAdminReport: (id: string, status: string) =>
      req<unknown>("PATCH", `/api/admin/reports/${encodeURIComponent(id)}`, { status }),
    listStorageProfiles: () => req<{ profiles: StorageProfile[] }>("GET", "/api/admin/storage/profiles"),
    createStorageProfile: (body: {
      name: string;
      provider: "filesystem" | "s3" | "vercel_blob";
      config: Record<string, unknown>;
      credentials?: Record<string, unknown>;
    }) => req<StorageProfile>("POST", "/api/admin/storage/profiles", body),
    updateStorageProfile: (
      id: string,
      body: { name?: string; config?: Record<string, unknown>; credentials?: Record<string, unknown> },
    ) => req<StorageProfile>("PATCH", `/api/admin/storage/profiles/${encodeURIComponent(id)}`, body),
    operateStorageProfile: (id: string, op: "test" | "enable" | "disable" | "default") =>
      req<StorageProfile>("POST", `/api/admin/storage/profiles/${encodeURIComponent(id)}/${op}`),
    deleteStorageProfile: (id: string) =>
      req<void>("DELETE", `/api/admin/storage/profiles/${encodeURIComponent(id)}`),
    listStorageMigrations: () => req<{ migrations: StorageMigrationItem[] }>("GET", "/api/admin/storage/migrations"),
    createStorageMigration: (body: {
      kind: string;
      sourceProfileId?: string;
      targetProfileId?: string;
      options?: Record<string, unknown>;
    }) => req<StorageMigrationItem>("POST", "/api/admin/storage/migrations", body),

    getSetupStatus: () =>
      req<{ writable: boolean; defaults: { appOrigin: string; serveOrigin: string; databaseUrl: string; localStorageDir: string; configPath: string } }>("GET", "/api/setup/status"),
    testSetupDb: (databaseUrl: string) => req<{ ok: boolean }>("POST", "/api/setup/test-db", { databaseUrl }),
    initSetupDb: (databaseUrl: string) => req<{ ok: boolean }>("POST", "/api/setup/init-db", { databaseUrl }),
    testSetupStorage: (body: { provider: string; config: Record<string, unknown>; credentials?: Record<string, unknown> }) =>
      req<{ ok: boolean }>("POST", "/api/setup/test-storage", body),
    completeSetup: (body: Record<string, unknown>) =>
      req<{ ok: boolean; persistedToDisk: boolean; configPath: string | null; envSnippet: string | null }>("POST", "/api/setup/complete", body),
  };
}

export const api = createApiClient();
