# WorkflowX — ComfyUI Workflow Sharing

A full-stack website for sharing ComfyUI workflows with Civitai model integration.

## Architecture

```
wf/
├── Server/              # Go backend (Gin + GORM + MySQL)
│   ├── cmd/server/      # Entry point
│   ├── internal/
│   │   ├── config/      # Viper config
│   │   ├── dto/         # Request/response types
│   │   ├── handler/     # HTTP handlers
│   │   ├── middleware/   # Auth, CORS
│   │   ├── model/       # GORM models
│   │   ├── repository/  # Database queries
│   │   ├── router/      # Route definitions
│   │   └── service/     # Business logic, parser, Civitai proxy
│   ├── pkg/             # Shared utilities (app, errcode)
│   ├── preview/
│   │   ├── static/      # ComfyUI frontend build output
│   │   └── object_info.json
│   └── Makefile
├── Client_Desktop/      # Nuxt 4 frontend (Vue 3 + Tailwind CSS)
│   ├── pages/           # Route pages
│   ├── components/      # Reusable Vue components
│   └── composables/     # API helpers
├── frontend/            # ComfyUI frontend source (TypeScript/Vue 3)
│   └── src/             # Modified for preview mode @ [b11a517](https://gitea.jlj1102.com.cn/jlj1102/ComfyUI_preview_frontend/commit/b11a5173ce6ff32672145c206c84e58eeeb91da5)
└── CHANGELOG.md
```

## Features

- **Workflows CRUD** — Upload, browse, search, edit, delete ComfyUI workflows
- **Auto-parse** — Detects 30+ model node types from ComfyUI JSON (GUI + API formats)
- **Civitai proxy** — Search models, view details, download files via server-side API key
- **Image proxy & cache** — Server-side image caching with MD5 key, temp+rename atomic writes
- **Local cache** — SQLite cache with search index, local search fallback, download-count sorting; periodic expiry cleanup
- **Auth** — Register, email verification (SMTP), JWT login
- **Social** — Like, star/favorite workflows; Star Civitai models; Comments with count tracking
- **User profiles** — Avatar, bio, created workflows, favorited items (workflow + model)
- **Settings** — Private favorites toggle, username change, avatar upload, language switcher
- **i18n** — English / 中文 bilingual support with ~90 translation keys
- **ALTCHA** — Self-hosted PoW CAPTCHA (PBKDF2/SHA-256), zero external API calls, replaces Cloudflare Turnstile
- **Toast notifications** — Global top-right toast system with error codes (e.g. `token expired[40101]`)
- **Config hot reload** — Edit `config.yaml` without restarting server (debounced, vim/nano safe)
- **Cross-compile** — Pure Go SQLite driver, Makefile builds linux/darwin/windows
- **Swagger** — Optional API docs, `make build DOCS=1` to include
- **Workflow preview** — Live ComfyUI node-graph rendering embedded in workflow detail page (read-only LiteGraph canvas, no backend required)
- **Remote backend connection** — Connect preview to any ComfyUI backend (Proxy via Go server or Direct with CORS), real-time execution status, Run/QueueFront buttons
- **Hybrid preview popup** — Zoom to 90vw×90vh centered overlay with backdrop blur, no iframe reload
- **Documentation** — VitePress docs at `/docs` (user-facing) and `/dev` (developer), bilingual with navbar cross-linking
- **Admin panel** — Vue Vben Admin v5 standalone SPA, user/workflow/model management, OpenAI-compatible AI bilingual summarization
- **Security redirect** — Configurable 301 redirect for unmatched routes (`security.redirect_enabled`)

## Quick Start

### Prerequisites

- Go 1.26.3+
- Node.js 18+
- MySQL 8.0+

### Backend

```bash
cd Server

# Create config
cp config.yaml.example config.yaml
# Edit config.yaml with your MySQL, SMTP, Civitai API key

# Build & run
go build -o bin/server ./cmd/server/
./bin/server -config config.yaml
# or: make build && make run
# with Swagger docs: make build DOCS=1
```

### Frontend

```bash
cd Client_Desktop

# Set NUXT_PUBLIC_API_BASE in .env → runtimeConfig.public.apiBase

npm install
cp .env.example .env
npm run dev          # Development
npm run build        # Production → .output/
```

### Documentation

```bash
cd Client_Desktop
npm run docs:dev          # User docs (hot-reload)
npm run docs:dev:dev      # Developer docs (hot-reload)
npm run build:docs        # Build both docs for production
npm run build:all         # Docs + Nuxt production build
```
Docs served alongside the app at `/docs` (user-facing) and `/dev` (developer), built-in bilingual i18n.

### Admin Panel

