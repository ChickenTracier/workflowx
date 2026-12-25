# 更新日志

## Unreleased — 模型感知的 ComfyGPT

### ComfyGPT

- 新增 Civitai 在线模型目录、本地缓存、AI 摘要、热度排序和可选的摘要 embedding
- 新增原生 Chat Completions 工具调用：模型/LoRA 搜索、模型详情、已安装模型列表、文件名解析；不支持工具的服务商自动降级为 prompt 检索
- Proposal 可以声明缺失模型和下载链接；仍可查看，但安装前禁止 Apply
- 新增服务端对话历史：列表、打开、重命名、删除、继续对话；本地草稿继续作为缓存
- 流式输出新增 reasoning/thinking 和 tool call 事件；reasoning 与工具轨迹会保存，便于回看
- 历史消息支持 Markdown 和结构化工具卡片；旧版字符串化工具数据仍可兼容读取
- 重新打开对话会恢复历史 proposal；已生成的完整工作流可直接载入画布，过期的 edit proposal 需要重新生成
- 工具轨迹改为可读卡片，原始 JSON 默认折叠；缺失模型警告不再阻止应用 proposal
- Playground 可将缺失模型下载到 ComfyUI，并在下载完成后自动替换画布中对应的模型名
- 以 `<file_id>-<文件名>` 安装的模型现在会被识别，并在 Playground 和工作流预览中自动替换为实际安装名
- ComfyGPT 不再硬性要求只能使用本地已安装模型：写入 `missing_models` 的缺失模型会通过校验，并兼容路径、大小写和后缀差异
- 对话标题和历史截断改为按 UTF-8 字符边界处理，修复中文等非 ASCII 消息触发的 MySQL 1366 错误
- Playground/Preview 嵌入模式不再自动打开首次运行的模板库或引导提示

### 升级注意

- AutoMigrate 会创建 `model_catalog`、`model_embeddings`、`conversations` 和 `conversation_messages`
- 按需生成的模型摘要保存在目录表；已有 Admin 摘要仍兼容
- 搜索工具会调用 Civitai，可能受速率限制；优先使用缓存和本地结果
- 工具调用是运行时可选能力；如果当前 Chat Completions 服务商拒绝 tools，会自动无工具重试

## v0.9.0 — OpenAI Chat Completions 与 Playground 修复

### 破坏性变更

- 移除 AstrBot 集成，不再读取 `astrbot.*`，改为配置 `llm.*`。
- 移除 `/admin/astrbot/*` 和 Admin 的 Profile/Persona 选择器。ComfyGPT 与模型摘要改用文件化 Persona。
- ComfyGPT 设置接口只保留 `enabled`。已有 `comfygpt_settings` 列保留以兼容旧库，但代码不再使用。

### AI / ComfyGPT

- 新增 OpenAI 兼容 Chat Completions 客户端，调用 `POST /v1/chat/completions`，支持流式、非流式回退、取消和有限错误体。
- ComfyGPT 和模型摘要共用 `llm.*`；`llm.api_key` 可用 `LLM_API_KEY` 覆盖。
- 新增 `configurations/persona.md` 用于模型摘要，`configurations/comfygpt.md` 用于 Playground；路径相对 `config.yaml` 解析。
- ComfyGPT 改为把对话历史作为 messages 发送，不再创建 AstrBot session；图校验、修复重试、并发限制和草稿隔离保持不变。
- Admin 模型摘要使用配置的 Persona，并通过两次请求分别生成中英文摘要。
- Admin `/comfygpt` 展示当前模型和配置状态；状态检查不再在页面加载时调用 Embedding API。

### Playground

- 移除硬编码 API 地址，改用 `NUXT_PUBLIC_API_BASE`。HTTPS 页面必须使用 HTTPS API。
- `graphRevision` 在 HTTP LAN 等非安全上下文中 `crypto.subtle` 不可用时使用确定性 fallback。
- `crypto.randomUUID` 不可用时，Client 请求和草稿 ID 使用 fallback。
- 修复 WebSocket 重连竞态：旧 `onclose`/`onerror` 不会再清空或关闭新 socket。
- snapshot 失败不再阻断连接或切换预览后端。
- ready 监听提前到挂载前，避免丢失过早的 ready 事件。
- `/system_stats` 返回 `system.argv: []`，避免预览前端在 `argv.includes` 处抛错。
- 工作流详情页保留只读 `?preview=1`，Playground 保留 `?mode=playground`。

### 升级注意

- 删除 `astrbot.*` 并新增 `llm.*`；修改配置或 Persona 文件后重启服务。
- 对话需要 Chat Completions 兼容端点；本次不实现 Responses API。
- Client 构建需设置 `NUXT_PUBLIC_API_BASE`。HTTPS 部署使用 HTTPS API，HTTP LAN 部署使用 HTTP origin。
- 重新构建 `frontend/dist` 并替换 `Server/preview/static`，保留 `preview/object_info.json` 和 `preview/minimal`。
- `Server/config.yaml`、`Server/preview/static` 和本地 `.env` 不提交。

## v0.8.0 — ComfyUI Playground、ComfyGPT 与 Preview 升级 / 2026-10-23

