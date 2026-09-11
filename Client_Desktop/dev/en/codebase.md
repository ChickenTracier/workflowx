# Codebase

## Backend `Server/`

| Directory | Purpose |
|-----------|---------|
| `cmd/server/` | Entry point |
| `internal/handler/` | HTTP handlers |
| `internal/middleware/` | CORS + JWT |
| `internal/model/` | GORM models |
| `internal/repository/` | DB operations |
| `internal/router/` | Route definitions |
| `internal/service/` | Business logic |
| `preview/static/` | ComfyUI frontend build |
| `preview/object_info.json` | Node type cache |

## Nuxt Frontend `Client_Desktop/`

| Directory | Purpose |
|-----------|---------|
| `pages/` | Route pages |
| `components/` | Vue components |
| `composables/` | API helpers |
| `locales/` | i18n (en.ts / zh.ts) |
| `docs/` | Vitepress docs |
| `server/routes/` | Nitro server handlers |

## ComfyUI Submodule `frontend/`

| File | Purpose |
|------|---------|
| `src/scripts/api.ts` | fetchApi + axios interceptors |
| `src/base/previewMode.ts` | Preview mode detection |
| `src/index.html` | Fetch interceptor |

## Key Files

| Function | File |
|----------|------|
| Reverse proxy | `Server/internal/handler/preview.go:ProxyToBackend` |
| Wrapper injection | `Server/internal/handler/preview.go:PreviewWorkflow` |
| Mode routing | `frontend/src/scripts/api.ts:fetchApi/apiURL` |
| Connect UI | `Client_Desktop/components/WorkflowPreview.vue` |
