# AGENTS.md — WorkflowX Project Agent Context

## Project Overview
ComfyUI workflow sharing platform: Go backend (Gin/GORM/MySQL) + Nuxt 4 frontend (Client_Desktop) + Vben Admin v5 (Admin) + ComfyUI preview frontend (frontend/ submodule).

## Active Components

### Go Backend (`Server/`)
- **Router**: `internal/router/router.go` — routes at `/api/v1/*`
- **Auth**: JWT middleware + admin-only middleware
- **AstrBot integration**: `internal/service/astrbot.go` — SSE chat parsing, config/persona list
- **Admin**: `internal/handler/admin.go` — user/workflow/model management, async AI summarization
- **DB**: MySQL primary + SQLite Civitai cache; GORM AutoMigrate

### Nuxt Frontend (`Client_Desktop/`)
- Vue 3 + Tailwind CSS + i18n (zh/en)
- ALTCHA v3 CAPTCHA, VitePress docs

### Vben Admin (`Admin/`)
- Monorepo: `apps/web-antd/` — our admin SPA
- Ant Design Vue + Tailwind + i18n
- Profile tabs, async polling for AI summaries

## Key Config
- `config.yaml`: server, db, jwt, civitai, astrbot, altcha, security
- `astrbot.base_url`: AstrBot HTTP API (default port 6185)
- `astrbot.username`: identity for chat sessions
- Admin access: `UPDATE users SET role = 'admin' WHERE id = 1;`

## Recent Additions
- v0.7.3: Async AI summarization, Profile page, self-service password change, bio field, i18n, hidden workflow protection
- v0.7.2: Admin panel, AstrBot chat integration, model blocking, config-driven persona

## Build & Run
```bash
# Backend
cd Server && go build . && ./server -config config.yaml

# Admin
cd Admin && pnpm dev

# Client
cd Client_Desktop && npm run dev
```