### Playground

- 新增 `/playground`：复用同一份 ComfyUI 编辑器，支持 Direct/Proxy 连接、GUI/API JSON 导入导出，并交接给现有上传页发布
- 本地草稿按登录身份隔离，保存标题、工作流、对话和后端连接信息；支持新建、切换、删除草稿
- 草稿读取失败时阻止写回，避免覆盖损坏的原始存储
- 草稿加载串行化并丢弃过期响应，快速切换时旧草稿不会覆盖当前画布
- 已连接 ComfyUI 时进入 Playground，iframe 立即带上后端地址，不再先创建离线编辑器

### ComfyGPT

- 用户端新增 ComfyGPT 对话，支持 generate、edit、explain、diagnose、SSE 流式输出和取消
- 图修改以 `add_node`、`remove_node`、`set_widget`、`connect`、`disconnect` 提案执行，绑定草稿与 SHA-256 revision，校验失败整体回滚
- 已连接输入上的 `set_widget` 会要求先断开连接，前后端校验保持一致
- ComfyGPT 会话按用户、草稿和对话隔离，30 分钟空闲过期，并限制活跃请求和会话数量
- Admin 新增 `/comfygpt`：绑定 AstrBot Profile/Persona、查看提示词、服务状态和独立流式测试

### Embedding

- Embedding 改为 OpenAI 兼容云端 `/v1/embeddings`，支持 `embedding_api_key` 配置和 `COMFYGPT_EMBEDDING_API_KEY` 环境变量覆盖
- 移除 `embedding_format`、Ollama 和本地 CPU embedding 分支，AstrBot 只负责 Chat
- 保留目录向量缓存、批量请求、余弦 Top-K 和核心节点补充逻辑

### Preview / ComfyUI frontend

- 自定义 ComfyUI 前端升级到 **1.57.0**，保留旧 Preview 的 `?preview=1` 模式和缺失模型桥接
- 新增 Playground 模式，并保留 Direct 模式下的模块映射，避免加载第二个 ComfyUI app
- Proxy 模式支持 WebSocket 和媒体 URL 的 `__backend` 转发；`/preview/` 文档入口不会被误代理到 ComfyUI
- 修复已连接状态下 iframe 后端同步、结果媒体 404 和 Proxy WebSocket 无法连接的问题

### 修复

- 工作流更新不再删除并重建模型引用，原样提交 GUI JSON 不会丢失精确 model/version/file 绑定
- 封禁账号无法再次登录，已有 JWT 也无法访问受保护接口
- 已连接输入上的 AI 参数修改不再出现“校验成功但执行图未改变”
- 快速切换草稿时旧加载不会覆盖新草稿
- Proxy 模式下的结果图片/视频和实时执行状态恢复正常

### 升级注意

- 需要新增 `comfygpt.*` 配置；`embedding_format` 已移除，改用 `embedding_base_url`、`embedding_model`、`embedding_api_key` 和 `embedding_timeout`
- AstrBot API Key 至少需要 `chat`、`config`、`persona` scope；ComfyGPT 使用独立的 Profile/Persona 会话
- 部署时必须将完整的 `frontend/dist` 替换 `Server/preview/static`，并保留 `Server/preview/object_info.json` 和 `preview/minimal`
- `Server/preview/static` 和 `object_info.json` 被 `.gitignore` 忽略，不能只依赖 Git 拉取
- Go 启动时 AutoMigrate 会创建 `comfygpt_settings` 表
- 生产环境建议设置 `server.mode: release`
- 本次只阻止更新时继续丢失模型绑定；历史旧工作流中已经错误的 `model_refs` 不会自动修复

## v0.7.6 — 客户端体验与服务端修复 / 2026-09-18

- **可靠的 AstrBot 错误处理**：Go 服务端现在会报告 HTTP 200 JSON 错误响应，不再将其静默当作空 SSE 输出
- **安全的摘要重新生成**：重新生成已有模型摘要时会保留数据库 ID 并将状态重置为 pending，确保后台结果能够正确保存
- **直接浏览搜索**：共享导航栏搜索现在通过防抖和 URL 查询直接筛选当前模型或工作流列表，不再打开命令面板
- **数字页码分页**：模型和工作流列表统一使用 Nuxt UI 分页，每页 20 项，并支持基于 cursor 的模型搜索页码
- **友好的图片失败状态**：卡片图片加载失败时显示本地化错误状态，不再展示浏览器原生破图
- **模型类型本地化**：模型卡片按当前语言翻译 Civitai 类型，并提供支持键盘访问的英文名称与简短说明 Tooltip
- **统一外观菜单**：主题模式、可持久化的主题色预设和语言选择集中到 Appearance 弹窗；账号设置中的重复语言控件已移除

## v0.7.5 — Nuxt UI SaaS 改版 / 2026-09-12

