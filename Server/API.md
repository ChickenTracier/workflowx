# WorkflowX Server API 文档

**Base URL**: `http://localhost:8080/api/v1`

Swagger UI: `http://localhost:8080/swagger/index.html`

---

## 通用说明

### 响应格式

成功:
```json
{ "code": 0, "message": "success", "data": { ... } }
```

分页:
```json
{ "code": 0, "data": { "list": [...], "total": 42, "page": 1, "page_size": 20, "total_pages": 3 } }
```

错误:
```json
{ "code": 40101, "message": "token expired" }
```

### 认证

🔒 = 需要 `Authorization: Bearer <jwt>` Header
🔓 = 可选 auth（有 token 返回更多字段如 is_liked，无 token 也可访问）
无标记 = 公开

### 错误码

| Code | 说明 |
|------|------|
| 0 | 成功 |
| 40000 | 参数无效 |
| 40100 | 未认证 |
| 40101 | Token 过期 |
| 40102 | Token 无效 |
| 40300 | 无权限 |
| 40400 | 资源不存在 |
| 40900 | 资源冲突 |
| 50000 | 服务端错误 |

---

## 认证 Auth

### `POST /api/v1/auth/register`
注册新用户（注册后自动发送验证码到邮箱）

**Body** (`application/json`):
```json
{
  "username": "string (3-64)",
  "email": "string (email)",
  "password": "string (6-128)"
}
```

