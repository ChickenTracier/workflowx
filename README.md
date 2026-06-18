# WF — ComfyUI Workflow Sharing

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
│   └── pkg/             # Shared utilities (app, errcode)
├── Client_Desktop/      # Nuxt 4 frontend (Vue 3 + Tailwind CSS)
│   ├── pages/           # Route pages
│   ├── components/      # Reusable Vue components
│   └── composables/     # API helpers
└── CHANGELOG.md
```

## Features

- **Workflows CRUD** — Upload, browse, search, edit, delete ComfyUI workflows
- **Auto-parse** — Detects 30+ model node types from ComfyUI JSON (GUI + API formats)
- **Civitai proxy** — Search models, view details, download files via server-side API key
- **Local cache** — SQLite cache with search index, local search fallback, download-count sorting
- **Auth** — Register, email verification (SMTP), JWT login
- **Social** — Like, star workflows; Star Civitai models; Comments
- **Settings** — Private favorites toggle
- **User navbar** — Avatar dropdown with Settings / Logout

## Quick Start

### Prerequisites

- Go 1.21+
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
```

### Frontend

```bash
cd Client_Desktop

# Set backend URL in nuxt.config.ts → runtimeConfig.public.apiBase

npm install
cp .env.example .env
npm run dev          # Development
npm run build        # Production → .output/
```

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
| `smtp` | `host:port:username:password:from` | Email verification |
| `upload` | `max_size` / `dir` / `allowed_exts` | File upload limits |

### `Client_Desktop/nuxt.config.ts`

| Key | Description |
|-----|-------------|
| `runtimeConfig.public.apiBase` | Backend API URL (e.g. `https://wfapi.example.com/api/v1`) |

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

### Models (Civitai)
| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/models/search?query=&type=&page=&limit=` | No | Search/browse Civitai models |
| GET | `/models/:id` | No | Model detail |
| GET | `/models/versions/:id` | No | Version detail |
| GET | `/models/download-url?url=` | Yes | Resolve file download URL |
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
| GET | `/workflows/:id` | No | Detail with model_refs |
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

## Database

**MySQL** — users, workflows, model_refs, comments, likes, stars, verification_codes, civitai_favorites

**SQLite** (`civitai_cache.db`) — civitai_cache (search responses), civitai_local_index (model metadata for fast local search)

Auto-migrated on startup. No manual SQL needed.

## Search Flow

- **Browse** (no query): reads local SQLite index directly (`BrowseLocal`) — sub-5ms
- **Search** (with query): runs remote Civitai API + local LIKE search in parallel via goroutines, merges results, sorts by `downloadCount DESC`
- **Cache**: search responses cached with TTL; cache write is async (non-blocking)
- **Fallback**: if Civitai fails, serves local index results

## Cross-Compile

```bash
cd Server
make build-all    # linux / darwin / windows amd64
```
