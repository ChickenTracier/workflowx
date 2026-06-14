# WF Server API 文档

**Base URL**: `http://localhost:8080/api/v1`

Swagger UI: `http://localhost:8080/swagger/index.html`

---

## 认证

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

### `GET /api/v1/auth/me`
获取当前登录用户信息

**Header**: `Authorization: Bearer <access_token>`

**Response 200**:
```json
{
  "code": 0,
  "data": {
    "id": 1,
    "username": "test",
    "email": "test@example.com",
    "email_verified": true,
    "avatar_url": "",
    "bio": "",
    "role": "user"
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

## 工作流

### `GET /api/v1/workflows`
工作流列表（公开）

| Query | 类型 | 默认 | 说明 |
|-------|------|------|------|
| page | int | 1 | 页码 |
| page_size | int | 20 | 每页数量 (max 50) |
| category | string | - | 分类筛选 |
| search | string | - | 标题/描述搜索 |
| sort | string | newest | newest / popular / liked |

**Response 200**:
```json
{
  "code": 0,
  "data": {
    "list": [],
    "total": 0,
    "page": 1,
    "page_size": 20,
    "total_pages": 0
  }
}
```

---

### `POST /api/v1/workflows`
创建工作流

**Header**: `Authorization: Bearer <access_token>`

**Body** (`application/json`):
```json
{
  "title": "string (required, max 256)",
  "description": "string",
  "workflow_json": "string (ComfyUI workflow JSON, required)",
  "cover_url": "string",
  "category": "string",
  "tags": "string",
  "is_public": true
}
```

---

### `GET /api/v1/workflows/:id`
工作流详情（含模型引用）

---

### `PUT /api/v1/workflows/:id`
更新工作流（仅作者）

**Header**: `Authorization: Bearer <access_token>`

Body 同 Create，字段均为可选，传空字符串不更新。

---

### `DELETE /api/v1/workflows/:id`
删除工作流（仅作者）

**Header**: `Authorization: Bearer <access_token>`

---

## 社交

### `POST /api/v1/workflows/:id/like`
点赞

### `DELETE /api/v1/workflows/:id/like`
取消点赞

### `POST /api/v1/workflows/:id/star`
收藏

### `DELETE /api/v1/workflows/:id/star`
取消收藏

---

## 评论

### `GET /api/v1/workflows/:id/comments`
评论列表

| Query | 类型 | 默认 |
|-------|------|------|
| page | int | 1 |
| page_size | int | 20 |

---

### `POST /api/v1/workflows/:id/comments`
发表评论

**Header**: `Authorization: Bearer <access_token>`

**Body** (`application/json`):
```json
{
  "content": "string (required, max 2000)",
  "parent_id": null
}
```

---

### `DELETE /api/v1/workflows/:id/comments/:cid`
删除评论（仅作者）

**Header**: `Authorization: Bearer <access_token>`

---

## Civitai 模型

### `GET /api/v1/models/search`
搜索 Civitai 模型（API 代理）

| Query | 类型 | 说明 |
|-------|------|------|
| query | string | 搜索词 |
| tag | string | 标签 |
| type | string | Checkpoint / LoRA / VAE 等 |
| page | int | 默认 1 |
| limit | int | 默认 20 |

---

### `GET /api/v1/models/:id`
获取 Civitai 模型详情

---

### `GET /api/v1/models/versions/:id`
获取 Civitai 模型版本详情

---

### `GET /api/v1/models/download/:versionId`
获取模型下载链接（302 重定向到实际下载地址）

服务端持 API Key 请求 Civitai 下载接口，获取最终下载 URL 后 302 跳转。

---

## 上传

### `POST /api/v1/upload`
文件上传

**Header**: `Authorization: Bearer <access_token>`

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

## 错误码

| Code | 说明 |
|------|------|
| 0 | 成功 |
| 40000 | 参数无效 |
| 40100 | 未认证 |
| 40101 | Token 过期 |
| 40300 | 无权限 |
| 40400 | 资源不存在 |
| 40900 | 资源冲突 |
| 50000 | 服务端错误 |
| 50001 | 数据库错误 |