**Response 200**:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "username": "test",
    "email": "test@example.com",
    "email_verified": false,
    "role": "user"
  }
}
```

---

### `POST /api/v1/auth/login`
用户登录

**Body** (`application/json`):
```json
{
  "username": "string",
  "password": "string"
}
```

**Response 200**:
```json
{
  "code": 0,
  "data": {
    "user": { "id": 1, "username": "test", "email": "...", "email_verified": true },
    "access_token": "eyJ...",
    "refresh_token": "eyJ..."
  }
}
```

---

### `GET /api/v1/auth/me` 🔒
获取当前登录用户信息

**Response 200**:
```json
{
  "code": 0,
  "data": {
    "id": 1,
    "username": "test",
    "email": "test@example.com",
    "email_verified": true,
    "avatar_url": "/avatars/1.png",
    "bio": "",
    "role": "user",
    "private_favorites": false,
    "preferred_language": "en"
  }
}
```

---

### `POST /api/v1/auth/verify-email`
验证邮箱

**Body** (`application/json`):
```json
{
  "email": "string (email)",
  "code": "string (6 chars, [0-9A-Za-z])"
}
```

**Response 200**: `{ "code": 0, "message": "success" }`

---

### `POST /api/v1/auth/resend-code`
重发验证码

**Body** (`application/json`):
```json
{
  "email": "string (email)",
  "type": "register"
}
```

`type` 可选值: `register` / `reset_password`

---

### `PATCH /api/v1/auth/settings` 🔒
更新用户设置

**Body** (`application/json`):
```json
{
  "private_favorites": true,
  "preferred_language": "zh"
}
```

字段均为可选。

---

### `POST /api/v1/auth/profile` 🔒
更新用户名或头像（multipart form）

**Form-data**:
| Field | 说明 |
|-------|------|
| username | 新用户名（可选） |
| avatar | 头像文件 jpg/png/webp（可选） |

**Response 200**: `UserResponse`（见下方数据类型）

---

### ALTCHA 验证

### `GET /api/v1/auth/altcha-status`
检查 ALTCHA 是否启用。返回：

```json
{ "code": 0, "data": { "enabled": true } }
```

### `GET /api/v1/auth/altcha-challenge`
获取 ALTCHA PoW 挑战（widget 直接调用此 URL）：

```json
{
  "parameters": {
    "algorithm": "PBKDF2/SHA-256",
    "salt": "...",
    "nonce": "...",
    "cost": 5000,
    "keyLength": 32,
    "keyPrefix": "..."
  },
  "signature": "..."
}
```

登录/注册时，表单提交需包含 `altcha` 字段（widget 自动生成的 base64 编码 payload）。

---

## 用户 Users

### `GET /api/v1/users/:id`
用户公开资料

**Response 200**: `UserResponse`

---

### `GET /api/v1/users/:id/workflows`
用户创建的工作流（公开）。分页。

| Query | 类型 | 默认 |
|-------|------|------|
| page | int | 1 |
| page_size | int | 20 |

---

### `GET /api/v1/users/:id/favorites`
用户收藏（starred 工作流 + favorited Civitai 模型）。如 `private_favorites=true` 且非本人查看则返回空。

| Query | 类型 | 默认 |
|-------|------|------|
| page | int | 1 |
| page_size | int | 20 |

---

## 工作流 Workflows

### `GET /api/v1/workflows`
工作流列表（公开）

| Query | 类型 | 默认 | 说明 |
|-------|------|------|------|
| page | int | 1 | 页码 |
| page_size | int | 20 | 每页数量 (max 50) |
| category | string | - | 分类筛选 |
| search | string | - | 标题/描述搜索 |
| sort | string | newest | newest / popular / liked |

**Response 200**: 分页 `WorkflowResponse`

---

### `POST /api/v1/workflows` 🔒
创建工作流

**Body** (`application/json`):
```json
{
  "title": "string (required, max 256)",
  "description": "string",
  "workflow_json": "string (ComfyUI workflow JSON, required)",
  "cover_url": "string",
  "category": "string",
  "tags": "string",
  "is_public": true,
  "model_refs": [
    {
      "model_name": "string",
      "model_type": "string",
      "node_id": "string",
      "civitai_model_id": 123,
      "civitai_version_id": 456,
	  "civitai_file_id": 789,
	  "file_name": "model.safetensors",
	  "workflow_model_path": "models/loras/model.safetensors",
	  "folder_key": "loras",
	  "sha256": "64-character hex SHA256",
	  "expected_size_bytes": 123456,
      "download_url": "string",
      "preview_url": "string"
    }
  ]
}
```

`model_refs` 可选；如果提供则直接存储，否则从 `workflow_json` 自动解析。

---

### `GET /api/v1/workflows/:id` 🔓
工作流详情（含模型引用）。如果带 token 且已登录，返回 `is_liked` 和 `is_starred`。

**Response 200**: `WorkflowResponse`（见下方数据类型）

---

### `PUT /api/v1/workflows/:id` 🔒
更新工作流（仅作者）

字段同 Create，均为可选，传空字符串不更新。

---

### `DELETE /api/v1/workflows/:id` 🔒
删除工作流（仅作者）

---

## 社交 / 计数 Social

以下操作均会自动更新 `workflows` 表的对应计数器。收藏/取消收藏时会检查是否已存在以避免计数漂移。

### `POST /api/v1/workflows/:id/like` 🔒
点赞。++ `like_count`

### `DELETE /api/v1/workflows/:id/like` 🔒
取消点赞。-- `like_count`（仅当赞存在时）

### `POST /api/v1/workflows/:id/star` 🔒
收藏。++ `star_count`

### `DELETE /api/v1/workflows/:id/star` 🔒
取消收藏。-- `star_count`（仅当收藏存在时）

---

## 评论 Comments

### `GET /api/v1/workflows/:id/comments`
评论列表

| Query | 类型 | 默认 |
|-------|------|------|
| page | int | 1 |
| page_size | int | 20 |

---

### `POST /api/v1/workflows/:id/comments` 🔒
发表评论。++ `comment_count`

**Body** (`application/json`):
```json
{
  "content": "string (required, max 2000)",
  "parent_id": null
}
```

---

### `DELETE /api/v1/workflows/:id/comments/:cid` 🔒
删除评论（仅作者）。-- `comment_count`（仅当行被实际删除时）

---

## Civitai 模型 Models

### `GET /api/v1/models/search`
搜索 Civitai 模型

浏览模式（无 `query`）：直接读本地 SQLite 索引（sub-5ms），无数据时回退到 Civitai API。
搜索模式（有 `query`）：远程 Civitai + 本地 LIKE 并行查询，合并去重按 `downloadCount` 降序。

| Query | 类型 | 说明 |
|-------|------|------|
| query | string | 搜索词 |
| tag | string | 标签 |
| type | string | Checkpoint / LoRA / VAE 等 |
| page | int | 默认 1 |
| limit | int | 默认 20 |

---

### `GET /api/v1/models/:id`
Civitai 模型详情

---

### `GET /api/v1/models/versions/:id`
Civitai 模型版本详情

---

### `POST /api/v1/models/download-manifest` 🔒
按精确的模型、版本和文件 ID 验证 Civitai 工件，并返回安装元数据及解析后的签名下载地址。

```json
{
  "model_id": 123,
  "version_id": 456,
  "file_id": 789
}
```

响应 `data` 包含 `model_id`、`version_id`、`file_id`、`original_name`、`install_name`、`size_bytes`、`sha256`、`folder_key`、`download_url`，签名地址可解析时还包含 `expires_at`。

---

### `POST /api/v1/models/:id/star` 🔒
收藏 Civitai 模型（写入 `civitai_favorites` 表，在个人主页收藏中显示）

### `DELETE /api/v1/models/:id/star` 🔒
取消收藏

### `GET /api/v1/models/:id/starred` 🔒
查询是否已收藏。返回 `{ "starred": true }`

---

## 图片代理 Images

### `GET /api/v1/images/civitai?url=<encoded_url>`
代理并缓存 Civitai 图片。首次请求下载后存于 `image_cache_dir`（MD5 文件名），后续直接返回本地文件。

响应头：`Cache-Control: public, max-age=86400`

| Query | 类型 | 说明 |
|-------|------|------|
| url | string | Civitai 图片完整 URL（必填，需 URL 编码） |

---

## 上传 Upload

### `POST /api/v1/upload` 🔒
文件上传

**Form-data**:
| Field | 说明 |
|-------|------|
| file | 文件 (jpg/jpeg/png/webp/json, max 10MB) |

**Response 200**:
```json
{
  "code": 0,
  "data": {
    "filename": "1_1718000000000.jpg",
    "url": "/uploads/1_1718000000000.jpg",
    "size": 123456
  }
}
```

---

## 工作流预览 Preview

### `GET /api/v1/preview/workflow?data=<base64>`

返回一个 HTML wrapper 页面，嵌入 ComfyUI 前端，以只读模式渲染工作流节点图。

**请求**:

`GET /api/v1/preview/workflow?data=<base64>`

Query 参数:
| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `data` | string | ✅ | Workflow JSON 的 Base64 编码（UTF-8） |
| `backend` | string | 否 | 远程 ComfyUI 后端地址，如 `http://192.168.1.14:8188` |

