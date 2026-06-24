# Changelog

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
- **Favicon**: `favicon.ico` + `favicon.png` replaces "WF" NavBar text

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