- **官方 Nuxt UI 基础**：Client Desktop 已迁移至 Nuxt UI 4.11、Tailwind CSS 4 及其最低兼容版本 Nuxt 4.1
- **响应式 SaaS 外壳**：新增紧凑的产品导航栏、移动端导航、账户菜单、文档入口和共享页脚
- **全局命令搜索**：可在支持键盘快捷键的命令面板中同时搜索模型和工作流，请求支持防抖并丢弃过期响应
- **完整颜色模式**：亮色、暗色和跟随系统主题现已在整个客户端使用 Nuxt UI 语义颜色
- **全站客户端改版**：模型/工作流列表与详情、认证、上传、设置、用户资料、AI 摘要、评论和工作流预览统一采用响应式 Nuxt UI 样式
- **统一通知**：保留服务端错误翻译、错误码和 URL 隐藏逻辑，同时以 Nuxt UI 通知替换自定义 Toast 渲染器
- **更安全的工作流描述**：用户填写的工作流描述改为纯文本展示，不再直接渲染未经清理的 HTML
- **严格 Nuxt 检查**：新增标准 Nuxt 4 TypeScript project references 和可复现的 `npm run typecheck` 命令

## v0.7.4 — 响应式本地化与安全的 AI 摘要 / 2026-09-11

- **SSR 安全的语言状态**：语言设置现使用请求作用域的 Nuxt 状态并通过 Cookie 持久化，支持 `Accept-Language` 回退和一次性 `localStorage` 迁移
- **全局账户偏好**：已认证用户的 `preferred_language` 会在共享用户引导阶段应用，而不再仅在打开“设置”后应用
- **可靠的语言保存**：偏好更新失败时会回滚本地语言并显示错误，避免客户端与服务端状态不一致
- **响应式元数据**：模型、工作流、设置和个人资料页面的标题现在会在语言切换后立即更新
- **本地化 AI 区块**：`AI Summary`、`Tag` 和 `Related Links` 标题在 Markdown token 层级切换语言，不会修改代码块或普通内容
- **安全的摘要渲染**：AI Markdown 和原始 Civitai 描述在传给 `v-html` 前会使用 DOMPurify 清理
- **路由安全的模型摘要**：复用路由中的模型 ID 变化时，会重新加载模型详情和摘要，防止显示过期内容
- **ALTCHA 本地化**：登录和注册组件加载英文与简体中文语言包，并通过 `language` 属性跟随当前语言
- **UI 翻译清理**：预览控件/错误、工作流搜索标题、上传节点标签、语言保存错误和 AI/原文切换标签均已本地化
- **运行时导入修复**：所有 `useLocale` 使用方均显式导入，避免 Nuxt 省略 composable 自动导入时生产环境 SSR 失败

## v0.7.3 — 异步摘要、个人资料、国际化 / 2026-09-11

- **异步 AI 摘要**：POST 立即返回 202 和 pending 状态；后台 goroutine 处理 Chat 调用；前端每 3 秒轮询；完成时显示 Ant Design 通知
- **状态跟踪**：新增 `model_summaries.status` 字段（pending/processing/completed/failed）；列表显示生成中指示器；支持失败状态处理
- **个人资料页面**：Vben 个人资料标签页接入 Go 后端：基本信息（username/bio/language）、安全设置（邮箱验证及重新发送/验证）、修改密码（旧密码/新密码/确认密码 → `PATCH /auth/password`）
- **用户自助修改密码**：`PATCH /auth/password` 端点（使用 bcrypt 验证旧密码 → 哈希新密码）
- **个人简介字段**：`POST /auth/profile` 现支持 `bio` 表单字段
- **管理端国际化**：zh-CN/en-US 各约 70 个键，覆盖所有管理视图（dashboard/users/workflows/models/profile）；Vben 语言切换器自动应用
- **隐藏工作流/模型保护**：`GET /workflows/:id` 对隐藏工作流返回 404（所有者仍可访问）；`GET /models/:id` 对已屏蔽模型返回 404；公开列表排除隐藏工作流
- **会话感知翻译**：英文摘要现在会在同一 AstrBot 会话中翻译中文输出（AI 可获取上下文）
- **模型摘要深色模式**：使用 `bg-card`/`text-card-foreground`/`dark:prose-invert` 提升 Markdown 可读性

## v0.7.2 — 管理面板与 AstrBot 集成

### API 变更
- **AstrBot 聊天重写**：从 OpenAI 格式 `{messages:[{role,content}]}` 切换为 AstrBot 原生 SSE 格式 `{username, message, config_id, config_name, enable_streaming}`，并解析 `type: "plain"` 事件
- **配置驱动的人设**：移除 `persona <Descriptor>` 变通方案；在聊天请求体中直接传递 `config_id` + `config_name`；每项配置的人设由 AstrBot 处理
- **配置列表代理**：`GET /api/v1/admin/astrbot/configs` → AstrBot `GET /api/v1/config-profiles` → 返回 `[{id, name, path}]`
- **公开 AI 摘要 API**：`GET /api/v1/models/:id/summary`（无需认证），返回 `{summary_text, summary_text_en}`

### 管理面板

