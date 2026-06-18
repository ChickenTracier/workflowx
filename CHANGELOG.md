# Changelog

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
