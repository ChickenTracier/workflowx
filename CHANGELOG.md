# Changelog

## Unreleased — Model-aware ComfyGPT

### ComfyGPT

- Added an online Civitai model catalog with local caching, AI summaries, popularity ranking, and optional summary embeddings
- Added native Chat Completions tool calls for model/LoRA search, model details, installed-model listing, and filename resolution; providers without tool support fall back to prompt retrieval
- Proposals can now declare missing models with download links. They remain reviewable but cannot be applied until the files are installed
- Added server-side conversation history with list, open, rename, delete, and continuation support; local drafts remain a cache
- Streaming now emits reasoning/thinking and tool-call events; reasoning and tool traces are saved for history
- History messages render Markdown and structured tool cards; old stringified tool payloads remain readable
- Historical proposals are restored when reopening a conversation; generated workflows can be loaded into the canvas, while stale edit proposals require regeneration
- Tool traces now render as readable cards with raw payloads collapsed; missing-model warnings no longer block applying a proposal
- Playground can download missing models into ComfyUI and automatically replace the corresponding graph values once a download completes
- Missing models installed as `<file_id>-<name>` are now recognized and automatically rewritten in Playground and workflow previews
- ComfyGPT no longer requires using only locally installed models: models declared in `missing_models` bypass validation, and path/case/extension mismatches are tolerated
- Conversation titles and history truncation now respects UTF-8 boundaries, fixing MySQL 1366 errors for Chinese and other non-ASCII messages
- Embedded Playground/Preview no longer opens the first-run template browser or nudge

### Upgrade Notes

- AutoMigrate creates `model_catalog`, `model_embeddings`, `conversations`, and `conversation_messages`
- Model summaries generated on demand are stored in the catalog; existing Admin summaries remain compatible
- Search tools call Civitai and may be rate-limited; cached/local results are used when possible
- Tool calling is optional at runtime; if the selected Chat Completions provider rejects tools, the request automatically retries without them

## v0.9.0 — OpenAI Chat Completions & Playground Fixes

### Breaking Changes

- Removed the AstrBot integration. `astrbot.*` is no longer read; configure `llm.*` instead.
- Removed `/admin/astrbot/*` and the Admin Profile/Persona selectors. ComfyGPT and model summaries now use file-based personas.
- The ComfyGPT settings API now exposes only `enabled`. Existing `comfygpt_settings` columns are left intact for compatibility but are no longer used.

### AI / ComfyGPT

- Added an OpenAI-compatible Chat Completions client for `POST /v1/chat/completions`, with streaming, non-streaming fallback, cancellation, and bounded error bodies.
- ComfyGPT and model summaries share `llm.*`; `llm.api_key` can be overridden with `LLM_API_KEY`.
- Added `configurations/persona.md` for model summaries and `configurations/comfygpt.md` for Playground. Paths are resolved relative to `config.yaml`.
- ComfyGPT now sends conversation history as messages instead of using AstrBot sessions; graph validation, repair retries, busy limits, and draft isolation are preserved.
- Admin model summaries use the configured persona and generate Chinese and English output through separate requests.
- Admin `/comfygpt` shows the configured model and configuration status. Status checks no longer call the embedding API during page load.

### Playground

- Replaced the hard-coded API origin with `NUXT_PUBLIC_API_BASE`. HTTPS pages must use an HTTPS API origin.
- `graphRevision` now uses a deterministic fallback when `crypto.subtle` is unavailable in an insecure context such as HTTP LAN.
- Client request and draft IDs now fall back when `crypto.randomUUID` is unavailable.
- Fixed WebSocket reconnect races: old `onclose`/`onerror` callbacks can no longer clear or close a newer socket.
- Snapshot failures no longer block connecting or switching the preview backend.
- Registered the iframe ready listener before mount to avoid losing an early ready event.
- `/system_stats` returns `system.argv: []`, preventing the preview frontend from throwing on `argv.includes`.
- The workflow detail page keeps its read-only `?preview=1` mode; Playground keeps `?mode=playground`.

### Upgrade Notes

- Remove `astrbot.*` and add `llm.*`; restart the server after editing config or persona files.
- Chat requires a Chat Completions-compatible endpoint. The Responses API is not implemented.
- Set `NUXT_PUBLIC_API_BASE` for Client builds. Use an HTTPS API for HTTPS deployments; use an HTTP origin for HTTP LAN deployments.
- Rebuild `frontend/dist` and replace `Server/preview/static`, keeping `preview/object_info.json` and `preview/minimal`.
- `Server/config.yaml`, `Server/preview/static`, and local `.env` files are not committed.