- **管理面板**：位于 `Admin/` 的 Vue Vben Admin v5（Ant Design Vue），使用 JWT 认证 + 角色检查（`role=admin`）
- **用户管理**：管理员可列出/删除/封禁/解封用户、编辑用户名、重置密码
- **工作流管理**：管理员可列出（包括私有）/删除/隐藏工作流，公开列表排除隐藏工作流
- **模型管理**：管理员可屏蔽/取消屏蔽 CivitAI 模型（从搜索中过滤），并通过 AstrBot 生成 AI 摘要
- **AstrBot 集成**：由配置支持（`username`、`config_id`、`config_name`），通过 `persona <Descriptor>` 聊天命令切换人设，解析 SSE 生成双语摘要（zh/en），使用 `marked` 渲染 Markdown 输出
- **公开 AI 摘要 API**：`GET /api/v1/models/:id/summary` — 无需认证，返回 `{summary_text, summary_text_en}`
- **数据库迁移**：新增 `model_blocks` 和 `model_summaries` 表；新增 `users.is_banned` / `workflows.is_hidden` 列
- **管理端登录启用 ALTCHA**：采用与 Nuxt 客户端相同的流程，深色主题组件居中显示在“记住我”上方

## v0.7.1 — 文档

- **VitePress 文档**：面向用户的文档位于 `/docs`，开发者文档位于 `/dev`，均支持双语（zh-CN / en）
- **双实例架构**：使用独立的 VitePress 配置，支持 `locales` 国际化和语言切换器
- **集成部署**：文档通过 `build:before` 钩子构建，复制到 `.output/public/`，由同一 Nitro 服务器通过 SPA 回退处理器提供服务
- **交叉链接**：用户文档与开发者文档的导航栏通过 `SITE_URL` 环境变量相互链接
- 新增 **`@types/node`**，为 VitePress 配置提供 IDE 支持

## v0.7.0 — 远程 ComfyUI 后端连接、预览增强

### 远程 ComfyUI 后端连接
- **URL 输入框 + 代理/直连选择器**，位于 `WorkflowPreview.vue`：将预览连接到任意远程 ComfyUI 后端
- **代理模式**：所有 API 调用通过 Go 服务器转发（`X-Preview-Backend` 请求头），无需 CORS
- **直连模式**：浏览器直接连接 ComfyUI，后端需启用 `--enable-cors-header`
- **Go 反向代理**（`preview.go` `ProxyToBackend`）：使用 `httputil.ReverseProxy`，支持请求头/查询参数清理和 WebSocket
- **`/preview/*` 通配路由**改为 `r.Any`（支持所有 HTTP 方法 + WebSocket 升级）
- **`__backend` URL 参数**通过 iframe src 传递，避免 `window.parent`/`sessionStorage` 的竞态条件
- **混合路由**（`api.ts`）：`fetchApi` + `apiURL` + axios 拦截器 + fetch 拦截器均可识别连接模式

### 预览工具栏与运行按钮
- **外层页面工具栏**：运行（▶）/插队（▶▶）按钮、状态点、`#tstatus` 实时执行状态
- **`app.api` 事件监听器**：`execution_start`/`executing`/`progress`/`execution_success`/`execution_error` → 实时更新工具栏
- **`queuePrompt` 异步处理**：使用 `.then`/`.catch`，超时 15 秒，并显示错误
- **`ProxyToBackend` 服务端日志**：`[proxy] POST /prompt → <backend>`

### 预览体验改进
- 所有新 UI 文本均支持**中文国际化**：连接/断开/代理/直连/警告
- **缩放弹窗模式**：90vw×90vh 居中弹窗，背景模糊，切换时不重新加载 iframe
- **预览图按钮移至**封面图左上角，不再使用覆盖整张图片的深色遮罩
- **直连模式警告弹窗**：HTTPS + 非本地地址 → 带“取消/确定”的玻璃拟态弹窗
- **代理模式警告弹窗**：样式相同，提示实时状态相关事项
- **移除重复按钮**：最小化（与缩放功能重复）、外层页面的断开连接（重复）
- **英文语言包修复**：`likes`/`favorites`/`views` 此前被错误翻译成中文

### 混合架构 — 本地直连与远程代理
- `previewMode.ts` 中的 **`isDirectMode()` / `getPreviewBackend()`**：基于 URL 参数检测模式
- **axios 请求/响应拦截器**：代理模式下自动注入 `X-Preview-Backend`，纯预览模式下模拟错误
- **`sessionStorage` 清理**：断开连接/刷新时清除过期后端值

### 服务端修复
- **代理请求头清理**：`Add` → `Set`，跳过 `content-type`/`host`/`x-preview-backend`，从转发的查询参数中移除 `__backend`
- **放宽 `inject()` 条件**：仅要求 `w.app` + `loadGraphData`，不再要求 `_nodes`

## v0.6.5 — 工作流预览、嵌入 ComfyUI 前端

### 服务端

#### 工作流预览
- **嵌入 ComfyUI 前端**，在工作流详情页中以 iframe 显示：完整的节点图渲染（LiteGraph），只读
- **预览静态文件**：通过 `/preview/*` 的统一通配处理器提供 `Server/preview/static/` 中的文件
- **工作流注入**：`/api/v1/preview/workflow?data=<b64>` 的外层页面解码并嵌入工作流 JSON，在 iframe 就绪后通过 `app.loadGraphData()` 注入
- **`/object_info` 端点**：提供缓存的 ComfyUI 节点定义（1.2MB JSON），用于渲染节点类型
- **API 桩**：`/system_stats`、`/api/experiments`、`/api/queue`、`/api/history`、`/preview/api/object_info`、`/preview/api/userdata`
- **`/preview/user.css`**：返回空 CSS（消除 ComfyUI 旧版 `<link>` 产生的 404）

