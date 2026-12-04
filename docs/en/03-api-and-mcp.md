# API and MCP Contracts

[简体中文](../zh-CN/03-API与MCP契约.md)

## REST API

[api/openapi.yaml](../../api/openapi.yaml) is the source of truth for the REST API. The specification uses OpenAPI 3.0.3 and supports code generation with `oapi-codegen` and `openapi-typescript`.

The Go SDK and CLI retry a bodyless GET once when its TLS handshake ends with EOF or unexpected EOF. Mutating requests are excluded from this retry.

### Error responses

JSON error responses use a shared envelope.

```json
{
  "error": {
    "code": "bad_request",
    "message": "Human-readable description"
  }
}
```

Quota errors return `409 Conflict` with additional `quota`, `current`, and `limit` fields. See `QuotaExceededErrorResponse` in the specification.

### Endpoint groups

| Tag | Endpoints |
|---|---|
| `system` | `GET /healthz` |
| `auth` | `/api/auth/{providers,sign-up,sign-in,sign-out}`, `/api/auth/oauth/{provider}/{start,callback}`, `/api/auth/oauth2/{authorize,token}`, `POST /api/cli/token`, and `GET /api/v1/me` |
| `orgs` | `/api/v1/orgs` for listing, creation, switching the active organization, renaming, deletion, and ownership transfer, plus membership management (`PATCH /api/v1/orgs/{orgId}/members/{memberId}` supports `role` and `disabled`) and `/api/v1/invitations/{invitationId}` |
| `pages` | `POST /api/v1/pages` accepts `text/html` with `X-Kiosk-Title` and `X-Kiosk-Visibility`. `GET /api/v1/pages` supports a CLI cursor and console sorting and filters. Page-specific operations use `/api/v1/pages/{id}` and its `/export`, `/view`, and `/versions` subpaths. |
| `tokens` | `/api/v1/tokens` for listing, creating, and revoking API tokens |
| `templates` | `/api/v1/templates`, `POST /api/v1/templates/import-starters`, and `/api/v1/templates/{slug}` with version restoration (pure Markdown style guidelines via `promptGuidelines`) |
| `settings` | `GET` and `PATCH /api/v1/settings` for branding, watermarks, security policy, and quota usage |
| `audit` | `GET /api/v1/audit-logs` and the public, rate-limited `POST /api/v1/reports` |
| `admin` | `/api/admin/{readiness,signup-policy,unpublish,reports}`, `/api/admin/pages/deleted` and `/api/admin/pages/{id}/restore` for cross-workspace moderation and recovery, and `/api/admin/storage/{profiles,migrations}` |
| `setup` | `/api/setup/{status,test-db,init-db,test-storage,complete}`, locked after setup completes |

## HTML serving and MCP

These endpoints use protocols outside the REST OpenAPI specification.

| Endpoint | Package | Behavior |
|---|---|---|
| `GET /p/{id}` | `internal/server/serving` | Embed-only rendering endpoint on `SERVE_ORIGIN` (zero cookies, strict CSP with `frame-ancestors <APP_ORIGIN>`). Requires a 60s page-bound `?k=` token, redirects top-level `document` requests to `/v/{id}`, and injects watermarks server-side. |
| `GET /v/{id}` | `internal/server/serving` | Serves the built-in branded HTML viewer on `APP_ORIGIN`. |
| `POST /mcp` | `internal/server/mcp` | Accepts stateless Streamable HTTP JSON-RPC 2.0 requests on `APP_ORIGIN`. Authenticate with an `Authorization: Bearer kiosk_api_…` header. Exposes `publish_page`, `list_pages`, `get_page`, `set_page_visibility`, `delete_page`, `list_templates`, `get_template`, and `whoami` via the shared `service/` layer. |

### MCP OAuth discovery

`GET /.well-known/oauth-protected-resource/mcp` advertises `APP_ORIGIN/mcp` and its authorization server. The OAuth discovery document at `GET /.well-known/oauth-authorization-server` advertises public client registration, the authorization endpoint, and the token endpoint under `/oauth/mcp/`. The token exchange uses form-encoded authorization code requests with PKCE S256 and an exact `resource` URL. These discovery and OAuth responses follow their protocol formats.

For self-hosting, set `APP_ORIGIN` to the HTTPS URL clients should use. Both the MCP resource and OAuth issuer use this origin. A separate OAuth host or MCP host alias is not configurable, and the raw serving origin does not expose MCP. Clients that use static credentials can continue to send a workspace API token.
