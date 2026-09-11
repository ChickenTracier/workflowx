# 服务端功能全览

## 预览系统

### 反向代理 `ProxyToBackend`
将 iframe 的 API 调用通过 Go 服务器 `httputil.ReverseProxy` 转发到远程 ComfyUI。支持 HTTP 和 WebSocket 代理，自动剥离 `/preview` 前缀、过滤敏感头、去除 `__backend` 查询参数。

### Wrapper 页面
注入工作流 JSON 到 ComfyUI 前端 iframe 的 `app.loadGraphData()`，提供工具栏（Run/Front/状态灯），订阅 `app.api` 事件实时更新执行状态。

### 代理路由
`/preview/*filepath` 通配符 handler 检测 `X-Preview-Backend` 请求头，有则转发，无则走 mock 或返回静态文件。

## Civitai 集成

- **搜索代理**: 通过服务器端 API Key 代理 Civitai API 请求
- **下载代理**: 服务器端下载模型文件
- **图片代理**: MD5 缓存 + 原子写（temp+rename），保护原始链接
- **SQLite 缓存**: 搜索结果缓存 + 全文搜索索引 + 定时过期清理
- **收藏**: 用户收藏 Civitai 模型，独立存储

## 工作流系统

- **CRUD**: 创建、浏览、搜索、编辑、删除
- **自动解析**: 30+ 模型节点类型（CheckpointLoader、LoraLoader、VAELoader 等），自动提取模型名称并匹配 Civitai
- **社交**: 点赞（Like）、收藏（Star）、评论（Comment），实时计数更新
- **权限**: JWT 认证，上传/编辑/删除需登录

## 认证系统

- **注册**: 邮箱 + SMTP 发送 6 位验证码
- **登录**: JWT token，24 小时有效期
- **ALTCHA**: 自托管 PoW 验证（PBKDF2/SHA-256），零外部 API 调用
- **中间件**: CORS（`AllowOriginFunc`）、JWT Auth、Logger、Recovery

## 配置系统

- **Viper**: 热重载 `config.yaml`，文件变化 debounce 1 秒后更新
- **Auto restart**: `server.*` 配置变化 → 写新 PID → 启动新进程 → 退出旧进程
- **安全重定向**: `security.redirect_enabled` / `redirect_url`，非 API 路径 301

## 构建与部署

- **Build**: `make build-nobin` → 输出二进制 + config + preview 静态文件同目录
- **Cross-compile**: 纯 Go SQLite 驱动，linux/darwin/windows 三平台
- **PID 锁**: 单实例保护
- **Swagger**: `make build DOCS=1` 可选生成 API 文档
