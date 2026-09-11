# WorkflowX — 项目拓扑分析

> 版本: v0.7.3 | 最后更新: 2026-07-10
> 用途: 供 Agent 多轮迭代分析，快速理解项目全貌

---

## 1. 项目概述

**WorkflowX** 是一个 ComfyUI 工作流分享平台，分 4 个主要组件：

| 组件 | 技术栈 | 定位 |
|------|--------|------|
| `Server/` | Go + Gin + GORM + MySQL | 后端 API 服务 |
| `Client_Desktop/` | Nuxt 4 + Vue 3 + Tailwind | 用户端 SPA |
| `Admin/` | Vben Admin v5 + Ant Design Vue + TypeScript | 管理后台 SPA |
| `frontend/` | TypeScript + Vue 3 + Vite (ComfyUI 子模块) | 工作流预览前端 |

---

## 2. 目录结构

```
g:\projects\wf\
├── AGENTS.md                          # 项目 Agent 上下文
├── CHANGELOG.md                       # 版本历史
├── README.md
├── TODO.md
├── Server/                            # Go 后端
├── Client_Desktop/                    # Nuxt 4 用户端
├── Admin/                             # Vben Admin v5 管理后台
├── frontend/                          # ComfyUI 前端 (git submodule)
├── Examples/                          # 测试工作流 JSON
├── cuidocs/                           # ComfyUI 参考文档
└── info.md                            # 项目信息
```

---

## 3. Go 后端 (`Server/`)

### 3.1 技术栈

- **Web 框架**: Gin (`github.com/gin-gonic/gin`)
- **ORM**: GORM (`gorm.io/gorm`) + MySQL driver
- **SQLite 缓存**: `github.com/glebarez/sqlite` (纯 Go，无 CGO)
- **配置**: Viper (`github.com/spf13/viper`) + fsnotify 热重载
- **认证**: JWT (`github.com/golang-jwt/jwt/v5`) + bcrypt
- **HTTP 客户端**: resty (`github.com/go-resty/resty/v2`) — Civitai API 代理
- **CAPTCHA**: ALTCHA (`github.com/altcha-org/altcha-lib-go/v2`) — PBKDF2/SHA-256 PoW
- **Swagger**: swaggo (`github.com/swaggo/gin-swagger`) — 可选，`-tags noswagger` 关闭

### 3.2 内部架构

