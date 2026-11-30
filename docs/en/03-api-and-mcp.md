# API and MCP Contracts

[简体中文](../zh-CN/03-API与MCP契约.md)

## REST API

[api/openapi.yaml](../../api/openapi.yaml) is the source of truth for the REST API. The specification uses OpenAPI 3.0.3 and supports code generation with `oapi-codegen` and `openapi-typescript`.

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
| `orgs` | `/api/v1/orgs` for listing, creation, switching the active organization, renaming, deletion, and ownership transfer, plus membership management and `/api/v1/invitations/{invitationId}` |
| `pages` | `POST /api/v1/pages` accepts `text/html` with `X-Kiosk-Title` and `X-Kiosk-Visibility`. `GET /api/v1/pages` supports a CLI cursor and console sorting and filters. Page-specific operations use `/api/v1/pages/{id}` and its `/export`, `/view`, and `/versions` subpaths. |
| `tokens` | `/api/v1/tokens` for listing, creating, and revoking API tokens |
| `templates` | `/api/v1/templates`, `POST /api/v1/templates/import-starters`, and `/api/v1/templates/{slug}` with version restoration |
| `settings` | `GET` and `PATCH /api/v1/settings` for branding, watermarks, security policy, and quota usage |
| `audit` | `GET /api/v1/audit-logs` and the public, rate-limited `POST /api/v1/reports` |
| `admin` | `/api/admin/{readiness,signup-policy,unpublish,reports}`, `/api/admin/pages/deleted` and `/api/admin/pages/{id}/restore` for cross-workspace moderation and recovery, and `/api/admin/storage/{profiles,migrations}` |
| `setup` | `/api/setup/{status,test-db,init-db,test-storage,complete}`, locked after setup completes |

## HTML serving and MCP

These endpoints use protocols outside the REST OpenAPI specification.

| Endpoint | Package | Behavior |
|---|---|---|
| `GET /p/{id}` | `internal/server/serving` | Serves raw HTML on `SERVE_ORIGIN` without cookies and with a strict CSP that blocks outbound network requests. |
| `GET /v/{id}` | `internal/server/serving` | Serves the built-in branded HTML viewer on `APP_ORIGIN`. |
| `POST /mcp` | `internal/server/mcp` | Accepts stateless Streamable HTTP JSON-RPC 2.0 requests on `APP_ORIGIN`. Authenticate with an `Authorization: Bearer kiosk_api_…` header. MCP operations use the shared `service/` layer. |
