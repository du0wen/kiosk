# 03 - API 与 MCP 契约

[English](../en/03-api-and-mcp.md)

## 1. REST OpenAPI 契约规范

唯一契约源：[api/openapi.yaml](../../api/openapi.yaml)（冻结为 **OpenAPI `3.0.3`**，兼顾 `oapi-codegen` 与前端 `openapi-typescript` 生成器）。

Go SDK 和 CLI 的无请求体 GET 操作在 TLS 握手阶段遇到 EOF 或 unexpected EOF 时会自动重试一次。写操作不使用此重试机制。

### 统一错误响应
所有非 2xx JSON 错误统一采用如下信封格式：
```json
{
  "error": {
    "code": "bad_request",
    "message": "Human-readable description"
  }
}
```
配额超限（`409 Conflict`）额外携带 `quota`、`current`、`limit` 字段（见 `QuotaExceededErrorResponse`）。

### 10 大 Tag 路由域
1. `system`：`GET /healthz`
2. `auth`：`/api/auth/{providers,sign-up,sign-in,sign-out}`、`/api/auth/oauth/{provider}/{start,callback}`、`/api/auth/oauth2/{authorize,token}`、`POST /api/cli/token`、`GET /api/v1/me`
3. `orgs`：`/api/v1/orgs`（列表/创建/切换活跃组织/重命名/删除/所有权转让）、成员管理（`PATCH /api/v1/orgs/{orgId}/members/{memberId}` 支持修改 `role` 与 `disabled` 状态）与 `/api/v1/invitations/{invitationId}`
4. `pages`：`/api/v1/pages`（`POST` 接收 `text/html` + `X-Kiosk-Title` / `X-Kiosk-Visibility`；`GET` 同时支持 CLI `cursor` 与控制台多维筛选排序）、`/api/v1/pages/{id}`、`/export`、`/view`、`/versions`
5. `tokens`：`/api/v1/tokens`（列表、创建、吊销）
6. `templates`：`/api/v1/templates`、`POST /api/v1/templates/import-starters`、`/api/v1/templates/{slug}` 及版本恢复（存储与返回纯 Markdown 风格规范 `promptGuidelines`）
7. `settings`：`GET/PATCH /api/v1/settings`（品牌、水印、安全策略与配额用量）
8. `audit`：`GET /api/v1/audit-logs`、`POST /api/v1/reports`（公开限流举报）
9. `admin`：`/api/admin/{readiness,signup-policy,unpublish,reports}`、`/api/admin/pages/{deleted,{id}/restore}`（跨工作区软删除与封禁页面回收站及恢复）与 `/api/admin/storage/{profiles,migrations}`
10. `setup`：`/api/setup/{status,test-db,init-db,test-storage,complete}`（初始化完成后永久锁定）

---

## 2. OpenAPI 之外的协议端点

以下三类端点因非 REST JSON API 不纳入 `api/openapi.yaml`，由专属包承载：

| 端点 | 承载包 | 说明 |
|---|---|---|
| `GET /p/{id}` | `internal/server/serving` | 挂载于 `SERVE_ORIGIN` 的受控内嵌渲染端点（0 Cookie、`frame-ancestors <APP_ORIGIN>`、严格 CSP）；需携带 60s 单页绑定 `?k=`，顶层 `document` 直访 302 回 `/v/{id}`，响应体服务端强制注入水印 |
| `GET /v/{id}` | `internal/server/serving` | 挂载于 `APP_ORIGIN`，返回内置轻量品牌预览外壳 HTML |
| `POST /mcp` | `internal/server/mcp` | 无状态 Streamable HTTP JSON-RPC 2.0，复用 `kiosk_api_` Bearer Token 与 `service/` 用例层；提供 `publish_page`、`list_pages`、`get_page`、`set_page_visibility`、`delete_page`、`list_templates`、`get_template`、`whoami` |

### MCP OAuth 发现与域名

`GET /.well-known/oauth-protected-resource/mcp` 声明 `APP_ORIGIN/mcp` 及其授权服务器。`GET /.well-known/oauth-authorization-server` 提供客户端动态注册、授权和令牌端点，位于 `/oauth/mcp/` 下。兑换令牌使用表单编码的授权码请求、PKCE S256 和精确匹配的 `resource` URL。发现及 OAuth 响应遵循各自的协议格式。

自托管时将 `APP_ORIGIN` 配为客户端使用的 HTTPS 地址。MCP 资源和 OAuth 签发方都使用该域名；目前没有独立 OAuth 域名或 MCP 域名别名配置，原始页面域名也不开放 MCP。使用静态凭据的客户端仍可发送工作区 API 令牌。