```
Server/
├── cmd/server/main.go              # 入口：config.Load → InitDB → AutoMigrate → router.Setup → Run
├── internal/
│   ├── config/config.go            # Config 结构体 (Server/DB/JWT/Civitai/Upload/SMTP/Altcha/Security/Astrbot)
│   ├── config/watcher.go           # fsnotify 热重载，300ms 防抖
│   ├── handler/                    # HTTP handlers (14 个文件)
│   │   ├── admin.go                # Admin CRUD (用户/工作流/模型管理 + AI 总结)
│   │   ├── auth.go                 # 注册/登录/Me/设置/改密
│   │   ├── civitai.go              # Civitai 代理 (搜索/详情/下载/收藏)
│   │   ├── image.go                # 图片代理/缓存
│   │   ├── preview.go              # 工作流预览 (iframe wrapper + 反向代理)
│   │   ├── public_summary.go       # 公开 AI 总结端点
│   │   ├── upload.go               # 文件上传
│   │   ├── user.go                 # 用户 Profile
│   │   ├── verify.go               # 邮箱验证
│   │   └── workflow.go             # 工作流 CRUD + 评论
│   ├── middleware/
│   │   ├── auth.go                 # JWT Auth + OptionalAuth
│   │   ├── admin.go                # AdminOnly (role=admin 检查)
│   │   └── cors.go                 # CORS (AllowOriginFunc)
│   ├── model/                       # GORM 模型 (6 个文件)
│   │   ├── user.go                 # User
│   │   ├── workflow.go             # Workflow, ModelRef, Comment, Like, Star, CivitaiFavorite, ModelBlock, ModelSummary
│   │   ├── database.go             # InitDB + AutoMigrate (10 张表)
│   │   ├── cache.go                # CivitaiCache (SQLite)
│   │   ├── local_index.go          # CivitaiLocalIndex (SQLite)
│   │   └── verification.go         # VerificationCode
│   ├── repository/                  # 数据访问层 (6 个文件)
│   │   ├── user_repo.go            # UserRepo (CRUD + List)
│   │   ├── workflow_repo.go        # WorkflowRepo (CRUD + List with filters)
│   │   ├── admin_repo.go           # ModelBlockRepo + ModelSummaryRepo
│   │   ├── comment_repo.go         # CommentRepo + LikeRepo + StarRepo + CivitaiFavoriteRepo
│   │   ├── model_ref_repo.go       # ModelRefRepo
│   │   └── verify_repo.go          # VerifyRepo
│   ├── router/                      # 路由注册 (3 个文件)
│   │   └── router.go               # 主路由：/api/v1/* + /preview/* + NoRoute
│   └── service/                     # 业务逻辑 (9 个文件)
│       ├── auth.go                 # JWT 签发/解析 + bcrypt 密码处理
│       ├── civitai.go              # Civitai API 代理 (resty)
│       ├── cache.go                # SQLite 缓存 (MD5 key, TTL, 定时清理)
│       ├── workflow.go             # 工作流业务逻辑
│       ├── workflow_parser.go      # ComfyUI JSON 模型解析 (30 种节点)
│       ├── astrbot.go              # AstrBot SSE 聊天集成
│       ├── altcha.go               # ALTCHA PoW CAPTCHA
│       ├── email.go                # SMTP 邮件
│       └── verify.go               # 验证服务
├── pkg/
│   ├── app/response.go             # 统一响应 {code, message, data} + 分页
│   ├── errcode/errcode.go          # 错误码 (10 个)
│   └── utils/code.go               # 验证码生成
├── config.yaml.example             # 配置模板
├── config.yaml                     # 生效配置 (不提交)
├── Makefile                        # 构建脚本 (build-nobin, cross-compile)
├── migrations/
│   ├── 001_init.sql                # 初始 schema (users, workflows, etc.)
│   └── 002_admin.sql               # Admin 功能 (model_blocks, model_summaries, is_banned, is_hidden)
└── preview/                         # ComfyUI 前端构建产物
    ├── static/                      # 前端文件 (从 frontend/dist/ 复制)
    ├── object_info.json             # 节点定义缓存 (1.2MB)
    └── minimal/                     # 最小化 object_info
```

### 3.3 数据库表 (MySQL)

| 表名 | 说明 | 关键字段 |
|------|------|---------|
| `users` | 用户 | username, email, password_hash, role, is_banned, bio, preferred_language, private_favorites |
| `workflows` | 工作流 | title, description, workflow_json, cover_url, is_public, is_hidden, view_count, like_count, star_count, comment_count |
| `model_refs` | 工作流引用的模型 | civitai_model_id, civitai_version_id, model_name, node_id |
| `comments` | 评论 | content, parent_id (多层回复) |
| `likes` | 点赞 | UNIQUE(user_id, workflow_id) |
| `stars` | 收藏 | UNIQUE(user_id, workflow_id) |
| `civitai_favorites` | Civitai 模型收藏 | UNIQUE(user_id, civitai_model_id) |
| `verification_codes` | 邮箱验证码 | email, code, type, expires_at |
| `model_blocks` | 模型屏蔽 | civitai_model_id (UNIQUE), blocked_by, reason |
| `model_summaries` | AI 模型总结 | civitai_model_id (UNIQUE), summary_text, summary_text_en, persona_id, status, is_hidden |

### 3.4 API 路由总览

```
/api/v1/
├── GET  /ping
├── GET  /images/civitai
├── /auth/
│   ├── POST /register, POST /login
│   ├── GET  /me, PATCH /settings, POST /profile, PATCH /password     [JWT]
│   ├── POST /verify-email, POST /verify-code, POST /resend-code
│   └── GET  /altcha-status, GET /altcha-challenge
├── /models/
│   ├── GET  /search, GET /:id, GET /:id/summary, GET /versions/:id
│   ├── GET  /download/:id, GET /download-url                         [JWT]
│   └── POST /:id/star, DELETE /:id/star, GET /:id/starred            [JWT]
├── /workflows/
│   ├── GET  /, GET /:id (optional auth)
│   ├── POST /, PUT /:id, DELETE /:id                                 [JWT]
│   ├── POST /:id/like, DELETE /:id/like                              [JWT]
│   ├── POST /:id/star, DELETE /:id/star                              [JWT]
│   └── GET  /:id/comments, POST /:id/comments [JWT], DELETE /:id/comments/:cid [JWT]
├── /users/
│   └── GET  /:id, GET /:id/workflows, GET /:id/favorites
├── POST /upload                                                       [JWT]
├── /admin/                                                            [JWT + AdminOnly]
│   ├── /users/          (LIST/GET/DELETE/BAN/USERNAME/PASSWORD)
│   ├── /workflows/      (LIST/DELETE/HIDE)
│   ├── /models/         (BLOCKED/BLOCK/UNBLOCK/SUMMARY/SUMMARIZE/SUMMARIES/HIDE/DELETE)
│   └── /astrbot/        (CONFIGS/PERSONAS)
├── GET  /preview/workflow?data=<b64>
└── GET  /object_info, GET /api/object_info
```