## v0.8.0 — ComfyUI Playground, ComfyGPT & Preview Upgrade

### Playground

- Added `/playground`, reusing the ComfyUI editor with Direct/Proxy connections, GUI/API JSON import/export, and handoff to the existing upload page for publishing
- Local drafts are isolated by authenticated identity and store the title, workflow, conversation, and backend connection details; drafts can be created, switched, and deleted
- A failed draft read blocks writes so corrupted storage is never overwritten
- Draft loads are serialized and stale responses are ignored, so rapid switching cannot restore an older graph
- Entering Playground with an already-connected ComfyUI initializes the iframe with that backend instead of starting offline

### ComfyGPT

- Added user-facing ComfyGPT chat with generate, edit, explain, and diagnose actions, SSE streaming, and cancellation
- Graph changes are proposed as `add_node`, `remove_node`, `set_widget`, `connect`, and `disconnect` operations, bound to the draft and a SHA-256 revision, and rolled back as one transaction on failure
- `set_widget` on a connected input now requires an explicit disconnect; backend and editor validation agree
- ComfyGPT sessions are isolated by user, draft, and conversation, expire after 30 minutes idle, and limit active requests and sessions
- Added Admin `/comfygpt` for binding an AstrBot profile/persona, previewing prompts, checking service status, and running an isolated streaming test

### Embedding

- Embedding now uses an OpenAI-compatible cloud `/v1/embeddings` API with `embedding_api_key` or the `COMFYGPT_EMBEDDING_API_KEY` override
- Removed `embedding_format`, Ollama, and local CPU embedding paths; AstrBot handles chat only
- Kept the catalog vector cache, batched requests, cosine Top-K retrieval, and core node supplementation

### Preview / ComfyUI frontend

- Updated the customized ComfyUI frontend to **1.57.0** while preserving the legacy `?preview=1` mode and missing-model bridge
- Added Playground mode and retained Direct-mode module mapping so a second ComfyUI app is not loaded
- Proxy mode now forwards WebSocket and media URLs with `__backend`; the `/preview/` document entry is never proxied to ComfyUI
- Fixed iframe backend synchronization, result-media 404s, and unreachable Proxy WebSockets

### Fixes

- Workflow updates no longer delete and rebuild model references, so submitting unchanged GUI JSON preserves exact model/version/file bindings
- Banned accounts can no longer log in, and existing JWTs cannot access protected endpoints
- AI widget edits on connected inputs no longer report success while the executable graph stays unchanged
- Rapid draft switching no longer lets an older load overwrite the current draft
- Proxy result images/videos and realtime execution state work again

### Upgrade Notes

- Add `comfygpt.*` configuration; `embedding_format` is removed in favor of `embedding_base_url`, `embedding_model`, `embedding_api_key`, and `embedding_timeout`
- The AstrBot API key needs at least the `chat`, `config`, and `persona` scopes; ComfyGPT uses a dedicated profile/persona session
- Replace the entire `Server/preview/static` directory with the fresh `frontend/dist`, while keeping `Server/preview/object_info.json` and `preview/minimal`
- `Server/preview/static` and `object_info.json` are ignored by Git and must be uploaded separately
- Go AutoMigrate creates the `comfygpt_settings` table on startup
- Set `server.mode: release` in production
- This release only prevents further model-binding loss during updates; incorrect historical `model_refs` are not repaired automatically

## v0.7.6 — Client Experience & Backend Fixes

- **Reliable AstrBot errors**: the Go service now reports HTTP 200 JSON error responses instead of silently treating them as empty SSE output
- **Safe summary regeneration**: regenerating an existing model summary preserves its database ID and resets its status to pending so background results are saved correctly
- **Direct browse search**: the shared header search now filters the active model or workflow browser with debounced URL-backed queries instead of opening a command palette
- **Numbered pagination**: model and workflow browsers use Nuxt UI pagination with 20 items per page, including cursor-backed model search pages
- **Graceful image failures**: failed card images are replaced with a localized image-error state instead of the browser's broken-image rendering
- **Localized model types**: model cards translate Civitai model types and provide keyboard-accessible tooltips with the English name and a concise explanation
- **Unified appearance menu**: theme mode, persistent primary color presets, and language selection now live in one Appearance popover; the duplicate language control was removed from account settings

## v0.7.5 — Nuxt UI SaaS Redesign