**返回**: `text/html` — 包装页 HTML，包含工具栏（Run/QueueFront/状态指示）和 iframe

### Remote Backend Connection

包装页通过 `backend` 参数连接远程 ComfyUI 后端：

| 模式 | 触发条件 | 说明 |
|------|---------|------|
| **Proxy** (默认) | `?backend=<url>` | API 调用经 Go 服务器代理，`X-Preview-Backend` 头路由，零 CORS 要求 |
| **Direct** | `?backend=<url>&__direct=1` | 浏览器直连 ComfyUI，需后端启动 `--enable-cors-header` |

预览页内嵌的 ComfyUI 前端通过 `?preview=1` URL 参数启动：
- WebSocket 禁用（无 backend 时）；有 backend 时通过 Go 代理或直连转发
- 无 backend 时所有 API 调用在客户端 Mock
- UI 精简（无 sidebar、tabs、actionbar）
- localStorage 持久化关闭

### Proxy Reverse Proxy

`/preview/*filepath`（`r.Any`）检测 `X-Preview-Backend` 请求头 → `httputil.ReverseProxy` 转发：
- 剥离 `/preview` 前缀，转发请求体、方法、headers 到远程 ComfyUI
- 自动处理 WebSocket 升级（`Upgrade: websocket`）
- 过滤 `content-type`/`host`/`x-preview-backend`，去掉 `__backend` 查询参数
- 服务端日志：`[proxy] POST /prompt → <backend>`

### ComfyUI 前端静态文件

以下端点由预览系统内部使用：

| Method | Path | Description |
|--------|------|-------------|
| GET | `/object_info` | ComfyUI 节点类型定义（JSON，~1.2MB） |
| GET | `/preview/*` | ComfyUI 前端静态文件（JS/CSS/HTML） |
| GET | `/preview/api/object_info` | 代理模式：转发到远程获取；无 backend：本地缓存 |
| GET | `/preview/api/userdata` | 返回 `[]`（mock） |
| GET | `/preview/user.css` | 返回空 CSS |
| GET | `/preview/?preview=1` | 预览模式启动页面 |
| GET | `/system_stats` | 返回 `{"system": {}}`（mock） |
| GET | `/api/experiments` | 返回 `{}`（mock） |
| GET | `/api/queue` | 返回空队列（mock） |
| GET | `/api/history` | 返回 `{}`（mock） |

---

## 数据类型

### UserResponse
```json
{
  "id": 1,
  "username": "test",
  "email": "test@example.com",
  "email_verified": true,
  "avatar_url": "/avatars/1.png",
  "bio": "",
  "role": "user",
  "private_favorites": false,
  "preferred_language": "en"
}
```

### WorkflowResponse
```json
{
  "id": 1,
  "user": { ... },
  "title": "My Workflow",
  "description": "...",
  "workflow_json": "...",
  "cover_url": "/uploads/1_xxx.png",
  "category": "text-to-image",
  "tags": "sd, lora",
  "is_public": true,
  "view_count": 42,
  "like_count": 5,
  "star_count": 3,
  "comment_count": 7,
  "is_liked": false,
  "is_starred": true,
  "model_refs": [
    {
      "id": 1,
      "civitai_model_id": 123,
      "civitai_version_id": 456,
	  "civitai_file_id": 789,
	  "file_name": "model.safetensors",
	  "workflow_model_path": "models/loras/model.safetensors",
	  "folder_key": "loras",
	  "sha256": "...",
	  "expected_size_bytes": 123456,
      "model_name": "Animagine XL 4.0",
      "model_type": "Checkpoint",
      "download_url": "https://civitai.com/models/123",
      "preview_url": "https://image.civitai.com/...",
      "node_id": "3"
    }
  ],
  "created_at": "2026-01-01T00:00:00Z",
  "updated_at": "2026-01-01T00:00:00Z"
}
```

### CommentResponse
```json
{
  "id": 1,
  "user": { "id": 1, "username": "test", ... },
  "content": "Nice workflow!",
  "parent_id": null,
  "created_at": "2026-01-01T00:00:00Z"
}
```
