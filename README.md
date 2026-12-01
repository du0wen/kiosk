# Kiosk

> **Self-contained HTML sharing and publishing platform for AI coding assistants (Claude Code, Codex, Cursor).**
> Publish AI-generated single-page HTML artifacts into shareable, access-controlled URLs backed by a single Go binary, strict double-origin zero-network CSP isolation, organization multi-tenancy, and native MCP.

[![Website](https://img.shields.io/badge/Website-kioskai.dev-c96442)](https://kioskai.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8)](go.mod)
[![OpenAPI](https://img.shields.io/badge/OpenAPI-3.0.3-6BA539)](api/openapi.yaml)
[![MCP](https://img.shields.io/badge/MCP-Streamable%20HTTP-2e6f40)](docs/en/03-api-and-mcp.md)

---

## Why Kiosk?

AI coding assistants generate rich, interactive single-page HTML artifacts (dashboards, reports, prototypes, mini-tools), yet sharing them safely across a team is painful:
- Artifacts trapped in local chats cannot be shared via clean URLs or updated in place.
- Hosting arbitrary AI-generated HTML on your primary domain introduces **XSS**, **session theft**, and **data exfiltration** risks.
- Heavy multi-service Node/Next.js stacks add unnecessary operational and memory overhead for self-hosting.

**Kiosk v2 solves this with a calm, Go-first architecture:**
- **Double-Origin Isolation & Zero-Network CSP:** Console sessions (`__Host-` cookies) live exclusively on `APP_ORIGIN`, while user HTML renders on an isolated `SERVE_ORIGIN` inside sandboxed iframes with `default-src 'none'; connect-src 'none'; form-action 'none'`.
- **Single-Binary Go Server (`kioskd`):** Embeds a ~33 KB zero-framework TypeScript SPA (`apps/web/`) and SQL migrations into one static binary (`< 40 MB` idle RSS).
- **Native Go CLI (`kiosk`) & Go SDK (`pkg/client`):** Cross-platform static binaries (`macOS`, `Linux`, `Windows`) with loopback OIDC PKCE login, per-organization credential profiles (`kiosk use`, `--org`), same-URL updates, and template lookup.
- **Stateless MCP & Frozen OpenAPI `3.0.3`:** Direct `POST /mcp` integration for Claude Desktop, Claude Code, Cursor, and Codex using scoped `kiosk_api_*` tokens.
- **Multi-Backend Storage & Admin Governance:** Online configuration and live migration across Local Disk, S3, Cloudflare R2, MinIO, and Vercel Blob (AES-256-GCM encrypted credentials), versioned org HTML templates, diagonal viewer watermarks, and a cross-workspace soft-delete Recycle Bin.
- **Optional Air-Gapped Renderer (`apps/render/`):** Markdown and HTML exports work natively in Go with zero external runtime; enable the isolated Playwright container profile only when pixel-accurate PDF/PNG/JPEG rendering is needed.

---

## Security Architecture

```text
User / AI Agent
      │
      ├───────────────────────┬────────────────────────┐
      ▼                       ▼                        ▼
[Go CLI / MCP]         [Embedded Web SPA]       [Direct Serving]
      │                       │                        │
      ▼                       ▼                        │
┌───────────────────────────────────────┐              │
│ APP_ORIGIN (e.g. app.kioskai.dev)     │              │
│ - Single Go binary (kioskd)           │              │
│ - OIDC / OAuth / Argon2id + RBAC      │              │
│ - OpenAPI 3.0.3 REST & POST /mcp      │              │
│ - PostgreSQL + Local / S3 / R2 / Blob │              │
└───────────────────────────────────────┘              │
      │                                                │
      ▼ (Branded Viewer /v/{id})                       ▼
┌──────────────────────────────────────────────────────────────┐
│ SERVE_ORIGIN (isolated domain)                               │
│ - Sandboxed iframe (/p/{id})                                 │
│ - Zero Cookies, Zero Persistent Storage, Stateless           │
│ - Strict CSP: default-src 'none'; connect-src 'none'         │
│ - Short-Lived HMAC Token Gate for Org-Private Pages          │
└──────────────────────────────────────────────────────────────┘
```

---

## Quick Start

### 1. Install `kiosk` CLI

```bash
# npm (macOS, Linux, Windows — downloads prebuilt static Go binary + verifies SHA-256)
npm install -g @kioskai/cli

# macOS / Linux (POSIX shell installer)
curl --proto '=https' --tlsv1.2 -LsSf https://github.com/du0wen/kiosk/releases/latest/download/kiosk-cli-installer.sh | sh

# Windows (PowerShell installer)
powershell -ExecutionPolicy ByPass -c "irm https://github.com/du0wen/kiosk/releases/latest/download/kiosk-cli-installer.ps1 | iex"

# Go toolchain
go install github.com/du0wen/kiosk/cmd/kiosk@latest
```

### 2. Login & Publish

```bash
# Authenticate via browser (OIDC PKCE loopback) or API token
kiosk login

# Publish an HTML file (organization-private by default; updates same URL on re-run)
kiosk publish ./dashboard.html

# Publish publicly
kiosk publish ./report.html --public

# Work with several organizations: log in once per org, then switch or target one
kiosk login            # repeat and pick another workspace to add it
kiosk use acme         # switch the active organization
kiosk publish ./q4.html --org beta

# Export as Markdown, HTML, PDF, or PNG
kiosk export <page-id> --format md -o report.md
```

### 3. Set up an agent to use the CLI

After signing in, run `kiosk install-skill` from the project where the agent works. Use `--claude` to install the Claude Code skill at `.claude/skills/kiosk/SKILL.md` or `--codex` to install the Codex skill at `.agents/skills/kiosk/SKILL.md`. With no flags, the command sets up both. Start a new agent session in the same project and ask it to publish an HTML file to Kiosk.

### 4. Connect via MCP

Add `https://app.kioskai.dev/mcp` as a remote MCP server in a client that supports OAuth. When prompted, sign in from your browser, choose one workspace, and approve the requested permissions.

For clients that use a manually configured token, create an API token in the target workspace and add it as a Bearer header:

```json
{
  "mcpServers": {
    "kiosk": {
      "type": "http",
      "url": "https://app.kioskai.dev/mcp",
      "headers": {
        "Authorization": "Bearer kiosk_api_..."
      }
    }
  }
}
```

---

## Self-Hosting

```bash
git clone https://github.com/du0wen/kiosk.git
cd kiosk/deploy
cp .env.example .env
# Edit APP_ORIGIN, SERVE_ORIGIN, POSTGRES_PASSWORD, and MASTER_KEY in .env
docker compose up -d

# Optional: enable air-gapped PDF/PNG/JPEG Playwright renderer
docker compose --profile render up -d
```

Visit `${APP_ORIGIN}/setup` on first launch to initialize your administrator account, default workspace, and storage backend.

---

## Repository Layout

- [`api/openapi.yaml`](api/openapi.yaml) — Frozen OpenAPI `3.0.3` REST contract
- [`cmd/kioskd/`](cmd/kioskd) — Single-binary server entrypoint (embeds `apps/web/dist` and SQL migrations)
- [`cmd/kiosk/`](cmd/kiosk) — Cross-platform Go CLI entrypoint
- [`pkg/client/`](pkg/client) — Public Go HTTP SDK (zero `internal/server` dependencies)
- [`internal/server/`](internal/server) — Modular server implementation (`config`, `db`, `storage`, `auth`, `protection`, `service`, `api`, `mcp`, `serving`)
- [`internal/cli/`](internal/cli) — CLI commands & local state management
- [`apps/web/`](apps/web) — Zero-framework TypeScript SPA (Claude Editorial Warmth design system)
- [`apps/render/`](apps/render) — Optional air-gapped Playwright Chromium microservice
- [`packaging/npm/cli/`](packaging/npm/cli) & [`scripts/`](scripts) — `@kioskai/cli` npm wrapper and shell/PowerShell installers
- [`apps/site/`](apps/site) — Static landing portal (`kioskai.dev`)
- [`Dockerfile`](Dockerfile) — Multi-stage `kioskd` image build
- [`deploy/`](deploy) — Docker Compose and its environment template

## Development & Verification

```bash
make check-boundaries   # Verify strict CLI/SDK vs server package isolation
make check-openapi      # Validate api/openapi.yaml contract
make test-web           # Run SPA & installer unit tests
make test               # Run Go unit & PostgreSQL E2E tests
make build              # Build web SPA + bin/kioskd + bin/kiosk
```

Documentation: [`docs/README.md`](docs/README.md) · [简体中文文档](docs/zh-CN/README.md) · [`CHANGELOG.md`](CHANGELOG.md) · [`CONTRIBUTING.md`](CONTRIBUTING.md) · [`SECURITY.md`](SECURITY.md)