- **Official Nuxt UI foundation**: migrated Client Desktop to Nuxt UI 4.11, Tailwind CSS 4, and the minimum compatible Nuxt 4.1 release
- **Responsive SaaS shell**: added a compact product header, mobile navigation, account menu, documentation links, and a shared footer
- **Global command search**: models and workflows can be searched together from a keyboard-accessible command palette with debounced, stale-safe API requests
- **Complete color modes**: light, dark, and system themes now use Nuxt UI semantic colors throughout the client
- **Full client redesign**: model/workflow discovery and details, authentication, upload, settings, profiles, AI summaries, comments, and workflow preview now share responsive Nuxt UI patterns
- **Unified notifications**: retained server-error translation, error codes, and URL redaction while replacing the custom toast renderer with Nuxt UI notifications
- **Safer workflow descriptions**: user-authored workflow descriptions are rendered as text instead of unsanitized HTML
- **Strict Nuxt checks**: added the standard Nuxt 4 TypeScript project references and a reproducible `npm run typecheck` command

## v0.7.4 — Reactive Localization & Safe AI Summaries

- **SSR-safe locale state**: locale now uses request-scoped Nuxt state with cookie persistence, `Accept-Language` fallback, and one-time `localStorage` migration
- **Global account preference**: authenticated users' `preferred_language` is applied during the shared user bootstrap instead of only after opening Settings
- **Reliable language saves**: failed preference updates roll back the local locale and show an error instead of leaving client and server state inconsistent
- **Reactive metadata**: model, workflow, settings, and profile page titles now update immediately when the language changes
- **Localized AI sections**: `AI Summary`, `Tag`, and `Related Links` headings switch languages at the Markdown-token level without modifying code blocks or ordinary content
- **Safe summary rendering**: AI Markdown and original Civitai descriptions are sanitized with DOMPurify before `v-html`
- **Route-safe model summaries**: model details and summaries reload when a reused route changes model ID, preventing stale content
- **ALTCHA localization**: login and registration widgets load English and Simplified Chinese packs and follow the active locale through the `language` attribute
- **UI translation cleanup**: preview controls/errors, workflow search titles, upload node labels, language save errors, and AI/original toggle labels are localized
- **Runtime import fix**: all `useLocale` consumers use explicit imports, avoiding production SSR failures when Nuxt omits the composable auto-import

## v0.7.3 — Async Summarization, Profile, i18n

- **Async AI summarization**: POST returns 202 immediately with pending status; background goroutine processes Chat calls; frontend polls every 3s; Ant Design notification on completion
- **Status tracking**: `model_summaries.status` field (pending/processing/completed/failed); generating indicator in list; failed state handling
- **Profile page**: Vben profile tabs hooked to Go backend: basic info (username/bio/language), security (email verification with resend/verify), password change (old/new/confirm → `PATCH /auth/password`)
- **Self-service password change**: `PATCH /auth/password` endpoint (bcrypt verify old → hash new)
- **Bio field**: `POST /auth/profile` now supports `bio` form field
- **Admin i18n**: ~70 keys each in zh-CN/en-US for all admin views (dashboard/users/workflows/models/profile); Vben language switcher auto-applies
- **Hidden workflow/model protection**: `GET /workflows/:id` returns 404 for hidden workflows (owner can still access); `GET /models/:id` returns 404 for blocked models; public listings exclude hidden workflows
- **Session-aware translation**: English summary now translates zh output within the same AstrBot session (AI sees context)
- **Model summary dark mode**: `bg-card`/`text-card-foreground`/`dark:prose-invert` for Markdown readability

## v0.7.2 — Admin Panel & AstrBot Integration

### API Changes
- **AstrBot chat rewrite**: switched from OpenAI-format `{messages:[{role,content}]}` to AstrBot-native SSE format `{username, message, config_id, config_name, enable_streaming}`, with `type: "plain"` event parsing
- **Config-driven persona**: removed `persona <Descriptor>` workaround; `config_id` + `config_name` passed directly in chat body; persona per config handled by AstrBot
- **Config list proxy**: `GET /api/v1/admin/astrbot/configs` → AstrBot `GET /api/v1/config-profiles` → returns `[{id, name, path}]`
- **Public AI summary API**: `GET /api/v1/models/:id/summary` (no auth), returns `{summary_text, summary_text_en}`

### Admin Panel