#### 构建与部署
- **Makefile `build-nobin`**：将二进制文件编译到 `Server/server`，与 `config.yaml` + `preview/` 放在一起
- **路径解析**：使用 `os.Executable()` 替代 `configPath` → `filepath.Abs()` 查找预览目录
- **运行时日志**：启动时输出 `[preview] serving static from: <path>`

#### 修复
- **CORS**：`AllowOrigins: ["*"]` → `AllowOriginFunc: func(origin string) bool { return true }` — 解决 Chrome 中 `*` + `credentials` 不兼容问题
- **评论列表**：从 `authed` 组移至公开 `api` 组（无需登录即可读取）
- **NoRoute**：使用 `strings.HasPrefix` 修复 `path[:5]` panic；API 路径（`/api/*`、`/internal/*`、`/ws`）返回 JSON 404，而非 301 重定向

### 客户端

#### 工作流预览组件
- **`WorkflowPreview.vue`**：通过 iframe 嵌入并支持 CSS 缩放切换（⛶ 按钮）— 使用同一 iframe，不重新加载；展开模式下提供最小化按钮（−）
- **`WorkflowPreview.vue`**：将工作流 JSON 编码为 base64 → `apiBase + /preview/workflow?data=<b64>`

#### ComfyUI 前端定制

基于 `frontend/`（Comfy-Org/ComfyUI_frontend v1.47.3）源码构建。主要修改：

| 文件 | 修改 |
|------|------|
| `src/scripts/api.ts` | `isPreviewMode()` 辅助函数 + 所有 API 方法中的 14 个模拟保护（`fetchApi`、`getExtensions`、`getSettings`、`getSystemStats`、`getUserConfig`、`getUserData`、`getGlobalSubgraphs`、`getGlobalSubgraphData`、`getCustomNodesI18n`、`getWorkflowTemplates`、`getSetting`、`storeSettings`、`storeSetting`、`getCoreWorkflowTemplates`、`getModelFolders`、`getFuseOptions`） |
| `src/index.html` | Fetch 拦截器：将所有未知 GET/POST 请求模拟为 `{}` 或 `[]`；放行 `/object_info`、`/preview/api/object_info`、`/api/v1/preview` |
| `src/components/graph/GraphCanvas.vue` | 预览模式隐藏：Sidebar、WorkflowTabs、Topbar（actionbar）、Bottom Panel、Right Panel、Graph Canvas Menu；显示 Minimap（`isPreview \|\| ...`） |
| `src/components/LiteGraphCanvasSplitterOverlay.vue` | 预览模式隐藏侧边栏面板 |
| `src/views/GraphView.vue` | 预览模式隐藏 `MenuHamburger` |
| `src/scripts/app.ts` | `loadGraphData()` 跳过缺失模型/媒体扫描（`actualSkipScans || isPreviewMode()`） |
| `src/platform/workflow/persistence/composables/useWorkflowPersistenceV2.ts` | `initializeWorkflow()` 立即返回（不加载图、不显示教程、不显示模板对话框） |
| `src/platform/workflow/persistence/composables/useWorkflowAutoSave.ts` | `scheduleAutoSave()` 立即返回 |
| `src/platform/workflow/persistence/stores/workflowDraftStoreV2.ts` | `saveDraft()` 静默返回 `true` |
| `src/main.ts` | 预览启动时清除 `Comfy.Workflow.*` localStorage 键 |
| `src/base/previewMode.ts` | 共享的 `isPreviewMode()` 工具（`?preview=1` URL 参数） |

#### 修复
- **`.filter` / `.map` 错误**：`fetchApi()` 模拟现在对 `userdata`/`subgraphs` 路由返回 `[]`；`getModelFolders()` 增加预览保护；跳过缺失模型扫描
- **模板对话框**：通过跳过 `loadDefaultWorkflow()` 教程/首次运行逻辑将其禁止
- **`failed to save workflow draft`**：通过让 `saveDraft()` 返回 `true` 消除提示

## v0.6.1 — 安全：404 重定向、PID 锁、错误码显示

### 服务端

#### 安全
- **`security.redirect_enabled` + `redirect_url`**：所有未匹配路由 → 301 重定向至目标 URL
- **PID 锁**：`server.pid` 防止进程重复运行；`processExists()` 检测过期 PID（Linux signal 0）
- **自重启**：`auto_restart: true` → 使用 `exec.Command` fork 新进程；`false` → `os.Exit(0)`

#### 错误消息清理
- **屏蔽 Civitai 错误**：`civitai request failed` / `upstream returned` / `fetch image failed` → 用户看到 `Internal error`
- **服务端错误翻译**：通过 `serverErrors` 语言表映射 25 条以上的服务端消息

### 客户端
- **`useToast.error(msg, code?)`**：显示 `翻译后的消息 [code]`（例如 `凭据无效 [40100]`）
- **`useAPI.ts`**：`onResponseError` 从服务端 JSON 提取 `{code, message}`，不再显示原始 `[POST] [URL] 401`