```bash
cd Admin
pnpm install
pnpm dev          # → http://localhost:5666
pnpm build:antd   # Production build
```

Requires `config.yaml` → `llm.*` for AI summarization; first admin user via `UPDATE users SET role = 'admin' WHERE id = 1`.

### Production

```bash
# Backend
cd Server && make build-linux
./bin/server-linux-amd64 -config config.yaml

# Frontend
cd Client_Desktop && npm run build
node .output/server/index.mjs
# → http://localhost:3000
```

## Configuration

### Comfy Playground and ComfyGPT

- User editor: `/playground`. Supports local drafts, GUI/API JSON import/export, publishing through the upload form, and the existing Direct/Proxy ComfyUI connection.
- Admin: `/comfygpt`. Enable ComfyGPT and check the configured Chat Completions model. The test button uses a separate conversation.
- Chat uses an OpenAI-compatible `POST /v1/chat/completions` endpoint configured under `llm.*`. `llm.api_key` can be overridden with `LLM_API_KEY`.
- Personas are files: `Server/configurations/persona.md` for model summaries and `Server/configurations/comfygpt.md` for Playground. Paths are relative to `config.yaml`.
- Embedding uses an OpenAI-compatible cloud API. Set `comfygpt.embedding_base_url`, `embedding_model`, and `embedding_api_key` in `Server/config.yaml`; `COMFYGPT_EMBEDDING_API_KEY` overrides the key. No local model runtime or Ollama service is used.
- Embedding uses `/v1/embeddings` when the base URL is a host or ends in `/v1`; a base URL already ending in `/v1/embeddings` is used as-is.
- ComfyGPT can call model tools backed by Civitai search, local model summaries, popularity ranking, and installed-model matching. Unsupported providers automatically fall back to prompt retrieval.
- Missing models remain visible in proposals with download links, but Apply is blocked until the files are installed.
- Conversations, reasoning traces, tool calls, and proposals are stored server-side in `conversations` and `conversation_messages`; local drafts remain a cache.
- Go AutoMigrate creates `comfygpt_settings`, `model_catalog`, `model_embeddings`, `conversations`, and `conversation_messages`. User chat requires JWT; settings, status and test endpoints require admin privileges.
- Graph edits are revision- and draft-bound, validated, applied as one undoable transaction, and rolled back on failure. Generated workflows are editable proposals rather than automatic execution.
- Build the customized frontend and replace `Server/preview/static` with the entire fresh `frontend/dist` directory. The customized editor now uses frontend **1.57.0**. Local ComfyUI source was updated to **0.39.0**, with its pinned frontend package **1.53.10**; local runtime execution is left to the user.

Checks:

```powershell
# Go: mocked Chat Completions/embedding, graph validation, stream cancellation, module identity
go test ./...
# Client: isolated draft persistence, IDs, and streaming decoder
node --experimental-strip-types --test tests/playground.test.ts tests/ids.test.ts
# Customized frontend: bridge, graph transactions, and internal routing
pnpm test:unit src/base/previewBridge.test.ts src/platform/playground/graph.test.ts src/scripts/api.folderPaths.test.ts src/platform/missingModel/composables/useMissingModelInteractions.test.ts
```

### `Server/config.yaml`

| Section | Key | Description |
|---------|-----|-------------|
| `server` | `port` | Listen port (default 8080) |
| `server` | `mode` | `debug` / `release` |
| `db` | `host:port:user:password:dbname` | MySQL connection |
| `jwt` | `secret` | HMAC-SHA256 signing key |
| `jwt` | `access_ttl` | Access token lifetime (e.g. `24h`) |
| `civitai` | `api_key` | Civitai API key (Bearer auth) |
| `civitai` | `cache_ttl` | Search cache TTL (e.g. `1h`) |
| `civitai` | `image_cache_dir` | Proxy image cache directory (default `./civitai_images`) |
| `civitai` | `enable_proxy` | Use proxy for Civitai API + images |
| `civitai` | `enable_cache` | Enable search result caching |
| `civitai` | `enable_image_cache` | Enable image disk caching |
| `upload` | `avatar_dir` | User avatar storage (default `./Avatars`) |
| `altcha` | `enabled` / `hmac_secret` / `cost` | ALTCHA PoW CAPTCHA (self-hosted, zero external API) |
| `smtp` | `host:port:username:password:from` | Email verification |
| `upload` | `max_size` / `dir` / `allowed_exts` | File upload limits |

### `Client_Desktop/nuxt.config.ts`

| Key | Description |
|-----|-------------|
| `NUXT_PUBLIC_API_BASE` | Backend API URL (e.g. `https://wfapi.example.com/api/v1`); HTTPS pages must use HTTPS |

## API Endpoints

