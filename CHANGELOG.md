# Changelog

All notable changes to Kiosk are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/lang/zh-CN/).

## [Unreleased]

## [5.1.0] - 2026-12-04

### Added
- Read-only style guide detail modal (with copyable guidelines) and version history access for ordinary organization members.
- Organization-level member disable/re-enable (`org_members.disabled_at`, `PATCH /api/v1/orgs/{orgId}/members/{memberId}` with `disabled` flag, status badges, and confirmation modals for disabling or removing members).

### Changed
- Redesigned the Workspace Danger Zone card in `Settings -> General` with a tinted danger header and single-row right-aligned ownership transfer controls.

## [5.0.0] - 2026-12-03

### Changed
- **Breaking:** `kiosk whoami`, `kiosk orgs`, `kiosk templates`, and `kiosk template <slug>` now print formatted human-readable output by default instead of raw API JSON; pass `--json` to any of these commands for the previous JSON output in scripts.

### Added
- Built-in 4 curated Markdown starter style guides (`exec-report`, `kpi-dashboard`, `architecture-rfc`, `slide-deck`) embedded in `kioskd` for one-click import.

## [4.0.0] - 2026-12-03

### Added
- Exposed `list_templates` and `get_template` MCP tools so agents can fetch organization style guides on demand.
- Documented on-demand organization style guide discovery (`kiosk templates` and `kiosk template <slug> --raw`) in `kiosk install-skill`.
- Added an in-shell fullscreen / immersive reading toggle to the `/v/{id}` viewer header.

### Changed
- **Breaking:** Refactored organization templates from HTML fill-in shells (`{{ TITLE }}`/`{{ CONTENT }}`) to pure Markdown style guides (`promptGuidelines` required, `html` removed from template APIs and console editor). Replaced `kiosk template --html` with `kiosk template --raw`.
- Removed the Raw page link from the `/v/{id}` viewer header and `hideRawLink` from `PageViewWatermark`, defaulted `/report` links to `/v/{id}`, and marked `rawUrl` as `deprecated` in `api/openapi.yaml` while preserving response compatibility.
- Refreshed `apps/site/` with product-first copy, live npm CLI version lookup, and improved contrast for console row action menu dots.

### Security
- Hardened `SERVE_ORIGIN/p/{id}` into an embed-only rendering endpoint with `frame-ancestors <APP_ORIGIN>`, removed `/serve-auth`, redirected top-level `Sec-Fetch-Dest: document` or tokenless requests to `/v/{id}`, bound `serve-token` to `PageID` and `ViewerEmail` with a 60s TTL, enforced server-side `fullpage`/`footer` watermark injection in `ServeRaw`, and wired `IncludeViewer` into `ExportPage`.

### Fixed
- Retry CLI and Go SDK reads once if the TLS handshake ends unexpectedly with EOF.

## [3.1.0] - 2026-12-01

### Added
- Added browser OAuth authorization for remote MCP clients, with workspace selection and scoped tokens bound to `APP_ORIGIN/mcp`.

## [3.0.0] - 2026-11-30

### Added
- Added cursor pagination to `kiosk list`. Use `--cursor` with the cursor from the previous page.
- Added sign-in progress and transitions, plus an animated confirmation dialog for signing out or switching accounts during CLI authorization.

### Changed
- **Breaking:** `kiosk list` now shows a table by default. Update scripts to use `kiosk list --json` for the previous JSON format.
- Reduced the minimum password length for email sign-up and first-run admin setup from 12 to 8 characters.

## [2.2.0] - 2026-11-30

### Added
- Added per-organization CLI credential profiles: `kiosk login` now adds a profile for the selected organization instead of replacing the saved token, `kiosk use [org]` shows or switches the active organization, and a global `--org <org>` flag / `KIOSK_ORG` env var targets one organization for a single command (`KIOSK_TOKEN` still takes precedence and cannot be combined with `--org`).
- `kiosk orgs` marks each organization with `loggedIn` and `current`; `kiosk logout` accepts `--org <org>` and `--all`.
- `.kiosk/pages.json` records each page's `orgId` / `orgSlug`, and re-publishing a file updates the page in its original organization; an explicit conflicting organization requires `--new`.

