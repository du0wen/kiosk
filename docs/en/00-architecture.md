# 00 - Architecture Overview

[简体中文](../zh-CN/00-架构总览.md)

## Goals

Kiosk v2 replaces the Next.js server and Rust CLI with separable Go-first components. The static `kioskd` binary embeds the web console and SQL migrations, runs without Node.js, and targets 20–40 MB of idle memory. The console uses the [REST contract](../../api/openapi.yaml) and can be replaced at runtime using `--web-dir`. Publishing, viewing, permissions, Markdown and HTML exports, and MCP work without the optional renderer. PDF, PNG, and JPEG export require it.

## Repository and dependency boundaries

| Path | Responsibility |
|---|---|
| `api/openapi.yaml` | Frozen OpenAPI 3.0.3 REST contract |
| `cmd/kioskd/` and `cmd/kiosk/` | Server and CLI entry points |
| `pkg/client/` and `internal/cli/` | Public Go HTTP SDK and CLI implementation, including local page mappings and loopback login |
| `internal/server/config/` | Configuration merge and origin validation |
| `internal/server/service/` | HTTP-independent use cases |
| `internal/server/{api,mcp,serving}/` | REST, Streamable HTTP MCP, and HTML serving and viewer routes |
| `internal/server/{auth,protection}/` | Sessions, OAuth/OIDC, PKCE, tokens, RBAC, quotas, and rate limits with a Redis or in-memory backend |
| `internal/server/{storage,renderclient,setup}/` | Storage profiles and migration, optional rendering client, and first-run setup |
| `internal/server/db/` | PostgreSQL pool, goose migrations, hand-written SQL queries, and generated sqlc code |
| `apps/web/`, `apps/site/`, and `apps/render/` | Console SPA, static website, and optional Node.js and Playwright renderer |
| `Dockerfile` | Server image build |
| `deploy/` | Self-hosted Docker Compose configuration and environment template |

`cmd/kiosk`, `internal/cli`, and `pkg/client` must remain independent of `internal/server/...`. Run `make check-boundaries` to verify this. The API, MCP, and serving packages use the service layer independently. The console uses public OpenAPI endpoints and standard browser sign-in flows. These boundaries allow components to move to separate repositories if needed.

## Origin isolation

| Origin | Routes | Security |
|---|---|---|
| `APP_ORIGIN` | Console, `/api/*`, branded viewer at `/v/<id>`, and `/mcp` | Host-only `__Host-` session cookie with `Path=/; Secure; HttpOnly; SameSite=Lax` |
| `SERVE_ORIGIN` | Embed-only render endpoint (`/p/<id>`) | Cookie-free serving with strict CSP (`connect-src 'none'`, `frame-ancestors <APP_ORIGIN>`). Requires a 60s page-bound `?k=` serve-token minted by `/v/<id>` or `/view`, redirects top-level `document` navigation back to `/v/<id>`, and injects watermarks server-side. |

The built-in `/v/<id>` viewer works when the console is absent. It applies organization branding and embeds the rendered page in a sandboxed iframe, minting a serve token when needed. A custom frontend can use `GET /api/v1/pages/{id}/view` to build its own viewer.

## Technology

The server uses `net/http`, pgx, sqlc, and goose. Authentication uses OAuth2, OIDC, and Argon2id. The console uses Vite and TypeScript without a runtime framework. Markdown export uses `html-to-markdown/v2`, and the CLI uses Cobra. GoReleaser builds with `CGO_ENABLED=0`.
