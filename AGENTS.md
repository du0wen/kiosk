# Kiosk v2

Go-first modular rewrite of Kiosk (`kioskd` + `kiosk` + decoupled `apps/web/` SPA + optional `apps/render/`).

## Documentation

Read [docs/README.md](docs/README.md) and its numbered living documents before designing or implementing non-trivial changes. All UI changes in `apps/web/` and `serving/` must strictly follow [docs/zh-CN/09-UI与样式规范.md](docs/zh-CN/09-UI与样式规范.md).

## Hard Constraints

- **No AI attribution** in commits or PRs (no `Co-Authored-By`, no "Generated with…").
- **Lightweight workflow**: Align on approach in chat → write failing tests first (**TDD**) → implement cleanly (DRY/YAGNI) → update the corresponding English and Chinese living docs under `docs/en/` and `docs/zh-CN/`, plus `CHANGELOG.md`, in place. Do **not** create dated `docs/specs/` or `docs/plans/` snapshot files.
- **Package boundaries**:
  - `cmd/kiosk`, `internal/cli`, and `pkg/client` must **never** import `internal/server/...`. Run `make check-boundaries` to verify.
  - `internal/server/service/` owns HTTP-agnostic business use cases; `api/`, `mcp/`, and `serving/` depend one-way on `service/` and must **not** import each other.
  - `internal/server/config/` owns runtime config, `kiosk.config.json`/env merging, and `APP_ORIGIN`/`SERVE_ORIGIN` validation.
  - `internal/server/db/` separates `migrations/` (goose SQL), `queries/` (hand-written sqlc SQL), and `sqlc/` (generated Go code — never edit manually).
  - Prefer multi-file organization inside `api/`, `auth/`, `storage/`, and `protection/` instead of creating micro-subpackages.
  - `apps/web/` communicates with `kioskd` solely via `api/openapi.yaml` endpoints and standard browser auth flows.
- **Frozen contracts**:
  - `api/openapi.yaml` uses OpenAPI `3.0.3` with unified `{"error":{"code","message"}}` error responses and preserves v1 Rust CLI compatibility paths (`/api/auth/oauth2/*`, `/api/cli/token`, `/api/v1/*`).
  - Postgres schema uses application-generated UUIDv7 (`uuid`) primary keys, `timestamptz` for all timestamps, and content addressing via `page_content` (no inline `content_html`/`legacy_html` columns).
- **Two origins & optional `apps/render/`**:
  - `APP_ORIGIN` (console + API + `/v/<id>` + `/mcp`) and `SERVE_ORIGIN` (raw `/p/<id>` serving, strict CSP, 0 cookies) are separate origins; session cookies use `__Host-` bound to `APP_ORIGIN` only.
  - Core publishing, serving, MD/HTML export, and MCP must work without `RENDER_SERVICE_URL`.
- **Versioning** ([docs/zh-CN/06-发布与版本维护.md](docs/zh-CN/06-发布与版本维护.md) / [docs/en/06-releases.md](docs/en/06-releases.md)):
  - Reserve `MAJOR` bumps for architectural or core protocol incompatibilities (breaking OpenAPI changes, irreversible DB migrations, breaking auth/config formats, or manual migration steps), batching related breaking changes together; use `MINOR` for backward-compatible features, UI redesigns, and CLI UX improvements with compatibility flags; use `PATCH` for bug fixes, security patches, and minor style/doc tweaks.

## Commands

- `make test` — Run all Go tests
- `make check-openapi` — Validate `api/openapi.yaml` contract
- `make vet` — Run `go vet ./...`
- `make check-boundaries` — Enforce CLI/SDK vs server package isolation
- `make build` — Build `bin/kioskd` and `bin/kiosk`
