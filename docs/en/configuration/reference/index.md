---
title: config.toml Reference
description: Complete reference for the HubProxy configuration file.
---

Default config path is `./config.toml` in the working directory. Override with `CONFIG_PATH`. See [Environment Variables](/en/configuration/environment/) for the full env var list.

## [server]

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `host` | string | `0.0.0.0` | Listen address |
| `port` | int | `5000` | Listen port |
| `fileSize` | int | `2147483648` | Max single-file size (bytes), GitHub / Hugging Face URL proxy only |
| `enableH2C` | bool | `false` | Enable HTTP/2 Cleartext (h2c prior knowledge only; HTTP/1.1 Upgrade not supported) |
| `enableFrontend` | bool | `true` | Enable web UI (Vue SPA) |

## [rateLimit]

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `requestLimit` | int | `500` | Requests per IP per period |
| `periodHours` | float | `3.0` | Rate limit period (hours) |

IPv4 uses full addresses; IPv6 uses `/64` prefixes. Only frontend static routes (`/`, `/images`, `/search`, `/favicon.ico`, `/assets/*`) are exempt; `/ready`, API, and proxy requests all count.

::: info
Pulling one Docker image triggers multiple layer requests — each HTTP request counts against the limit.
:::

## [security]

| Key | Description |
|-----|-------------|
| `whiteList` | Rate-limit exempt IPs (CIDR supported; single IPs are auto-completed, prefer explicit `/128` for single IPv6 addresses) |
| `blackList` | Blocked IPs (403) |

::: info
`[security]` lists affect rate limiting only — they do **not** control which registries can be proxied.
:::

## [access]

| Key | Description |
|-----|-------------|
| `whiteList` | Allowed repos/images (empty = no restriction) |
| `blackList` | Blocked repos/images |
| `proxy` | Upstream proxy URL (exported via `HTTP_PROXY`/`HTTPS_PROXY`), supporting `socks5://`, `http://`, and `https://`, e.g. `socks5://user:pass@host:1080` |

Wildcards supported: `owner/*`, `*/repo-name`.

## [download]

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `maxImages` | int | `10` | Max images per batch offline download |

## [registries]

Per-registry keys:

| Key | Description |
|-----|-------------|
| `upstream` | Upstream registry host |
| `authHost` | Auth endpoint (for token request matching) |
| `authType` | Auth type label (`anonymous` / `github` / `google` / `quay`) |
| `enabled` | Enable or disable |

Defaults include `ghcr.io`, `gcr.io`, `quay.io`, `registry.k8s.io`. Docker Hub always proxies to `registry-1.docker.io` and is not configured here.

::: info
All registries currently use anonymous pulls (`authn.Anonymous`). `authType` labels the auth endpoint only — **GitHub tokens and Google service accounts are not yet implemented**, and client `Authorization` headers are not forwarded. **Private authenticated images cannot be pulled through HubProxy.**
:::

## [tokenCache]

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `enabled` | bool | `true` | Enable token/manifest cache |
| `defaultTTL` | string | `"20m"` | Default manifest cache TTL for ordinary tags |

Manifest cache TTL rules:

| Condition | TTL |
|-----------|-----|
| Digest (`sha256:...`) | 24 hours |
| `latest` / `main` / `master` / `dev` / `develop` | 10 minutes |
| Other tags | `[tokenCache].defaultTTL` |

Token cache TTL is estimated from upstream `expires_in`: 5 minutes of safety margin is subtracted and the result is used only when above 5 minutes; otherwise it falls back to 30 minutes. `[tokenCache].defaultTTL` currently applies only to manifest cache entries for ordinary tags.

## HTTP Endpoints

| Path | Description |
|------|-------------|
| `GET /ready` | Health check — returns `ready`, `version`, `uptime_sec`, etc. (**counts toward** rate limit) |
| `HEAD /ready`, `HEAD /` | For uptime monitors such as UptimeRobot — returns a status code only, no body |
| `GET /api/search?q=...` | Docker Hub image search |
| `GET /api/tags/:namespace/:name` | Image tag list |
| `GET /api/image/info?image=...` | Image metadata |
| `GET /api/image/download?mode=prepare` | Request single-image offline token |
| `GET /api/image/download?token=...` | Download single-image tar |
| `POST /api/image/batch?mode=prepare` | Request batch offline token |
| `GET /api/image/batch?token=...` | Download batch tar |
| `ANY /v2/*` | Docker Registry API v2 proxy |
| `ANY /token*` | Docker auth proxy |
| Other paths | GitHub / Hugging Face URL proxy |
