# 安装

## 克隆仓库

```bash
git clone https://example.com/backend-repo
git clone https://example.com/frontend-repo
cd backend-repo
git submodule update --init --recursive
```

## 后端

```bash
cd Server
cp config.yaml.example config.yaml
# 编辑 config.yaml：MySQL、SMTP、Civitai API Key、JWT Secret

# 创建数据库
mysql -u root -p -e "CREATE DATABASE wf CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"

# 启动
go run ./cmd/server/ -config config.yaml
```

GORM AutoMigrate 首次启动自动建表。

## 前端子模块（ComfyUI）

```bash
cd frontend
pnpm install
pnpm build

# 复制到 Server 目录
# Windows:
Remove-Item -Recurse -Force ../Server/preview/static
Copy-Item -Recurse -Force dist/* ../Server/preview/static/
```

## Nuxt 前端

```bash
cd Client_Desktop
npm install
npm run dev          # 开发模式（含文档热重载）
npm run build:all    # 生产构建（文档 + Nuxt）
```

## Vitepress 文档

```bash
cd Client_Desktop
npm run docs:dev          # 用户文档
npm run docs:dev:dev      # 开发者文档
```

`npm run dev` 已通过 `concurrently` 同时启动 Nuxt + 两个文档服务。