### 3.5 配置 (`config.yaml`)

```yaml
server:   host, port, mode, auto_restart
db:       host, port, user, password, dbname, timezone, max_idle/max_open
jwt:      secret, access_ttl (24h), refresh_ttl (168h)
civitai:  base_url, timeout, proxy_url, api_key, cache_ttl, image_cache_dir, enable_proxy/cache/image_cache
upload:   max_size, dir, avatar_dir, allowed_exts
smtp:     host, port, username, password, from, from_name, site_url
altcha:   enabled, hmac_secret, cost
security: redirect_enabled, redirect_url
astrbot:  base_url, api_key, username, timeout
```

### 3.6 构建

```bash
cd Server
go build .                          # 本地构建
make build-nobin                    # → Server/server (含 config + preview/)
make build-linux/darwin/windows     # 交叉编译
make build DOCS=1                   # 含 Swagger
```

---

## 4. Nuxt 用户端 (`Client_Desktop/`)

### 4.1 技术栈

- Nuxt 4 (Vue 3 + Vite)
- Tailwind CSS 3
- ALTCHA v3 (npm `altcha`)
- VitePress 2 (文档)
- i18n (zh/en, ~90 keys)

### 4.2 目录结构

```
Client_Desktop/
├── app.vue                          # 根布局 (暗色主题 bg-gray-950)
├── nuxt.config.ts                   # 配置 (apiBase, isCustomElement, build hook)
├── pages/
│   ├── index.vue                    # 首页
│   ├── login.vue, register.vue, verify.vue, settings.vue
│   ├── upload.vue                   # 工作流上传
│   ├── models/index.vue, models/[id].vue
│   ├── workflows/index.vue, workflows/[id].vue
│   └── users/[id].vue               # 用户Profile
├── components/
│   ├── NavBar.vue                   # 导航栏
│   ├── ModelCard.vue                # 模型卡片
│   ├── WorkflowPreview.vue          # 工作流预览 iframe
│   └── ToastContainer.vue           # 全局 Toast
├── composables/
│   ├── useAPI.ts                    # API 客户端 ($fetch + cookie token)
│   ├── useLocale.ts                 # i18n (reactive, t(), dot-notation)
│   ├── useToast.ts                  # Toast 通知 (green/red, 5s auto-dismiss, URL 脱敏)
│   └── useImageProxy.ts             # Civitai 图片代理
├── locales/
│   ├── en.ts, zh.ts                 # 语言包 (90+ keys)
├── server/routes/docs.ts            # /docs + /dev SPA fallback
├── docs/                            # VitePress 用户文档 (zh root + en)
└── dev/                             # VitePress 开发者文档 (zh root + en)
```

### 4.3 构建

```bash
cd Client_Desktop
npm run dev                         # 并发: nuxt + docs + devdocs
npm run build:docs                  # 构建 VitePress 文档
npm run build:all                   # 文档 + Nuxt 生产构建
npm run build                       # 仅 Nuxt 构建
```

---

## 5. Vben Admin 管理后台 (`Admin/`)

### 5.1 技术栈

- Vben Admin v5.7.0 (monorepo, pnpm workspace)
- Vue 3 + Vite + TypeScript
- Ant Design Vue 4
- Tailwind CSS 4 + `@tailwindcss/typography`
- Pinia (状态管理)
- `marked` (Markdown 渲染)
- `altcha` (验证码)
- i18n (zh-CN/en-US, json 文件)

### 5.2 目录结构 (仅 `apps/web-antd/` 我们的应用)

