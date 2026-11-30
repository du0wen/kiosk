# Configuration and Deployment

[简体中文](../zh-CN/04-配置与部署运维.md)

## Configuration precedence

`kioskd` reads configuration in this order, from highest to lowest priority.

1. Command-line flags such as `-addr`, `--web-dir`, and `--config`.
2. Environment variables such as `DATABASE_URL`, `APP_ORIGIN`, and `SERVE_ORIGIN`.
3. `kiosk.config.json`, written by the setup wizard. On a read-only filesystem, setup provides environment variable exports instead.

| Variable | Required | Purpose |
|---|---|---|
| `DATABASE_URL` | Yes, may be empty before setup | PostgreSQL 16+ connection string |
| `APP_ORIGIN` | Yes | Console and API origin, such as `http://localhost:58671` |
| `SERVE_ORIGIN` | Yes | Origin for serving raw HTML. Production requires HTTPS with separate registrable domains for the two origins. |
| `STORAGE_LOCAL_DIR` | No | Default local storage directory. Keep it separate from the directory containing `kiosk.config.json`. |
| `REDIS_URL` | No | Shared storage for rate limiting and abuse prevention. Kiosk uses in-process rate limiting when Redis is unconfigured. |
| `RENDER_SERVICE_URL` | No | Optional Playwright renderer URL. PDF, PNG, and JPEG exports require the renderer. |
| `RENDER_SHARED_SECRET` | With render | Shared secret sent by `kioskd` in the `x-render-secret` header. |

## Docker image

Build the server image from the repository root with `docker build -t kiosk-server .`. The root [Dockerfile](../../Dockerfile) includes the web console.

## Docker Compose

Copy [deploy/.env.example](../../deploy/.env.example) to `deploy/.env` and set `APP_ORIGIN`, `SERVE_ORIGIN`, `POSTGRES_PASSWORD`, and `MASTER_KEY`. Run the following from the repository root to start `kioskd`, PostgreSQL, and Redis using [the Compose file](../../deploy/docker-compose.yml).

```sh
docker compose -f deploy/docker-compose.yml up -d
```

To enable PDF and image exports, set a random secret of at least 32 bytes and enable the `render` profile. The renderer runs on the internal `kiosk-render-airgap` network.

```sh
RENDER_SHARED_SECRET='replace-with-a-random-secret' \
RENDER_SERVICE_URL=http://render:4000 \
docker compose -f deploy/docker-compose.yml --profile render up -d
```

To serve a custom console build, start the server with `kioskd --web-dir /path/to/dist`.

## Static website on Cloudflare

The static website and Wrangler configuration are in [apps/site](../../apps/site). Set the project root directory to `apps/site` for Git-based deployments. The bilingual documentation page is in `apps/site/docs.html` and shares the website language preference. Assets use relative URLs. When hosting the site under a subpath, use a trailing slash, for example `/kiosk/`.