- **Admin panel**: Vue Vben Admin v5 (Ant Design Vue) at `Admin/`, with JWT auth + role check (`role=admin`)
- **User management**: admin list/delete/ban/unban users, edit username, reset password
- **Workflow management**: admin list (incl. private)/delete/hide workflows, hidden workflows excluded from public listing
- **Model management**: admin block/unblock CivitAI models (filtered from search), AI summarization via AstrBot
- **AstrBot integration**: config-backed (`username`, `config_id`, `config_name`), persona switch via `persona <Descriptor>` chat command, SSE-parsed bilingual summarization (zh/en), Markdown output rendered with `marked`
- **Public AI summary API**: `GET /api/v1/models/:id/summary` — no auth required, returns `{summary_text, summary_text_en}`
- **DB migration**: new `model_blocks` and `model_summaries` tables; `users.is_banned` / `workflows.is_hidden` columns
- **ALTCHA on admin login**: same Nuxt-client flow, dark-themed widget centered above Remember Me

## v0.7.1 — Documentation

- **VitePress docs**: user-facing docs at `/docs` and developer docs at `/dev`, both bilingual (zh-CN / en)
- **Two-instance architecture**: independent VitePress configurations with `locales` i18n and language switcher
- **Integrated deployment**: docs built on `build:before` hook, copied into `.output/public/`, served from same Nitro server with SPA fallback handler
- **Cross-linking**: navbar links between user docs and developer docs via `SITE_URL` env variable
- **`@types/node`** added for IDE support in VitePress configs

## v0.7.0 — Remote ComfyUI Backend Connection, Preview Enhancements

### Remote ComfyUI Backend Connection
- **URL input + Proxy/Direct selector** in `WorkflowPreview.vue`: connect preview to any remote ComfyUI backend
- **Proxy mode**: all API calls routed through Go server (`X-Preview-Backend` header), no CORS needed
- **Direct mode**: browser connects directly to ComfyUI, requires `--enable-cors-header` on backend
- **Go reverse proxy** (`preview.go` `ProxyToBackend`): `httputil.ReverseProxy` with header/query stripping, WebSocket support
- **`/preview/*` wildcard** changed to `r.Any` (supports all HTTP methods + WebSocket upgrade)
- **`__backend` URL param** passed through iframe src to avoid race conditions with `window.parent`/`sessionStorage`
- **Hybrid routing** (`api.ts`): `fetchApi` + `apiURL` + axios interceptor + fetch interceptor all aware of connection mode

### Preview Toolbar & Run Buttons
- **Wrapper page toolbar**: Run (▶) / Queue Front (▶▶) buttons, status dot, `#tstatus` live execution state
- **`app.api` event listeners**: `execution_start`/`executing`/`progress`/`execution_success`/`execution_error` → real-time toolbar updates
- **`queuePrompt` async handling**: `.then`/`.catch` with 15s timeout, error visibility
- **`ProxyToBackend` server-side log**: `[proxy] POST /prompt → <backend>`

### Preview QoL
- **Chinese i18n** for all new UI strings: connect/disconnect/proxy/direct/warnings
- **Zoom popup mode**: 90vw×90vh centered popup with backdrop blur, no iframe reload on toggle
- **Preview Graph button moved** to top-left of cover image, no full-image dark overlay
- **Direct mode warning popup**: HTTPS+non-local → glassmorphism popup with Cancel/OK
- **Proxy mode warning popup**: same style, warns about real-time status
- **Duplicate buttons removed**: minimize (redundant with zoom), wrapper page Disconnect (duplicate)
- **English locale fix**: `likes`/`favorites`/`views` were incorrectly in Chinese

### Hybrid Architecture — Local Direct vs Remote Proxy
- **`isDirectMode()` / `getPreviewBackend()`** in `previewMode.ts`: URL param-based mode detection
- **axios request/response interceptors**: auto-inject `X-Preview-Backend` for Proxy, mock errors for pure preview
- **`sessionStorage` cleanup**: disconnected/refresh clears stale backend values

### Server Fixes
- **Proxy header cleanup**: `Add` → `Set`, skip `content-type`/`host`/`x-preview-backend`, strip `__backend` from forwarded query
- **`inject()` condition relaxed**: only requires `w.app` + `loadGraphData`, not `_nodes`

## v0.6.5 — Workflow Preview, ComfyUI Frontend Embedding

### Server

#### Workflow Preview
- **ComfyUI frontend embedded** as iframe in workflow detail page: full node-graph rendering (LiteGraph), read-only
- **Preview static files**: served from `Server/preview/static/` via unified wildcard handler at `/preview/*`
- **Workflow injection**: wrapper page at `/api/v1/preview/workflow?data=<b64>` decodes & embeds workflow JSON, injected via `app.loadGraphData()` after iframe ready
- **`/object_info` endpoint**: serves cached ComfyUI node definitions (1.2MB JSON) for node type rendering
- **API stubs**: `/system_stats`, `/api/experiments`, `/api/queue`, `/api/history`, `/preview/api/object_info`, `/preview/api/userdata`
- **`/preview/user.css`**: returns empty CSS (silences 404 from ComfyUI legacy `<link>`)

