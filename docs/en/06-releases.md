# 06 - Releases and Versioning

[简体中文](../zh-CN/06-发布与版本维护.md)

Use semantic version tags (`vMAJOR.MINOR.PATCH`). Record user-facing and operational changes under **Unreleased** in the [changelog](../../CHANGELOG.md), then archive those entries under the new version when tagging a release. Track milestones in the [roadmap](08-roadmap.md). The Next.js and Rust v1 stack remains on `legacy/v0.1`. The Go stack is maintained on `main`.

## Release artifacts

- [GoReleaser](../../.goreleaser.yaml) and the [release workflow](../../.github/workflows/release.yml) build static `kioskd` and `kiosk` binaries for Linux, macOS, and Windows on amd64 and arm64. The release includes SHA-256 checksums and shell and PowerShell installers. Use `kioskd -version` and `kiosk version` to see the injected version.
- The same workflow publishes [`@kioskai/cli`](../../packaging/npm/cli/) after binary assets are available. The npm installer downloads the appropriate GitHub Release archive and verifies it against `checksums.txt`.
- The [server image](../../deploy/Dockerfile.kioskd) builds the console and Go binary in separate stages. The [renderer image](../../apps/render/Dockerfile) ships independently and can be enabled with the Compose `render` profile.
- The [official website](../../apps/site/) deploys on Cloudflare Workers or Pages. It defaults to English and remembers the selected language. Repository links fetch the star count from GitHub when available.

[Continuous integration](../../.github/workflows/ci.yml) runs the console build and tests, installer tests, package-boundary and OpenAPI checks, and end-to-end tests with PostgreSQL 16. See [deployment](04-deployment.md) and [testing](05-testing.md) for commands.

The repository preserves component boundaries so the server, web console, CLI, or renderer can move to separate repositories using `git subtree split` when collaboration needs warrant it.
