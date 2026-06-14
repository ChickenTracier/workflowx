# Changelog

## v0.1.0 — Initial Server + Client

### Server (Go / Gin / GORM / MySQL)

#### Core
- Project skeleton: Gin HTTP server, Viper config, GORM + MySQL, JWT auth, Swagger docs
- Unified response pattern (`app.Response` / `app.PageData`)
- CORS middleware, JWT auth middleware (supports `Bearer <token>` and plain token)

#### Auth
- `POST /auth/register` — Register (auto-generates 6-char alphanumeric verification code, sends via SMTP)
- `POST /auth/login` — Login with JWT access + refresh tokens
- `GET /auth/me` — Current user info
- `POST /auth/verify-email` — Verify email with code + email
- `POST /auth/verify-code` — Verify by code only (email looked up from DB)
- `POST /auth/resend-code` — Resend verification code

#### SMTP
- SMTP config (host, port, username, password, from, site_url)
- Auto-detection: port 465 → SSL direct, others → STARTTLS
- HTML email template for verification codes
- Email send failure logged, doesn't block registration
- `verification_codes` table (6-digit code, 10min expiry, one-time use)

#### Workflows
- Full CRUD: `GET/POST /workflows`, `GET/PUT/DELETE /workflows/:id`
- Auto-parses ComfyUI workflow JSON on create/update (extracts model nodes)
- Supports both GUI format (`Inputs["ckpt_name"]`) and API format (`widgets_values[0]`)
- Recognizes: Checkpoint, LoRA, VAE, ControlNet, Upscaler, CLIP, Style, Hypernetwork, etc.
- Model refs stored in `model_refs` table with Civitai search links

#### Civitai Integration
- `GET /models/search` — Proxy search with page-based (browse) and cursor-based (query) pagination
- `GET /models/:id` — Model detail
- `GET /models/versions/:id` — Version detail
- `GET /models/download/:versionId` — Download URL proxy (302 redirect or JSON)
- Configurable proxy URL and API key (Bearer auth)

#### Social
- Like / Unlike workflows (`POST/DELETE /workflows/:id/like`)
- Star / Unstar workflows (`POST/DELETE /workflows/:id/star`)
- Comments CRUD (`GET/POST /workflows/:id/comments`, `DELETE /workflows/:id/comments/:cid`)

#### Upload
- `POST /upload` — File upload (jpg/jpeg/png/webp/json, max 10MB)
- Static file serving via `/uploads`

#### Config
- `config.yaml`: server host/port/mode, MySQL DSN, JWT secret/TTL, Civitai proxy/api_key, SMTP, upload limits

#### Database (MySQL)
- `users` — email_verified, username, email, password_hash, role
- `workflows` — title, description, workflow_json, cover_url, category, tags, is_public, counters
- `model_refs` — civitai_model_id, version_id, model_name, model_type, node_id
- `comments` — nested (parent_id), per-workflow
- `likes`, `stars` — unique(user_id, workflow_id)
- `verification_codes` — email, code, type, expires_at, used

#### Build
- `Makefile` — auto-detects OS/Arch, cross-compile targets (linux/darwin/windows)
- Swagger UI at `/swagger/index.html`, host set dynamically from config
- `API.md` documentation

---

### Client (Nuxt 4 / Vue 3 / Tailwind CSS)

#### Pages
| Route | Description |
|-------|-------------|
| `/` | Redirects to `/models` |
| `/models` | Civitai model browser (page-based or cursor-based Load More) |
| `/models/:id` | Model detail — image gallery, HTML description, color codes, headings, code blocks, file list with download |
| `/workflows` | Workflow browser (page-based) |
| `/workflows/:id` | Workflow detail — JSON download, model refs with links, stats, author |
| `/upload` | Upload workflow — JSON + cover image, auto-detected model list with Civitai search/select |
| `/login` | Login with redirect support (`?redirect=`) |
| `/register` | Register → spinner → redirect to `/verify?code=<base64 email>` |
| `/verify` | Email verification (base64-decoded email, masked display, code input, auto-redirect to `/login`) |

#### Components
- `NavBar` — Models/Workflows links, search bar, Upload/Login/Register buttons
- `ModelCard` — Clickable card with image, name, type badge

#### Features
- Auth flow: Register → Verify → Login, with cookie-based token persistence
- API composable (`useAPI.ts`) — unified fetch layer, auto Header auth
- Model detail: HTML description rendering, hex color code badges, code blocks, table/heading styles
- Workflow upload: client-side JSON parsing, model type detection, Civitai search for each model
- Download buttons on model page redirect to login when unauthenticated
- File size formatting (KB/MB/GB)
- Vite `allowedHosts` configurable via `nuxt.config.ts`

#### Build
- `npm run dev` for development
- `npm run build` for production (Nitro node-server preset)