```
Admin/apps/web-antd/
├── .env                             # VITE_APP_TITLE=WorkflowX Admin, namespace
├── .env.development                 # VITE_PORT=5666, VITE_GLOB_API_URL, mock=false
├── vite.config.ts
├── package.json
└── src/
    ├── main.ts, bootstrap.ts
    ├── app.vue
    ├── preferences.ts               # 应用偏好
    ├── api/
    │   ├── request.ts               # HTTP 客户端 (RequestClient, axios interceptors)
    │   ├── core/auth.ts             # 登录/登出/刷新
    │   ├── core/user.ts             # 用户信息 (GET /auth/me)
    │   ├── admin.ts                 # 管理 API (用户/工作流/模型/AstrBot)
    │   └── profile.ts              # Profile API (改密/邮箱验证)
    ├── store/
    │   └── auth.ts                  # Pinia auth store (authLogin, logout, fetchUserInfo)
    ├── router/
    │   ├── index.ts                 # createRouter (hash/history)
    │   ├── guard.ts                 # 路由守卫 (access token + admin role check)
    │   ├── access.ts                # generateAccess (静态路由 + 角色过滤)
    │   └── routes/
    │       ├── core.ts              # 核心路由 (/, /auth/login, 404)
    │       └── modules/
    │           ├── dashboard.ts     # /analytics
    │           ├── users.ts         # /users
    │           ├── workflows.ts     # /workflows
    │           ├── models.ts        # /models/blocked, /models/summaries, /models/:id/summary
    │           └── vben.ts          # /profile (Vben 内置路由)
    ├── locales/
    │   ├── index.ts                 # i18n 设置 (zh-CN/en-US, antd + dayjs)
    │   └── langs/
    │       ├── zh-CN/ (page.json, demos.json, admin.json)
    │       └── en-US/ (同上)
    └── views/
        ├── _core/
        │   ├── authentication/login.vue   # 登录页 (ALTCHA)
        │   └── profile/
        │       ├── index.vue              # Profile Tab 容器
        │       ├── base-setting.vue       # 基本信息 (username/bio/language)
        │       ├── security-setting.vue   # 邮箱验证 (resend/verify)
        │       ├── password-setting.vue   # 改密 (old/new/confirm)
        │       └── notification-setting.vue # 通知 (placeholder)
        ├── dashboard/analytics/index.vue   # 仪表盘
        └── admin/
            ├── users/index.vue            # 用户管理
            ├── workflows/index.vue        # 工作流管理
            └── models/
                ├── blocked.vue            # 模型屏蔽
                ├── summaries.vue          # AI 总结列表
                └── summary.vue            # 单模型总结详情 (Markdown)
```

### 5.3 请求客户端配置

- `RequestClient` baseURL: `VITE_GLOB_API_URL` (`.env.development`)
- 请求拦截器: 注入 `Authorization: Bearer <token>`, `Accept-Language`
- 响应拦截器: `defaultResponseInterceptor({codeField: 'code', dataField: 'data', successCode: 0})`
- 错误处理: `errorMessageResponseInterceptor` → `message.error()`
- 响应返回: `responseReturn: 'data'` (自动提取 `{code, message, data}` 中的 data)

### 5.4 路由守卫

1. 无 token → 跳转 `/auth/login`
2. 有 token 但未生成动态路由 → `generateAccess(roles, routes)` → 注入路由
3. 用户角色需包含 `'admin'` (否则 `authLogin` 拒绝)

### 5.5 构建

```bash
cd Admin
pnpm install
pnpm dev:antd                      # 开发
pnpm build:antd                    # 生产构建
```

---

## 6. ComfyUI 前端 (`frontend/`)

### 6.1 概述

- Comfy-Org/ComfyUI_frontend 的 git submodule
- 针对预览模式做了修改 (14+ 处)
- 预览模式通过 `?preview=1` URL 参数激活

### 6.2 关键修改

| 文件 | 修改 |
|------|------|
| `src/base/previewMode.ts` | `isPreviewMode()` 检查 `?preview=1` |
| `src/scripts/api.ts` | 14 个 mock guard；混合路由 (proxy/direct) |
| `src/index.html` | Fetch 拦截器 (mock 未知请求) |
| `src/components/graph/GraphCanvas.vue` | 隐藏所有 UI 面板 |
| `src/scripts/app.ts` | 跳过模型/媒体扫描 |
| `src/main.ts` | 清除 localStorage |
| `src/platform/workflow/persistence/` | 禁用自动保存、草稿、模板对话框 |

