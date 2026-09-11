# 前置要求

## 环境

| 工具 | 版本 | 用途 |
|------|------|------|
| Go | 1.21+ | 后端服务 |
| Node.js | 18+ | Nuxt 前端 + Vitepress 文档 |
| pnpm | 9+ | ComfyUI 前端子模块 |
| MySQL | 8.0+ | 主数据库 |
| ComfyUI | 最新 | 本地运行工作流 |

## 外部服务

| 服务 | 说明 |
|------|------|
| SMTP | 发送验证码邮件 |
| Civitai API Key | 模型搜索和下载代理 |
| ComfyUI (`--enable-cors-header`) | Direct 模式直连需要 |
