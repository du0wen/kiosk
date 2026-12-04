# 01 - Authentication and Permissions

[简体中文](../zh-CN/01-认证与权限.md)

## Credentials

| Credential | Transport and use | Persistence |
|---|---|---|
| Browser session | `__Host-kiosk_session` cookie for the console, private viewers, and OIDC authorization. Local HTTP development uses `kiosk_session`. | `sessions.token_hash` stores the SHA-256 hash and the session references `active_organization_id`. |
| API token | `Authorization: Bearer kiosk_api_<secret>` for the CLI, SDK, and MCP. | The raw token is shown on creation. The database stores its SHA-256 hash and the first 12 hexadecimal characters of its fingerprint. |
| CLI OIDC token | Bearer token used to exchange for a persistent API token at `POST /api/cli/token`. | Short-lived and single-use. The database stores the hash and `used_at`. |

## Sign-in flows

Sign-in uses an email address and password. When public sign-up is enabled, select **Sign up** on the sign-in screen to open the registration form, which also asks for a name. Registration and first-run admin setup require a password of at least eight characters.

The console shows progress while it signs in and fades out the form before redirecting. Signing out or switching accounts on the CLI consent page opens a confirmation dialog.

Email sign-up at `POST /api/auth/sign-up` follows the `allowPublicSignup` policy. Password sign-in at `POST /api/auth/sign-in` verifies an Argon2id hash. GitHub, Google, and enterprise OIDC use `GET /api/auth/oauth/{provider}/start` and its callback, with accounts linked through `user_identities(provider, provider_subject)`.

The CLI keeps the v1 Rust CLI authorization-code and PKCE flow. It starts a loopback listener and opens `GET /api/auth/oauth2/authorize` with `client_id=kiosk-cli`, a loopback redirect, and an `S256` challenge. After browser sign-in, `kioskd` redirects to the `/authorize` consent page, where the user selects a single organization to authorize, reviews the requested scopes, and approves or denies via `POST /api/auth/oauth2/authorize`. Approval returns a short-lived authorization code bound to the selected organization to the loopback listener (denial returns `error=access_denied`). The CLI exchanges the code at `POST /api/auth/oauth2/token` using its verifier, then calls `POST /api/cli/token` for the organization-scoped API token saved in `~/.config/kiosk/config.json`.

### CLI organization profiles

Every API token is bound to exactly one organization, so the CLI stores one profile per organization in `~/.config/kiosk/config.json` (mode `0600`), keyed by organization slug:

```json
{
  "activeOrg": "acme",
  "profiles": {
    "acme": { "token": "kiosk_api_…", "apiBase": "https://app.kioskai.dev/api/v1", "orgId": "…", "orgSlug": "acme", "orgName": "Acme", "email": "alice@acme.com" }
  }
}
```

- `kiosk login` adds or refreshes the profile for the organization chosen on the consent page and makes it active. Profiles for other organizations are kept.
- `kiosk use [org]` shows or switches the active organization. `org` can be a slug, name, or ID.
- `--org <org>` (on any command) or `KIOSK_ORG` selects a profile for one command without changing the active organization.
- `kiosk orgs` lists every organization the user belongs to in a table (`*` marks the active organization and `STATUS` shows `logged in` / `not logged in`); pass `--json` for machine-readable output.
- `kiosk logout` removes the active profile; `--org <org>` removes a specific one and `--all` removes every profile.
- Token precedence: `KIOSK_TOKEN` > `--org` > `KIOSK_ORG` > `activeOrg`. Combining `KIOSK_TOKEN` with `--org` is an error.

`kiosk list` displays page IDs, titles, visibility, and links for the selected workspace. Use `kiosk list --json` for the previous JSON format in scripts. To fetch the next page, pass the displayed cursor to `kiosk list --cursor "<cursor>"`. Scripts can combine `--cursor` with `--json` and stop when `nextCursor` is `null`. Similarly, `kiosk whoami`, `kiosk templates`, and `kiosk template <slug>` print human-readable output by default and accept `--json` for scripts (`kiosk template <slug> --raw` prints only the Markdown guidelines).

`.kiosk/pages.json` records the `orgId` and `orgSlug` for each published file. Re-running `kiosk publish` on that file updates the page in its original organization, using that organization's profile even if another organization is active. If `--org`, `KIOSK_ORG`, or `KIOSK_TOKEN` points at a different organization, the command fails; add `--new` to create a separate page there.

## MCP browser authorization

OAuth-capable MCP clients can connect to `APP_ORIGIN/mcp` and open Kiosk in the browser. Sign in, select one workspace, and approve the requested scopes. The resulting token is valid for 24 hours and only for that MCP resource and workspace. Reconnect through the browser after it expires. You can revoke the token in Workspace Settings → API Tokens. Existing workspace API tokens still work as Bearer credentials for MCP.

## Token scopes and roles

| Scope | Access |
|---|---|
| `identity:read` | Read `/api/v1/me` and list user organizations via `GET /api/v1/orgs` |
| `pages:read` | Read and list pages and organization templates |
| `pages:write` | Publish, update, rename, delete, and change visibility |
| `pages:export` | Export Markdown, HTML, PDF, PNG, and JPEG |

Owners have full organization permissions, including transfer and deletion. Admins manage settings, branding, security, templates (style guides), membership (invite, role changes, disable/re-enable, removal), and all pages. Members can publish and manage their own pages, view style guide details and version history read-only, with exports governed by `org_settings.allow_member_export`. Disabling a member (`org_members.disabled_at`) immediately revokes their session, API token, and MCP access to that organization while preserving their published pages; admins or owners can re-enable them at any time. System administrators, matched by the configured `adminEmails`, can use `/api/admin/*` to manage readiness, signup policy, moderation, storage, and migrations.