#### Build & Deployment
- **Makefile `build-nobin`**: compiles binary to `Server/server` alongside `config.yaml` + `preview/`
- **Path resolution**: `os.Executable()` replaces `configPath` → `filepath.Abs()` for preview dir lookup
- **Run-time log**: `[preview] serving static from: <path>` on startup

#### Fixes
- **CORS**: `AllowOrigins: ["*"]` → `AllowOriginFunc: func(origin string) bool { return true }` — resolves Chrome `*` + `credentials` incompatibility
- **Comment listing**: moved from `authed` group to public `api` group (read without login)
- **NoRoute**: `path[:5]` panic fixed with `strings.HasPrefix`; API paths (`/api/*`, `/internal/*`, `/ws`) return JSON 404 instead of 301 redirect

### Client

#### Workflow Preview Component
- **`WorkflowPreview.vue`**: iframe embedding with CSS zoom toggle (⛶ button) — same iframe, no reload; minimise button (−) in expanded mode
- **`WorkflowPreview.vue`**: base64-encodes workflow JSON → `apiBase + /preview/workflow?data=<b64>`

#### ComfyUI Frontend Customisation

Built from source at `frontend/` (Comfy-Org/ComfyUI_frontend v1.47.3). Key modifications:

| File | Modification |
|------|-------------|
| `src/scripts/api.ts` | `isPreviewMode()` helper + 14 mock guards across all API methods (`fetchApi`, `getExtensions`, `getSettings`, `getSystemStats`, `getUserConfig`, `getUserData`, `getGlobalSubgraphs`, `getGlobalSubgraphData`, `getCustomNodesI18n`, `getWorkflowTemplates`, `getSetting`, `storeSettings`, `storeSetting`, `getCoreWorkflowTemplates`, `getModelFolders`, `getFuseOptions`) |
| `src/index.html` | Fetch interceptor: mocks all unknown GET/POST requests to `{}` or `[]`; passes through `/object_info`, `/preview/api/object_info`, `/api/v1/preview` |
| `src/components/graph/GraphCanvas.vue` | Preview mode hides: Sidebar, WorkflowTabs, Topbar (actionbar), Bottom Panel, Right Panel, Graph Canvas Menu; Minimap shown (`isPreview \|\| ...`) |
| `src/components/LiteGraphCanvasSplitterOverlay.vue` | Preview mode hides sidebar panel |
| `src/views/GraphView.vue` | Preview mode hides `MenuHamburger` |
| `src/scripts/app.ts` | `loadGraphData()` skips missing model/media scans (`actualSkipScans || isPreviewMode()`) |
| `src/platform/workflow/persistence/composables/useWorkflowPersistenceV2.ts` | `initializeWorkflow()` returns immediately (no graph load, no tutorial, no template dialog) |
| `src/platform/workflow/persistence/composables/useWorkflowAutoSave.ts` | `scheduleAutoSave()` returns immediately |
| `src/platform/workflow/persistence/stores/workflowDraftStoreV2.ts` | `saveDraft()` returns `true` silently |
| `src/main.ts` | Clears `Comfy.Workflow.*` localStorage keys on preview startup |
| `src/base/previewMode.ts` | Shared `isPreviewMode()` utility (`?preview=1` URL param) |

#### Fixes
- **`.filter` / `.map` errors**: `fetchApi()` mock now returns `[]` for `userdata`/`subgraphs` routes; `getModelFolders()` adds preview guard; missing model scan skipped
- **Template dialog**: suppressed by skipping `loadDefaultWorkflow()` tutorial/first-run logic
- **`failed to save workflow draft`**: silenced by returning `true` from `saveDraft()`

## v0.6.1 — Security: 404 Redirect, PID Lock, Error Code Display

### Server

#### Security
- **`security.redirect_enabled` + `redirect_url`**: all unmatched routes → 301 redirect to target URL
- **PID lock**: `server.pid` prevents duplicate process; `processExists()` stale PID detection (Linux signal 0)
- **Self-restart**: `auto_restart: true` → `exec.Command` fork new process; `false` → `os.Exit(0)`