## v0.6.0 — ALTCHA、Toast 系统、图片代理安全

### 服务端

#### ALTCHA（替代 Turnstile）
- **移除 Turnstile**：使用自托管 ALTCHA v3 完全替代 Cloudflare Turnstile
- `config/config.go`：`AltchaConfig{Enabled, HMACSecret, Cost}` 替代 TurnstileConfig
- `service/altcha.go` — 使用 `altcha-lib-go/v2` 的 `CreateChallenge()` + `VerifySolution()`（PBKDF2/SHA-256、base64 payload）
- `handler/auth.go` — `checkAltcha` 在登录/注册时验证 ALTCHA payload；提供 `AltchaStatus` + `AltchaChallenge` 端点
- `GET /auth/altcha-status` / `GET /auth/altcha-challenge`
- **零外部 API 调用** — 完全在本地进行 HMAC 验证，不依赖 Cloudflare

#### 图片代理安全
- 使用 `uuid`+`fileid` 参数，在内部重建 URL；旧 `?url=` 模式仅使用缓存

#### 构建
- **Swagger**：通过 `-tags noswagger` 构建约束执行 `make build DOCS=1`；使用 `go run` 运行 swag

### 客户端

#### ALTCHA 组件
- `npm install altcha` — v3 通过 `import 'altcha'` 引入，使用复选框 + 深色 `business` 主题
- `nuxt.config.ts`：`compilerOptions.isCustomElement`

#### Toast 系统
- `composables/useToast.ts` — 全局右上角通知，绿色 ✓/红色 ✗、URL 清理、5 秒后自动关闭
- 12 个页面从内联错误改为 Toast

#### UI
- **Favicon**：使用 `favicon.ico` + `favicon.png` 替代导航栏中的“WorkflowX”文本

## v0.5.5 — 配置重载、用户资料、国际化、Bug 修复

### 服务端

#### 功能
- **配置热重载**：`config/watcher.go` — fsnotify 监视 `config.yaml`，无需重启即可自动重载 Civitai 代理/TTL/API key 和 ImageHandler 代理（300ms 防抖）
- **配置开关**：`enable_proxy`、`enable_cache`、`enable_image_cache` — 无需清除配置值即可关闭缓存/代理
- **用户资料**：`GET /users/:id`、`GET /users/:id/workflows`、`GET /users/:id/favorites`
- **资料更新**：`POST /auth/profile` — 修改用户名 + 上传头像（multipart）
- **头像存储**：`upload.avatar_dir` 配置（默认 `./Avatars`），通过 `/avatars` 提供服务
- **国际化**：`User.preferred_language` 字段；`PATCH /auth/settings` 接受 `preferred_language`

#### 计数器与逻辑修复
- **计数器**：点赞/收藏时递增 `like_count`、`star_count`，取消时递减（此前始终为 0）
- **评论数**：创建时递增，删除时递减（此前始终为 0）
- **浏览数**：访问 `GET /workflows/:id` 时递增（此前从未递增）
- **负数保护**：所有计数器递减均使用 `GREATEST(count + delta, 0)`，确保永不为负
- **取消点赞/收藏**：删除和递减前调用 `Exists()` 检查，防止计数器漂移
- **删除评论**：返回 `RowsAffected`，仅在实际删除一行时递减（防止 TOCTOU 导致重复递减）
- **可选认证**：`GET /workflows/:id` 现使用 `OptionalAuth` 中间件，在有 token 时提取用户 ID，从而为已认证用户正确返回 `is_liked`/`is_starred`
- **个人资料中的收藏**：`GET /users/:id/favorites` 现也返回 Civitai 模型收藏（来自 `civitai_favorites` 表），而不仅是收藏的工作流
- **收藏分页**：总数现反映数据库中的实际数量，而非仅当前页切片
- **软删除保护**：`ListByUser` 从收藏结果中排除已软删除的工作流

#### Bug 修复（共 20 项）
- **`http.Client.Transport` 数据竞争** — `image.go`：为热重载 Transport 交换添加 `sync.RWMutex` 保护；丢弃旧 transport 前调用 `CloseIdleConnections()`
- **缺少 308 重定向** — `resolveRedirect` 现使用范围检查（≥500/≥400/≥300），而非硬编码状态列表
- **图片缓存损坏** — 先写入临时文件，再调用 `os.Rename`（原子操作）；写入失败时删除临时文件
- **marshalTruncated** — 不再静默丢弃 `json.Marshal` 错误；记录日志并返回空字符串
- **缓存数据竞争** — `CacheService.ttl` 现使用 `sync/atomic.Int64`
- **配置监视器** — 现响应 `Write`、`Create` 和 `Rename` 事件（兼容 vim/nano）；300ms 防抖
- **定期缓存清理** — `StartCleanupJob` 每小时删除过期的 `civitai_cache` 行
- `ResolveDownloadURL` / `GetDownloadURL` 不再静默丢弃 `url.Parse` 错误
- 修复误导性的变量名（`ginMode` → 直接条件判断）

### 客户端

