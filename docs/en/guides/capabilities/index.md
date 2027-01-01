---
title: Transfer Capabilities
description: Transfer behavior for Docker pulls and GitHub downloads in HubProxy.
---

Based on current code in `src/handlers/docker.go`, `github.go`, and `imagetar.go`.

## Docker Image Pulls

HubProxy fetches manifests and blobs via go-containerregistry, then returns them over HTTP.

| Capability | Supported | Notes |
|------------|-----------|-------|
| Manifest cache | ✅ | GET cached; digest 24h, `latest` etc. 10m |
| Token cache | ✅ | Caches upstream token responses; see Configuration reference for TTL rules |
| Multi-registry paths | ✅ | e.g. `example.com/ghcr.io/owner/image:tag` |
| containerd `ns` param | ✅ | Matches `[registries]` entries |
| Auth realm rewrite | ✅ | Upstream token → HubProxy `/token` |
| HTTP Range / in-layer resume | ❌ | Blobs always fetched fully; client `Range` ignored |
| Layer-level retry | ✅ | Docker/containerd retries failed layers |

::: info
Each layer costs at least one blob request against rate limits. No Range inside a layer, but clients may pull **different layers** in parallel.
:::

## GitHub / Hugging Face Downloads

The GitHub proxy (`proxyGitHubWithRedirect`) forwards **all client request headers** (including `Range`) upstream and passes through **status codes and response headers** (`Content-Range`, `Accept-Ranges`, etc.) before streaming the body.

| Capability | Supported | Notes |
|------------|-----------|-------|
| Streaming | ✅ | Direct `io.Copy` for normal files |
| HTTP Range / resume | ✅ | `wget -c`, `curl -C -`; 206 responses passed through |
| Multi-connection Range | ✅ | aria2-style parallel chunks (if upstream supports Range) |
| Redirects | ✅ | Followed automatically by the Go HTTP client (10 max by default); the final response is returned |
| HTML block | ✅ | `text/html` etc. → 403 |
| File size limit | ✅ | `[server].fileSize`, default 2GB |
| `.sh` / `.ps1` rewrite | ⚠️ | Full download + rewrite + chunked output; **no** Range resume |

### wget resume example

```bash
wget -c "https://example.com/https://github.com/owner/repo/releases/download/v1.0.0/large.bin"
```

Implemented in `src/handlers/github.go` (`ProxyGitHubRequest` / `proxyGitHubWithRedirect`) for request header forwarding and response pass-through.

## Offline image tar

| Capability | Supported |
|------------|-----------|
| Streaming tar | ✅ |
| One-time token (2 min) | ✅ |
| Range / resume | ❌ |
| `Cache-Control: no-store` | ✅ |

## HTTP/2 Cleartext (h2c)

With `[server].enableH2C = true` (or `ENABLE_H2C=true`), HubProxy accepts both HTTP/1.1 and cleartext HTTP/2 on the same port using the Go standard library `http.Protocols` (`HTTP1 + UnencryptedHTTP2`).

| Capability | Notes |
|------------|-------|
| h2c prior knowledge | ✅ Clients sending the HTTP/2 connection preface (`PRI * HTTP/2.0...`) negotiate HTTP/2 |
| HTTP/1.1 `Upgrade: h2c` | ❌ Not supported; requests with the Upgrade header are served as ordinary HTTP/1.1 |
| Same-port coexistence | ✅ HTTP/1.1 and h2c share the listener |
| Idle timeout | Follows `http.Server.IdleTimeout` (currently 120s) |
| Protocol settings | `MaxConcurrentStreams = 250`, `MaxReadFrameSize = 4 MiB` |

::: info
Browsers do not support cleartext h2c, and Docker / containerd plain-HTTP registry mirrors do not use it either. Realistic use cases are reverse proxies with h2c prior-knowledge upstreams (e.g. Caddy's `h2c://`) or custom HTTP/2 clients. Multiplexing does not speed up a single large download.
:::

## Related

- [Docker Mirror](/en/guides/docker-mirror/)
- [GitHub Acceleration](/en/guides/github-proxy/)
- [Offline Images](/en/guides/offline-images/)