#### Error Message Sanitization
- **Civitai errors masked**: `civitai request failed` / `upstream returned` / `fetch image failed` → user sees `Internal error`
- **Server error translation**: 25+ server messages mapped via `serverErrors` locale table

### Client
- **`useToast.error(msg, code?)`**: displays `translated message [code]` (e.g. `凭据无效 [40100]`)
- **`useAPI.ts`**: `onResponseError` extracts `{code, message}` from server JSON — no more raw `[POST] [URL] 401`

## v0.6.0 — ALTCHA, Toast System, Image Proxy Security

### Server

#### ALTCHA (Turnstile Replacement)
- **Turnstile removed**: Cloudflare Turnstile completely replaced with self-hosted ALTCHA v3
- `config/config.go`: `AltchaConfig{Enabled, HMACSecret, Cost}` replaces TurnstileConfig
- `service/altcha.go` — `CreateChallenge()` + `VerifySolution()` using `altcha-lib-go/v2` (PBKDF2/SHA-256, base64 payload)
- `handler/auth.go` — `checkAltcha` validates ALTCHA payload on login/register; `AltchaStatus` + `AltchaChallenge` endpoints
- `GET /auth/altcha-status` / `GET /auth/altcha-challenge`
- **Zero external API calls** — pure local HMAC verification, no Cloudflare dependency

#### Image Proxy Security
- `uuid`+`fileid` params, internal URL reconstruction; old `?url=` cache-only mode

#### Build
- **Swagger**: `make build DOCS=1` via `-tags noswagger` build constraint; `go run` swag

### Client

#### ALTCHA Widget
- `npm install altcha` — v3 via `import 'altcha'`, checkbox + dark `business` theme
- `nuxt.config.ts`: `compilerOptions.isCustomElement`

#### Toast System
- `composables/useToast.ts` — global top-right notifications, green ✓/red ✗, URL sanitization, 5s auto-dismiss
- 12 pages converted from inline error to toast

#### UI
- **Favicon**: `favicon.ico` + `favicon.png` replaces "WorkflowX" NavBar text

## v0.5.5 — Config Reload, User Profiles, i18n, Bug Fixes

### Server

#### Features
- **Config hot reload**: `config/watcher.go` — fsnotify watches `config.yaml`, auto-reloads Civitai proxy/TTL/API key and ImageHandler proxy without restart (debounced 300ms)
- **Config toggles**: `enable_proxy`, `enable_cache`, `enable_image_cache` — can turn off cache/proxy without clearing config values
- **User profiles**: `GET /users/:id`, `GET /users/:id/workflows`, `GET /users/:id/favorites`
- **Profile update**: `POST /auth/profile` — change username + avatar upload (multipart)
- **Avatar storage**: `upload.avatar_dir` config (default `./Avatars`), served via `/avatars`
- **i18n**: `User.preferred_language` field; `PATCH /auth/settings` accepts `preferred_language`

#### Counter & Logic Fixes
- **Counters**: `like_count`, `star_count` now increment on like/star and decrement on unlike/unstar (was always 0)
- **Comment count**: increments on create/decrement on delete (was always 0)
- **View count**: increments on `GET /workflows/:id` (was never incremented)
- **Negative guard**: all counter decrements use `GREATEST(count + delta, 0)` — can never go negative
- **Unlike/Unstar**: check `Exists()` before deleting and decrementing to prevent counter drift
- **Comment delete**: returns `RowsAffected`, only decrements if a row was actually deleted (prevents TOCTOU double-decrement)
- **Optional auth**: `GET /workflows/:id` now uses `OptionalAuth` middleware — extracts user ID from token if present so `is_liked`/`is_starred` are returned correctly for authenticated users
- **Favorites in profile**: `GET /users/:id/favorites` now also returns Civitai model favorites (from `civitai_favorites` table), not just starred workflows
- **Favorite pagination**: total now reflects actual DB count, not just current page slice
- **Soft-delete guard**: `ListByUser` excludes soft-deleted workflows from star results

#### Bug Fixes (20 total)
- **Data race on `http.Client.Transport`** — `image.go`: added `sync.RWMutex` protection for hot-reload Transport swap; old transport `CloseIdleConnections()` called before discard
- **Missing 308 redirect** — `resolveRedirect` now uses range checks (≥500/≥400/≥300) instead of hardcoded status list
- **Image cache corruption** — writes to temp file then `os.Rename` (atomic); write failures remove temp file
- **marshalTruncated** — no longer silently discards `json.Marshal` errors; logs and returns empty string
- **Cache data race** — `CacheService.ttl` now uses `sync/atomic.Int64`
- **Config watcher** — now triggers on `Write`, `Create`, and `Rename` events (vim/nano safe); debounced at 300ms
- **Periodic cache cleanup** — `StartCleanupJob` deletes expired `civitai_cache` rows every hour
- `url.Parse` errors no longer silently discarded in `ResolveDownloadURL` / `GetDownloadURL`
- Misleading variable name fixed (`ginMode` → direct condition)