### 6.3 构建

```bash
cd frontend && pnpm install
pnpm exec vite build --config vite.config.mts
cp -r dist/* ../Server/preview/static/
```

---

## 7. 数据流与外部依赖

```
┌─────────────────────────────────────────────────────────────────┐
│                        Go Backend (Server/)                      │
│                                                                  │
│  Gin Router → Middleware → Handler → Service → Repository       │
│       │              │              │           │                │
│       ▼              ▼              ▼           ▼                │
│   JWT 验证      ALTCHA 验证    业务逻辑     MySQL (GORM)        │
│                                   │                              │
│                    ┌──────────────┼──────────────┐              │
│                    ▼              ▼              ▼              │
│              Civitai API     AstrBot API     SMTP              │
│              (resty)         (HTTP)          (email)            │
│                    │              │                              │
│              ┌─────┴─────┐  ┌───┴───┐                           │
│              │ SQLite    │  │ SSE   │                           │
│              │ cache.db  │  │ chat  │                           │
│              └───────────┘  └───────┘                           │
└─────────────────────────────────────────────────────────────────┘
```

---

## 8. 版本历史精简

| 版本 | 主要功能 |
|------|---------|
| v0.2.0 | Civitai 缓存 + 本地搜索 + 30 种节点解析 |
| v0.3.0 | 社交功能 (点赞/收藏/评论) + 用户设置 |
| v0.4.0 | 图片代理 & 缓存 |
| v0.5.5 | 配置热重载 + 用户 Profile + i18n + 计数器修复 |
| v0.6.0 | ALTCHA 替代 Turnstile + Toast 系统 |
| v0.6.1 | 安全重定向 + PID 锁 + 错误信息脱敏 |
| v0.6.5 | 工作流预览 (ComfyUI 前端嵌入) |
| v0.7.0 | 远程 ComfyUI 后端连接 + 预览工具栏 |
| v0.7.1 | VitePress 文档 (用户 + 开发者) |
| v0.7.2 | Admin Panel (Vben Admin v5) + AstrBot 集成 + AI 总结 |
| v0.7.3 | 异步 AI 总结 + Profile 页面 + Admin i18n + 隐藏内容保护 + 品牌改名 WorkflowX |

---

## 9. 关键架构决策

1. **ALTCHA v3 替代 Cloudflare Turnstile** — 自托管，零外部 API 调用
2. **ComfyUI 前端嵌入 iframe** — 精确视觉保真，三种模式 (Pure/Proxy/Direct)
3. **AstrBot SSE 流解析** — 非 OpenAI 格式，AstrBot 原生 `{username, message}` 格式
4. **config_id + config_name 驱动 persona** — 无需 `persona <Descriptor>` 指令
5. **异步 AI 总结** — 202 立即返回 + goroutine 后台处理 + 前端轮询 + notification
6. **SQLite 纯 Go 驱动** — 无 CGO，支持交叉编译
7. **Vben Admin v5 monorepo** — 仅使用 `apps/web-antd`，其余 apps 闲置
8. **Go module 名保持 `wf-server`** — 避免 100+ 文件 import 重命名
9. **`config.yaml` 热重载** — fsnotify 300ms 防抖，服务器配置变更自重启
10. **隐藏工作流保护** — `GetByID` 检查 `is_hidden`，非所有者返回 404

---

## 10. 当前状态 & 待办

### 已完成
- ✅ 用户端 (Nuxt): 注册/登录/工作流 CRUD/模型浏览/Profile/预览
- ✅ 管理后台 (Vben): 用户/工作流/模型管理 + AI 总结 + i18n + Profile
- ✅ 后端: 完整 REST API + AstrBot 集成 + 异步总结 + 改密
- ✅ 文档: VitePress 用户 + 开发者文档

### 待办
- Client 端 AI 总结展示 (前端已预留公共 API `GET /models/:id/summary`)
- 前端 notification 系统 (后端暂无)
- Swagger 文档重建 (`make build DOCS=1`)
- `go.mod` module 名 `wf-server` → `workflowx-server` (影响 100+ 文件)