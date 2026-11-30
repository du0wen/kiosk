# `@kioskai/cli`

Official native Go command-line interface (`kiosk`) for [Kiosk](https://kioskai.dev) — publish AI-generated single-page HTML artifacts into shareable, organization-scoped URLs with strict zero-network CSP isolation.

## Install

```bash
npm install -g @kioskai/cli
```

During installation, `@kioskai/cli` downloads the prebuilt static `kiosk` binary matching your operating system (`macOS`, `Linux`, `Windows`) and CPU architecture (`x64`, `arm64`) from [GitHub Releases](https://github.com/du0wen/kiosk/releases) and verifies its SHA-256 digest against `checksums.txt`.

## Usage

```bash
kiosk login
kiosk publish ./dashboard.html
kiosk publish ./report.html --public
kiosk list
kiosk export <page-id> --format md -o report.md
```

Documentation: https://github.com/du0wen/kiosk
