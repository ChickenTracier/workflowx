# AGENTS.md — WorkflowX Project Agent Context

## Project Overview
ComfyUI workflow sharing platform: Go backend (Gin/GORM/MySQL) + Nuxt 4 frontend (Client_Desktop) + Vben Admin v5 (Admin) + ComfyUI preview frontend (frontend/ submodule).

## Active Components

### Go Backend (`Server/`)
- **Router**: `internal/router/router.go` — routes at `/api/v1/*`
- **Auth**: JWT middleware + admin-only middleware
- **LLM integration**: `internal/service/llm.go` — OpenAI Chat Completions, SSE parsing, persona files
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
- `config.yaml`: server, db, jwt, civitai, llm, altcha, security
- `llm.base_url`: OpenAI-compatible Chat Completions endpoint
- `llm.summary_persona_file`, `llm.comfygpt_persona_file`: persona files under `configurations/`
- Admin access: `UPDATE users SET role = 'admin' WHERE id = 1;`

## Recent Additions
- v0.7.3: Async AI summarization, Profile page, self-service password change, bio field, i18n, hidden workflow protection
- v0.9.0: OpenAI-compatible Chat Completions, file-based personas, Playground fixes

## Build & Run
```bash
# Backend
cd Server && go build . && ./server -config config.yaml

# Admin
cd Admin && pnpm dev

# Client
cd Client_Desktop && npm run dev
```
