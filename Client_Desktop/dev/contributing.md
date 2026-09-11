# 改进指南

## 如何贡献

1. Fork 仓库 → 创建 feature 分支
2. 修改代码
3. 本地测试
4. 提交 PR

::: warning 仓库地址
仓库链接为 `https://example.com/`，请替换为实际地址。
:::

## 构建验证

### 后端
```bash
cd Server
go build -tags noswagger ./...
go test ./... -v
```

### ComfyUI 前端
```bash
cd frontend
pnpm build
```

### Nuxt 前端
```bash
cd Client_Desktop
npm run build:all
```

## 提交规范

- **feat:** 新功能
- **fix:** 修复
- **docs:** 文档更新
- **chore:** 构建/工具

## 测试要求

- 后端 API 变更需更新 `Server/API.md`
- 前端组件变更需确认 i18n key 已添加
- 预览系统变更需验证纯预览 / Proxy / Direct 三种模式
- 文档变更运行 `npm run docs:build` 确认无死链接
