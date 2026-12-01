# 08 - Roadmap

[简体中文](../zh-CN/08-路线图与任务看板.md)

Track work as **In progress**, **To do**, or **Done** here.

## In progress

No active milestone is listed. Phases 0–4 have been accepted.

## To do

- [ ] Reassess component repository splits using `git subtree split` as external collaboration grows.

## Done

### Phase 4 - Releases, containers, and console polish

- [x] Configure [GoReleaser](../../.goreleaser.yaml) for static binaries, archives, checksums, and version injection.
- [x] Add [CI](../../.github/workflows/ci.yml) and the [release workflow](../../.github/workflows/release.yml) for contract checks, PostgreSQL end-to-end tests, binary releases, and multi-architecture images.
- [x] Update the multi-stage server image and add a fallback for tests without built web assets.
- [x] Document the [UI guidelines](09-ui-guidelines.md) and ship language selection, mobile drawers, storage migration, the recycle bin, organization transfer and deletion, and template rollback.

### Phase 3 - Go CLI

- [x] Implement login, logout, whoami, publish, share, export, list, open, delete, templates, template, install-skill, and version with Cobra and the Go SDK.
- [x] Install project skills under `.agents/skills/kiosk/` for Codex and `.claude/skills/kiosk/` for Claude Code.
- [x] Store one credential profile per organization in `~/.config/kiosk/config.json` (`0600`, switched with `kiosk use`, `--org`, or `KIOSK_ORG`; `KIOSK_TOKEN` takes precedence) and record each page's organization in `.kiosk/pages.json`.
- [x] Verify loopback PKCE login over HTTP and run the PostgreSQL end-to-end CLI tests and package-boundary checks.

### Phase 2 - Standalone console

- [x] Implement a framework-free Vite and TypeScript SPA with English and Simplified Chinese and a CSS variables design system.
- [x] Cover setup, authentication, OAuth, invitations, page and version management, organization settings, system administration, and public reports.
- [x] Embed the SPA in the Go binary, support history routing, and allow an external build through `--web-dir`.

### Phase 1 - Server and SDK

- [x] Implement configuration, database access, storage, authentication, abuse protection, the renderer client, use cases, REST, setup, dual-origin serving, and stateless MCP.
- [x] Verify the Go SDK against PostgreSQL and run the frozen v1 CLI through the compatibility flow.

### Phase 0 - Contract, schema, and documentation

- [x] Establish the Go module, component boundaries, and package import checks.
- [x] Freeze and test the OpenAPI 3.0.3 contract.
- [x] Define the 20-table goose baseline and verify its lifecycle on PostgreSQL.
- [x] Establish the numbered living documents, documentation index, changelog, and contribution guide.