### Client

#### Features
- **Profile page** (`pages/users/[id].vue`): avatar, username, email, created workflows grid, favorites grid
- **Settings page**: username change, avatar upload with preview, language switcher (English / 中文)
- **i18n framework**: `composables/useLocale.ts` — reactive locale, `t(key)`, `setLocale`, localStorage + browser fallback
- **Language packs**: `locales/en.ts` + `locales/zh.ts` — ~90 keys covering all UI text + error messages
- **Image proxy**: `composables/useImageProxy.ts` — routes Civitai image URLs through server cache
- **Workflow cards**: show `cover_url` image when no Civitai image available
- **NavBar dropdown**: username links to `/users/:id` profile; Settings link
- **Star → 收藏**: all "Star/Stars" labels changed to "收藏/Favorites" in UI

#### Fixes
- **SSR crash**: `useLocale.initLocale()` guards `navigator` access with try/catch and `import.meta.client`
- **ModelCard crash**: `typeof url === 'string'` guard prevents `TypeError` when image URL is an object
- **Avatar URLs**: all 3 avatar render points use consistent server-base URL construction with case-insensitive `/avatars/` normalization
- **Workflow detail**: Models section moved to right sidebar below stats; View badge removed
- **Counter UI**: optimistic like/star/comment count updates in client reflect the now-working server counters

## v0.4.0 — Image Proxy & Cache

### Server
- `GET /api/v1/images/civitai?url=` — proxy Civitai images through server, auto-cache to disk
- Config: `civitai.image_cache_dir` (default `./civitai_images`) — cached image storage
- Cache key: MD5 of URL, preserves file extension, serves with `Cache-Control: max-age=86400`
- Automatic directory creation on startup

### Client
- `composables/useImageProxy.ts` — `proxyUrl(url)` routes Civitai image URLs through server proxy
- Applied to: `ModelCard.vue`, `models/[id].vue`, `workflows/[id].vue` (model refs), `upload.vue` (search results)

## v0.3.0 — Social Features, User Settings, UI Polish

### Server

#### User Settings
- `User` model: added `PrivateFavorites` field (`model/user.go`)
- `PATCH /auth/settings` — update user settings (private_favorites)
- `UserResponse` now includes `private_favorites` field

#### Civitai Model Favorites
- `CivitaiFavorite` model: `civitai_favorites` table (user_id + civitai_model_id unique index)
- `POST /models/:id/star` — star a Civitai model
- `DELETE /models/:id/star` — unstar a Civitai model
- `GET /models/:id/starred` — check if model is starred

#### Fixes
- JWT: single `time.Now()` for IssuedAt/ExpiresAt prevents clock divergence
- JWT: 30s leeway tolerance on `ParseToken`
- JWT errors: `ErrorTokenExpired (40101)` vs `ErrorTokenInvalid (40102)` properly differentiated
- `CivitaiModelFile` struct: added missing `DownloadURL` field (fixes all files sharing one download link)

### Client

#### Workflow Detail Page (`pages/workflows/[id].vue`)
- Like/unlike toggle button (clickable, shows ❤/🤍 state)
- Star/unstar toggle button (clickable, ★/☆)
- Comments section: post new comment, list with pagination, delete own comments
- Login redirect for unauthenticated like/star/comment actions
- Model refs already link to `/models/:id` for each detected model

#### NavBar (`components/NavBar.vue`)
- Avatar icon replacing username text (image or initial fallback)
- Dropdown menu: Settings link + Logout button
- Click-outside to close dropdown

#### Settings Page (`pages/settings.vue`)
- User profile display (avatar, username, email)
- Private Favorites toggle (switch widget, calls PATCH /auth/settings)

#### Model Detail Page (`pages/models/[id].vue`)
- ★ Star button to favorite Civitai models
- Calls POST/DELETE /models/:id/star, fetches current state via GET /models/:id/starred

#### API Composable (`composables/useAPI.ts`)
- Added `del()` and `patch()` utility methods
- Added `updateSettings()`, `getComments()`, `createComment()`, `deleteComment()`
- Added `starModel()`, `unstarModel()`, `isModelStarred()`

