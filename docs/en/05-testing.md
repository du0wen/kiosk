# 05 - Testing and Verification

[简体中文](../zh-CN/05-测试与验证.md)

Start with a failing test, implement the smallest change that passes it, and clean up the implementation.

| Command | Verification |
|---|---|
| `make test` | Go unit and contract tests |
| `make test-web` | Web console and installer tests |
| `node --test scripts/test-site-i18n.mjs` | Website language switching, navigation, and document links |
| `make build-web` | TypeScript checks and production build in `apps/web/dist/` |
| `make check-openapi` | OpenAPI 3.0.3 validation, reference integrity, operation IDs, and route coverage |
| `make check-boundaries` | CLI and SDK independence from server internals |
| `make vet` | Go static analysis |
| `make build` | Static `bin/kioskd` and `bin/kiosk` binaries |

[Migration tests](../../internal/server/db/migrations_test.go) verify the embedded SQL, its Up and Down markers, all 20 tables, and goose parsing. Set `TEST_DATABASE_URL` to run the PostgreSQL Up → Down(0) → Up cycle and verify constraints for watermarks, content hashes, and the single default storage profile.

The end-to-end SDK suite makes HTTP requests through `pkg/client`. The v1 Rust CLI compatibility check covers login, publish, share, list, export, and delete against `kioskd`.