### Changed
- **Breaking:** `~/.config/kiosk/config.json` now uses `{ "activeOrg", "profiles": { "<slug>": { ... } } }`; the top-level `token` / `apiBase` fields are no longer read. Run `kiosk login` again after upgrading.
- Removed the undocumented stdin server-selection fallback from `kiosk login`; use `--host` instead.

## [2.1.0] - 2026-11-30

### Added
- Added a Kiosk-styled CLI OAuth consent page (`/authorize`) with explicit single-organization selection, account switching, permission scope breakdown, and cancel (`access_denied`) handling backed by `POST /api/auth/oauth2/authorize` and organization-scoped `oidc_auth_codes` / `oidc_access_tokens`.
- Added `kiosk orgs` CLI command and `client.ListOrgs` SDK method, and enabled `BearerAuth` (`identity:read` scope) on `GET /api/v1/orgs`.

## [2.0.2] - 2026-11-30

### Added
- Added a bilingual documentation page to the website with CLI, agent setup, self-hosting, and MCP quick starts.
- Added English API, MCP, and deployment guides and linked to them from the English website.

### Changed
- Moved the server Dockerfile to the repository root for standard Docker builds and updated Docker Compose and the image release workflow.
- Made English the default for the website and repository documentation entry points. Grouped Simplified Chinese documentation under `docs/zh-CN/` and added English counterparts for all numbered guides.
- Grouped the console, static website, and optional renderer under `apps/`. Updated build and release paths to match.
- Replaced the website language toggle with a dropdown that displays the active language.
- Added the GitHub mark and repository star count to the website’s repository links.

### Security
- Hardened `SERVE_ORIGIN/p/{id}` into an embed-only rendering endpoint with `frame-ancestors <APP_ORIGIN>`, removed `/serve-auth`, redirected top-level `Sec-Fetch-Dest: document` or tokenless requests to `/v/{id}`, bound `serve-token` to `PageID` and `ViewerEmail` with a 60s TTL, enforced server-side `fullpage`/`footer` watermark injection in `ServeRaw`, and wired `IncludeViewer` into `ExportPage`.

### Fixed
- Corrected the sign-in and sign-up switch labels on the console authentication page.
- Recorded replicated `page_content` rows on the target profile during `backfill` migrations so `objectCount` / `storedBytes` reflect synced objects immediately, added automatic read fallback to enabled replicas when a source profile is disabled, updated `repoint` to switch page/version/template references without unique-constraint conflicts, and implemented verified `purge` cleanup.
- Constrained `.field`, `.select-wrap`, and `.select-trigger` width (`minmax(0, 1fr)` + `min-width: 0`) with hover `title` tooltips and automatic right-edge popover alignment so long dropdown labels never overflow or overlap inside two-column `.form-grid-2` modals, and removed English parenthetical residue from Simplified Chinese storage migration labels.
- Install the Codex skill in the project’s `.agents/skills/kiosk/` directory and preserve existing `AGENTS.md` files.
- Kept Home and Docs navigation available on both website pages, including narrow screens and local previews.
- Completed English and Simplified Chinese localization for the static website, including the page title, accessibility labels, preview text, and copy feedback.
- Use relative asset URLs so the static website can load from a subdirectory.

## [2.0.1] - 2026-11-30

### Security
- Hardened `SERVE_ORIGIN/p/{id}` into an embed-only rendering endpoint with `frame-ancestors <APP_ORIGIN>`, removed `/serve-auth`, redirected top-level `Sec-Fetch-Dest: document` or tokenless requests to `/v/{id}`, bound `serve-token` to `PageID` and `ViewerEmail` with a 60s TTL, enforced server-side `fullpage`/`footer` watermark injection in `ServeRaw`, and wired `IncludeViewer` into `ExportPage`.