---

## v0.2.0 — Civitai Cache, Local Search, File Downloads

### Server

#### Civitai Cache + Local Index
- SQLite cache DB (`civitai_cache.db`) using pure-Go `glebarez/sqlite` (no CGO, cross-compiles)
- `civitai_cache` table — full JSON response cache with MD5 key, TTL, hit counter
- `civitai_local_index` table — stripped model metadata (name, type, description 500 chars, image, download count)
- Cache TTL configurable via `civitai.cache_ttl` (default 1h)
- Browsing (no query) auto-indexes all returned models
- **Local search fallback**: when Civitai `?query=` returns empty or errors, searches local index by name/description `LIKE`
- Search results always merge remote + local, deduped by model_id, sorted by `downloadCount` DESC
- Cache key uses sorted params → MD5 hash

#### Download
- `GET /models/download/:id?fileId=` — file-specific download
- `GET /models/download-url?url=<file.downloadUrl>` — pass raw Civitai file download URL (handles `?type=VAE&format=SafeTensor`)
- `ResolveDownloadURL()` — accepts full download URL, follows Civitai redirect to delivery worker
- Each file's own `downloadUrl` from Civitai API used directly

#### Parser
- Workflow parser now supports 30 node types (Checkpoint, LoRA, VAE, ControlNet, CLIP, DualCLIP, UNET, IPAdapter, PhotoMaker, InstantID, etc.)
- Both GUI format (`Inputs["ckpt_name"]`) and API format (`widgets_values[0]`)
- Auto-strips `.safetensors` suffix from model names

#### Fixes
- MySQL DSN `loc=Asia/Shanghai` → URL-encoded
- `config.yaml` path auto-detection with `-config` flag
- Swagger `@Router` paths made relative to `@BasePath` (fixes double `/api/v1` prefix)
- Swagger host set dynamically from config
- Download returns proper JSON API response (not 302)
- `ResendCode` handler returns 500 fix
- SMTP TLS/STARTTLS auto-detection by port
- `AuthMiddleware` accepts both `Bearer <token>` and bare token
- `VerifyEmail` now actually marks `email_verified = true`
- Download button errors include actual URL + response body
- **JWT token validation**: added 30s leeway, single `time.Now()` for IssuedAt/ExpiresAt (prevents clock skew rejection)
- **JWT error codes**: `ParseToken` failures now return distinct `40102 invalid token` vs `40101 token expired` (was all "token expired")
- **CivitaiModelFile**: added missing `downloadUrl` field — fixes all files in a version sharing one download link

---

### Client

#### Routing
- `pages/models/` → `index.vue` + `[id].vue` (fixed route conflict with `models.vue`)
- `pages/workflows/` → `index.vue` + `[id].vue`

#### NavBar
- Left: WF / Models / Workflows links
- Center: search input (routes to `/models?search=` or `/workflows?search=`)
- Right: Upload (purple) / username / Logout / Login / Register

#### Model Detail Page
- Description moved below image gallery
- Blue links, hex color code badges (`#FF0000` → colored block)
- Code block `<pre>` / `<code>` styling, `h1-h3` headings, `strong/em/ul/ol/li`
- `Download Latest Version` button removed
- File list: each file has own Download button with `file.id` → `downloadUrl`
- Unauthenticated → file Download button shows purple/gray `Download` → hover to `Login` → redirects with return URL

#### Upload Page
- Drag-drop / browse for JSON + cover image
- Client-side JSON parsing → auto-detects models with type tags
- Each detected model has search input → Civitai search results with type, size, download count
- `Login to Download` → redirects to login with return URL

#### ModelCard
- No HTML rendering (plain text, strip tags, 300 char truncation)
- Download count badge (`↓995K`)
- Whole card clickable → detail link

#### Auth
- Register → spinner → redirect to `/verify?code=<base64 email>` (email in URL is base64-encoded)
- `/verify` independent page: base64-decoded email, masked (`t***e@example.com`), manual code input
- Direct `/verify` access shows email input field
- Verify success → auto-redirect to `/login`
- Login supports `?redirect=` for return-after-auth

#### Fixes
- `useCookie` / `useRuntimeConfig` moved into `useAPI()` for Nuxt composable context
- File size display: correct KB/MB/GB thresholds and labels

---

### Database
- Added `verification_codes` table
- Added `email_verified` to `users` table
- Added `civitai_cache` (SQLite, separate file)
- Added `civitai_local_index` (SQLite)
- Migration SQL updated (MySQL + verification_codes + email_verified)