#### 功能
- **个人资料页面**（`pages/users/[id].vue`）：头像、用户名、邮箱、已创建工作流网格、收藏网格
- **设置页面**：修改用户名、上传头像并预览、语言切换器（English / 中文）
- **国际化框架**：`composables/useLocale.ts` — 响应式语言、`t(key)`、`setLocale`、localStorage + 浏览器回退
- **语言包**：`locales/en.ts` + `locales/zh.ts` — 约 90 个键，覆盖所有 UI 文本 + 错误消息
- **图片代理**：`composables/useImageProxy.ts` — 通过服务端缓存路由 Civitai 图片 URL
- **工作流卡片**：没有可用的 Civitai 图片时显示 `cover_url` 图片
- **导航栏下拉菜单**：用户名链接到 `/users/:id` 个人资料；提供“设置”链接
- **Star → 收藏**：UI 中所有“Star/Stars”标签改为“收藏/Favorites”

#### 修复
- **SSR 崩溃**：`useLocale.initLocale()` 使用 try/catch 和 `import.meta.client` 保护对 `navigator` 的访问
- **ModelCard 崩溃**：`typeof url === 'string'` 保护可在图片 URL 为对象时避免 `TypeError`
- **头像 URL**：全部 3 个头像渲染位置使用一致的服务端基础 URL 构造方式，并对 `/avatars/` 进行大小写不敏感的标准化
- **工作流详情**：模型区块移至右侧边栏的统计信息下方；移除浏览徽章
- **计数器 UI**：客户端的点赞/收藏/评论数乐观更新会反映现已正常工作的服务端计数器

## v0.4.0 — 图片代理与缓存

### 服务端
- `GET /api/v1/images/civitai?url=` — 通过服务端代理 Civitai 图片并自动缓存到磁盘
- 配置：`civitai.image_cache_dir`（默认 `./civitai_images`）— 缓存图片存储目录
- 缓存键：URL 的 MD5，保留文件扩展名，通过 `Cache-Control: max-age=86400` 提供服务
- 启动时自动创建目录

### 客户端
- `composables/useImageProxy.ts` — `proxyUrl(url)` 通过服务端代理路由 Civitai 图片 URL
- 应用于：`ModelCard.vue`、`models/[id].vue`、`workflows/[id].vue`（模型引用）、`upload.vue`（搜索结果）

## v0.3.0 — 社交功能、用户设置、UI 优化

### 服务端

#### 用户设置
- `User` 模型：新增 `PrivateFavorites` 字段（`model/user.go`）
- `PATCH /auth/settings` — 更新用户设置（private_favorites）
- `UserResponse` 现包含 `private_favorites` 字段

#### Civitai 模型收藏
- `CivitaiFavorite` 模型：`civitai_favorites` 表（user_id + civitai_model_id 唯一索引）
- `POST /models/:id/star` — 收藏 Civitai 模型
- `DELETE /models/:id/star` — 取消收藏 Civitai 模型
- `GET /models/:id/starred` — 检查模型是否已收藏

#### 修复
- JWT：IssuedAt/ExpiresAt 共用一次 `time.Now()` 调用，避免时钟差异
- JWT：`ParseToken` 支持 30 秒宽限时间
- JWT 错误：正确区分 `ErrorTokenExpired (40101)` 与 `ErrorTokenInvalid (40102)`
- `CivitaiModelFile` 结构体：补充缺失的 `DownloadURL` 字段（修复所有文件共用同一下载链接的问题）

### 客户端

#### 工作流详情页（`pages/workflows/[id].vue`）
- 点赞/取消点赞切换按钮（可点击，显示 ❤/🤍 状态）
- 收藏/取消收藏切换按钮（可点击，★/☆）
- 评论区：发布新评论、分页列表、删除自己的评论
- 未认证用户执行点赞/收藏/评论操作时跳转登录
- 检测到的每个模型引用均已链接到 `/models/:id`

#### 导航栏（`components/NavBar.vue`）
- 使用头像图标替代用户名文本（图片或首字母回退）
- 下拉菜单：“设置”链接 + “退出登录”按钮
- 点击外部关闭下拉菜单

#### 设置页面（`pages/settings.vue`）
- 显示用户资料（头像、用户名、邮箱）
- 私密收藏开关（切换组件，调用 PATCH /auth/settings）

#### 模型详情页（`pages/models/[id].vue`）
- 使用 ★ 收藏按钮收藏 Civitai 模型
- 调用 POST/DELETE `/models/:id/star`，通过 GET `/models/:id/starred` 获取当前状态

#### API Composable（`composables/useAPI.ts`）
- 新增 `del()` 和 `patch()` 工具方法
- 新增 `updateSettings()`、`getComments()`、`createComment()`、`deleteComment()`
- 新增 `starModel()`、`unstarModel()`、`isModelStarred()`

---

## v0.2.0 — Civitai 缓存、本地搜索、文件下载

### 服务端

