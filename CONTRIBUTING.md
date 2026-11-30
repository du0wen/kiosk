# Contributing to Kiosk v2

[简体中文](CONTRIBUTING.zh-CN.md)

Read the [documentation index](docs/README.md) before submitting changes.

## Local requirements

- Go 1.26 or later.
- PostgreSQL 16 or later. Start the development database with `docker compose -f deploy/docker-compose.yml up -d postgres`.
- Node.js for work on the web console or the optional renderer. The renderer uses pnpm.

## Package boundaries

1. Keep `cmd/kiosk`, `internal/cli`, and `pkg/client` independent of `internal/server/...`. Run `make check-boundaries` before submitting.
2. Put HTTP-independent business logic in `internal/server/service/`. The API, MCP, and serving packages depend on it independently.
3. The web console uses the endpoints defined in [OpenAPI](api/openapi.yaml) and standard browser sign-in flows.
4. Keep `APP_ORIGIN` and `SERVE_ORIGIN` separate. Keep core features available when the optional renderer is unconfigured.

## Development workflow

1. Agree on the approach for nontrivial changes, including contract or schema effects and how to test the change.
2. Write a failing test first, implement the smallest change that passes it, and clean up the implementation.
3. Update the [living documentation](docs/README.md) in place, including the corresponding Simplified Chinese guide. Record user-facing changes in the [changelog](CHANGELOG.md). Add significant decisions and milestones to the corresponding numbered documents.

## Checks before submitting

```sh
make test
make vet
make check-boundaries
make build
```

Use concise conventional commit messages such as `feat(db): ...` or `fix(api): ...`. Keep AI attribution and generation markers out of commits and pull requests.
