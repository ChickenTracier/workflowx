# Server Feature Overview

## Preview System

### Reverse Proxy `ProxyToBackend`
Relays iframe API calls to a remote ComfyUI via Go's `httputil.ReverseProxy`. Supports HTTP and WebSocket, strips `/preview` prefix, filters sensitive headers, removes `__backend` query params.

### Wrapper Page
Injects workflow JSON into the ComfyUI frontend iframe via `app.loadGraphData()`. Provides a toolbar (Run/Front/status indicator). Subscribes to `app.api` events for real-time execution state updates.

### Proxy Routing
`/preview/*filepath` wildcard handler checks for `X-Preview-Backend` header. Present → proxies to remote. Absent → mock or static files.

## Civitai Integration

- **Search proxy**: Server-side API key proxy for Civitai API
- **Download proxy**: Server-side model file downloads
- **Image proxy**: MD5-cached images with atomic writes (temp+rename)
- **SQLite cache**: Search result cache + full-text index + periodic expiry
- **Favorites**: Independent storage for favorited models

## Workflow System

- **CRUD**: Create, browse, search, edit, delete
- **Auto-parse**: Detects 30+ model node types, auto-matches Civitai models
- **Social**: Like, Star, Comment with real-time counts
- **Auth**: JWT-protected upload/edit/delete

## Authentication

- **Registration**: Email + SMTP with 6-digit verification code
- **Login**: JWT tokens, 24-hour expiry
- **ALTCHA**: Self-hosted PoW (PBKDF2/SHA-256), zero external API calls
- **Middleware**: CORS (`AllowOriginFunc`), JWT Auth, Logger, Recovery

## Configuration

- **Viper**: Hot-reloads `config.yaml` with debounce
- **Auto restart**: Server config changes trigger process replacement
- **Security redirect**: Configurable 301 for non-API routes

## Build & Deploy

- **Build**: `make build-nobin` → binary + config + preview static colocated
- **Cross-compile**: Pure Go SQLite driver, linux/darwin/windows
- **PID lock**: Single-instance protection
- **Swagger**: Optional via `make build DOCS=1`