#### Civitai 缓存 + 本地索引
- SQLite 缓存数据库（`civitai_cache.db`），使用纯 Go 的 `glebarez/sqlite`（无需 CGO，可交叉编译）
- `civitai_cache` 表 — 使用 MD5 键的完整 JSON 响应缓存，包含 TTL 和命中计数器
- `civitai_local_index` 表 — 精简的模型元数据（名称、类型、500 字符描述、图片、下载数）
- 可通过 `civitai.cache_ttl` 配置缓存 TTL（默认 1h）
- 浏览（无查询参数）时自动索引所有返回的模型
- **本地搜索回退**：Civitai `?query=` 返回空结果或错误时，使用 `LIKE` 按名称/描述搜索本地索引
- 搜索结果始终合并远程 + 本地数据，按 model_id 去重，并按 `downloadCount` DESC 排序
- 缓存键使用排序后的参数 → MD5 哈希

#### 下载
- `GET /models/download/:id?fileId=` — 下载指定文件
- `GET /models/download-url?url=<file.downloadUrl>` — 传递原始 Civitai 文件下载 URL（支持 `?type=VAE&format=SafeTensor`）
- `ResolveDownloadURL()` — 接受完整下载 URL，跟随 Civitai 重定向至分发 worker
- 直接使用 Civitai API 中每个文件各自的 `downloadUrl`

#### 解析器
- 工作流解析器现支持 30 种节点类型（Checkpoint、LoRA、VAE、ControlNet、CLIP、DualCLIP、UNET、IPAdapter、PhotoMaker、InstantID 等）
- 同时支持 GUI 格式（`Inputs["ckpt_name"]`）和 API 格式（`widgets_values[0]`）
- 自动移除模型名称的 `.safetensors` 后缀

#### 修复
- MySQL DSN `loc=Asia/Shanghai` → URL 编码
- 使用 `-config` 标志自动检测 `config.yaml` 路径
- Swagger `@Router` 路径改为相对于 `@BasePath`（修复重复的 `/api/v1` 前缀）
- 根据配置动态设置 Swagger host
- 下载返回正确的 JSON API 响应（而非 302）
- 修复 `ResendCode` 处理器返回 500 的问题
- 根据端口自动检测 SMTP TLS/STARTTLS
- `AuthMiddleware` 同时接受 `Bearer <token>` 和裸 token
- `VerifyEmail` 现在会真正设置 `email_verified = true`
- 下载按钮错误包含实际 URL + 响应正文
- **JWT token 验证**：新增 30 秒宽限时间，IssuedAt/ExpiresAt 共用一次 `time.Now()` 调用（避免因时钟偏差被拒绝）
- **JWT 错误码**：`ParseToken` 失败现分别返回 `40102 invalid token` 与 `40101 token expired`（此前均为“token expired”）
- **CivitaiModelFile**：补充缺失的 `downloadUrl` 字段 — 修复同一版本中所有文件共用一个下载链接的问题

---

### 客户端

#### 路由
- `pages/models/` → `index.vue` + `[id].vue`（修复与 `models.vue` 的路由冲突）
- `pages/workflows/` → `index.vue` + `[id].vue`

#### 导航栏
- 左侧：WF / Models / Workflows 链接
- 中间：搜索输入框（路由至 `/models?search=` 或 `/workflows?search=`）
- 右侧：Upload（紫色）/ 用户名 / Logout / Login / Register

#### 模型详情页
- 描述移至图片画廊下方
- 蓝色链接、十六进制颜色代码徽章（`#FF0000` → 彩色块）
- 代码块 `<pre>` / `<code>` 样式、`h1-h3` 标题、`strong/em/ul/ol/li`
- 移除 `Download Latest Version` 按钮
- 文件列表：每个文件都有自己的 Download 按钮，通过 `file.id` → `downloadUrl`
- 未认证 → 文件 Download 按钮显示紫色/灰色 `Download` → 悬停时变为 `Login` → 跳转并携带返回 URL

#### 上传页面
- 拖放/浏览选择 JSON + 封面图片
- 客户端解析 JSON → 自动检测模型并标注类型
- 每个检测到的模型均有搜索输入框 → Civitai 搜索结果包含类型、大小、下载数
- `Login to Download` → 跳转登录并携带返回 URL

#### ModelCard
- 不渲染 HTML（纯文本、移除标签、截断为 300 个字符）
- 下载数徽章（`↓995K`）
- 整张卡片可点击 → 详情链接

#### 认证
- 注册 → 加载动画 → 重定向至 `/verify?code=<base64 email>`（URL 中的邮箱经 base64 编码）
- 独立的 `/verify` 页面：解码 base64 邮箱并脱敏（`t***e@example.com`），手动输入验证码
- 直接访问 `/verify` 时显示邮箱输入框
- 验证成功 → 自动重定向至 `/login`
- 登录支持 `?redirect=`，用于认证后返回

#### 修复
- 将 `useCookie` / `useRuntimeConfig` 移入 `useAPI()`，确保处于 Nuxt composable 上下文
- 文件大小显示：使用正确的 KB/MB/GB 阈值和标签

---

### 数据库
- 新增 `verification_codes` 表
- `users` 表新增 `email_verified`
- 新增 `civitai_cache`（SQLite，独立文件）
- 新增 `civitai_local_index`（SQLite）
- 更新迁移 SQL（MySQL + verification_codes + email_verified）
