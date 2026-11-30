# 07 - Architecture Decision Records

[简体中文](../zh-CN/07-架构决策记录.md)

Add new decisions in sequence. Record the context, decision, and rationale.

| ADR | Context | Decision and rationale |
|---|---|---|
| 01 | v1 combined Next.js, a pnpm workspace, and a Rust release toolchain. | Start v2 in a Go module with explicit component boundaries. Keep v1 frozen for black-box CLI compatibility tests against `kioskd`. This keeps the Go build and static embedding straightforward. |
| 02 | OpenAPI 3.1 support varied across Go tooling. | Freeze `api/openapi.yaml` at 3.0.3, use the shared error envelope, and consolidate template operations under `/api/v1/templates/{slug}`. This keeps Go and TypeScript generators compatible and avoids ambiguous template paths. |
| 03 | v1 mixed text primary keys, timestamps without time zones, and inline HTML columns. | Define 20 tables with goose, application-generated UUIDv7 keys, `timestamptz`, and HTML addressed through `page_content`. Keep public IDs, API token hashing, and RBAC semantics while simplifying persistence. |
| 04 | Chromium dominates renderer memory usage. | Keep Node.js and Playwright as an optional Compose profile on an internal network. Core operations run on the lightweight Go stack, and renderer-backed exports return a service-unavailable response when it is unconfigured. |
| 05 | REST, MCP, and the viewer share use cases. | Put business logic in the HTTP-independent `service/` layer. Each protocol package depends on it independently to avoid cross-protocol coupling and import cycles. |
| 06 | Dated designs and plans accumulated and went stale. | Maintain numbered living documents, a roadmap, a concise ADR log, and root-level contribution and release documentation. Agree on changes in chat, test first, and update the relevant document in place. |
| 07 | The console primarily uses tables, forms, dialogs, and links. | Use Vite and TypeScript with DOM helpers and CSS variables. This keeps the embedded bundle small and maintains compile-time types from OpenAPI. |