### Auth
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/auth/register` | No | Register (sends verification email) |
| POST | `/auth/login` | No | Login → JWT access + refresh |
| GET | `/auth/me` | Yes | Current user info |
| POST | `/auth/verify-email` | No | Verify with code + email |
| POST | `/auth/resend-code` | No | Resend verification code |
| PATCH | `/auth/settings` | Yes | Update private_favorites |
| POST | `/auth/profile` | Yes | Update username / avatar |

### Users
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/users/:id` | No | User profile |
| GET | `/users/:id/workflows` | No | User's workflows |
| GET | `/users/:id/favorites` | No | User's favorites |

### Models (Civitai)
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/models/search?query=&type=&page=&limit=` | No | Search/browse Civitai models |
| GET | `/models/:id` | No | Model detail |
| GET | `/models/versions/:id` | No | Version detail |
| POST | `/models/download-manifest` | Yes | Resolve an exact Civitai artifact manifest |
| POST | `/models/:id/star` | Yes | Star model |
| DELETE | `/models/:id/star` | Yes | Unstar model |
| GET | `/models/:id/starred` | Yes | Check if starred |

### Images
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/images/civitai?url=` | No | Proxy & cache Civitai images |

### Workflows
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/workflows?search=&category=&page=&page_size=` | No | List public workflows |
| GET | `/workflows/:id` | Opt | Detail with model_refs, is_liked/is_starred if token present |
| POST | `/workflows` | Yes | Create workflow |
| PUT | `/workflows/:id` | Yes | Update (owner) |
| DELETE | `/workflows/:id` | Yes | Delete (owner) |
| POST | `/workflows/:id/like` | Yes | Like |
| DELETE | `/workflows/:id/like` | Yes | Unlike |
| POST | `/workflows/:id/star` | Yes | Star |
| DELETE | `/workflows/:id/star` | Yes | Unstar |
| GET | `/workflows/:id/comments` | No | List comments |
| POST | `/workflows/:id/comments` | Yes | Add comment |
| DELETE | `/workflows/:id/comments/:cid` | Yes | Delete comment |

### Upload
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/upload` | Yes | Upload image/JSON (multipart) |

### Preview
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/preview/workflow?data=<b64>` | No | Workflow preview wrapper page (base64-encoded JSON) |

## Workflow Preview

The workflow preview embeds a read-only ComfyUI frontend (LiteGraph canvas) inside an iframe, showing the node graph for any uploaded workflow.

### How it works

```
User clicks "Preview Graph" on workflow detail page
  → WorkflowPreview.vue base64-encodes workflow JSON
  → GET /api/v1/preview/workflow?data=<b64>
  → Go wrapper page loads /preview/?preview=1 in iframe
  → ComfyUI frontend boots with preview mode enabled:
     • WebSocket disabled (no execution)
     • All API calls mocked client-side
     • UI stripped (no sidebar, tabs, actionbar)
     • localStorage persistence blocked
  → Wrapper injects workflow via app.loadGraphData()
  → Nodes render with full ComfyUI styling (ports, widgets, colors)
```

### Prerequisites

The ComfyUI frontend must be built and deployed alongside the server.
Front-end modifications tracked at [frontend @ b11a517](https://gitea.jlj1102.com.cn/jlj1102/ComfyUI_preview_frontend/commit/b11a5173ce6ff32672145c206c84e58eeeb91da5).

```bash
cd frontend
pnpm install
pnpm build
rm -rf ../Server/preview/static
cp -r dist ../Server/preview/static

cd ../Server
cp config.yaml.example config.yaml  # if not already done
make build-nobin  # outputs to Server/server
./server -config config.yaml
```

The server logs `[preview] serving static from: <path>` on startup confirming the preview directory.

 |

## Database

**MySQL** — users, workflows, model_refs, comments, likes, stars, verification_codes, civitai_favorites

**SQLite** (`civitai_cache.db`) — civitai_cache (search responses), civitai_local_index (model metadata for fast local search)

Auto-migrated on startup. No manual SQL needed.

## Search Flow

- **Browse** (no query): reads local SQLite index directly (`BrowseLocal`) — sub-5ms
- **Search** (with query): runs remote Civitai API + local LIKE search in parallel via goroutines, merges results, sorts by `downloadCount DESC`
- **Cache**: search responses cached with TTL; cache write is async (non-blocking)
- **Fallback**: if Civitai fails, serves local index results

## Config Hot Reload

Edit `config.yaml` on a running server — changes to `civitai` section (proxy, API key, TTL, toggles) take effect immediately via fsnotify. No restart needed.

## Cross-Compile

```bash
cd Server
make build-all    # linux / darwin / windows amd64
```