### Fixed
- Tidied `go.mod` / `go.sum` module graph for multi-arch Linux container builds (`ghcr.io/du0wen/kiosk/kioskd`) and pinned `render/` Playwright version to match `mcr.microsoft.com/playwright:v1.61.1-jammy`.
- Isolated live PostgreSQL migration tests into a dedicated schema so parallel `go test -race ./...` runs never collide with E2E suites.

## [2.0.0] - 2026-11-30

### Changed
- Re-architected Kiosk into a Go-first modular monorepo (`kioskd` single-binary server + `kiosk` cross-platform Go CLI + public `pkg/client` SDK + embedded ~33 KB zero-framework TypeScript SPA + optional `render/` Playwright container), archiving the v1 Next.js + Rust codebase under `legacy/v0.1` while preserving 100% CLI & API compatibility.
- Migrated and redesigned `site/` (`kioskai.dev` static portal) and all `web/` console views, `/v/{id}` viewer header (`internal/server/serving/serving.go`), and CLI login callback (`internal/cli/login.go`) under the **Claude Editorial Warmth** specification (`docs/zh-CN/09-UI与样式规范.md`: `#FAF9F5` parchment canvas, `#F3F1EA` warm stone, `#C96442` terracotta accent, `Newsreader` + `Plus Jakarta Sans` + `JetBrains Mono`, custom `selectBox` dropdowns, pill switches, `⋯` action menus, zero ad-hoc inline `style:`, and 100% `zh`/`en` copy parity).
- Reorganized System Admin (`/admin/*`) into 4 single-responsibility tabs: `系统状态` (`/admin/overview` with overall health beacon banner and 4 three-layer traffic-light telemetry cards showing probe latency), `存储配置` (`/admin/storage` with multi-backend profile management & online Backfill/Repoint migration jobs), `内容治理` (`/admin/reports`), and `回收站` (`/admin/recycle`).
- Implemented full mobile & narrow-viewport responsive adaptation (`≤ 880px` / `≤ 640px`): sticky `.mobile-topbar` + off-canvas slide-over `.sidebar` drawer, collapsible desktop sidebar, horizontal `.table-scroll` wrappers with `document.body`-anchored floating `⋯` menus, and single-row swipeable `.segmented-tabs`.

### Added
- Added `@kioskai/cli` zero-dependency npm wrapper (`packaging/npm/cli`) with SHA-256 `checksums.txt` verification, POSIX & PowerShell release installers (`scripts/kiosk-cli-installer.sh`, `scripts/kiosk-cli-installer.ps1`), `.goreleaser.yaml`, `.github/workflows/{ci.yml,release.yml}` (including `publish-npm`), and 3-stage `deploy/Dockerfile.kioskd`.
- Added System Admin Recycle Bin & Page Restore (`GET /api/admin/pages/deleted`, `POST /api/admin/pages/{id}/restore`, `/admin/recycle`), Owner Workspace Danger Zone (ownership transfer & workspace deletion in `/settings/general`), and HTML Template Version History & Restore modal (`/settings/templates`).
- Implemented full Go CLI (`cmd/kiosk` + `internal/cli`) supporting all 12 commands (`login`, `logout`, `whoami`, `publish`, `share`, `export`, `list`, `open`, `delete`, `templates`, `template`, `install-skill`) with `~/.config/kiosk/config.json` and `.kiosk/pages.json` compatibility.
- Implemented `kioskd` core engine (`config`, `db/sqlc` on 20 UUIDv7 + `timestamptz` PostgreSQL tables, `storage` with Local/S3/R2/MinIO/Vercel Blob + AES-256-GCM credentials, `auth` with Argon2id/Session/OAuth/OIDC PKCE/RBAC, `protection`, `renderclient`, `service`, `api` frozen OpenAPI `3.0.3`, `setup`, dual-origin `serving`, and stateless `POST /mcp`).
