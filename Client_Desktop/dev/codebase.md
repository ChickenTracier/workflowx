# 代码结构

## 后端 `Server/`

```
Server/
├── cmd/server/main.go          # 入口
├── internal/
│   ├── config/                  # Viper 配置 + 热重载
│   ├── handler/                 # HTTP 处理器
│   │   ├── auth.go              # 注册/登录/验证
│   │   ├── workflow.go          # 工作流 CRUD
│   │   ├── civitai.go           # Civitai 代理
│   │   ├── preview.go           # 预览系统 + ProxyToBackend
│   │   ├── user.go              # 用户资料
│   │   └── ...
│   ├── middleware/               # CORS + JWT Auth
│   ├── model/                   # GORM 模型定义
│   ├── repository/              # 数据库操作
│   ├── router/                  # 路由定义
│   └── service/                 # 业务逻辑
├── preview/
│   ├── static/                  # ComfyUI 前端构建输出
│   └── object_info.json         # 节点类型缓存
└── config.yaml
```

## 前端 `Client_Desktop/`

```
Client_Desktop/
├── pages/                  # Nuxt 路由页面
├── components/             # Vue 组件
│   └── WorkflowPreview.vue # 预览核心组件
├── composables/            # API client + i18n
├── locales/                # en.ts / zh.ts
├── docs/                   # Vitepress 文档
│   ├── zh/                 # 用户文档（中文）
│   ├── en/                 # 用户文档（英文）
│   └── dev/                # 开发者文档
└── server/routes/docs.ts   # 文档服务 Nitro handler
```

## 前端子模块 `frontend/`

```
frontend/
└── src/
    ├── scripts/api.ts           # fetchApi + axios 拦截器
    ├── base/previewMode.ts      # isPreviewMode / getPreviewBackend
    ├── index.html               # fetch interceptor
    └── components/graph/
        └── GraphCanvas.vue      # 预览 UI 精简
```

## 关键文件速查

| 功能 | 文件 | 行 |
|------|------|----|
| 反向代理 | `Server/internal/handler/preview.go` | `ProxyToBackend` |
| Wrapper 注入 | `Server/internal/handler/preview.go` | `PreviewWorkflow` |
| 模式路由 | `frontend/src/scripts/api.ts` | `fetchApi` / `apiURL` |
| 请求头策略 | `frontend/src/scripts/api.ts` | `Comfy-User` / `X-Preview-Backend` |
| fetch 拦截 | `frontend/src/index.html` | `interceptor` |
| 预览连接 | `Client_Desktop/components/WorkflowPreview.vue` | `connect` |
| 执行监听 | `Server/internal/handler/preview.go` | `registerExecEvents` |
