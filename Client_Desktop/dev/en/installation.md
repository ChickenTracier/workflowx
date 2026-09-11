# Installation

## Clone

```bash
git clone https://example.com/backend-repo
git clone https://example.com/frontend-repo
cd backend-repo
git submodule update --init --recursive
```

## Backend

```bash
cd Server
cp config.yaml.example config.yaml
# Edit: MySQL, SMTP, Civitai API Key, JWT Secret

mysql -u root -p -e "CREATE DATABASE wf CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"

go run ./cmd/server/ -config config.yaml
```

GORM AutoMigrate creates tables on first run.

## ComfyUI Frontend

```bash
cd frontend
pnpm install
pnpm build
# Copy to Server: cp -r dist/* ../Server/preview/static/
```

## Nuxt Frontend

```bash
cd Client_Desktop
npm install
npm run dev          # dev mode with docs hot-reload
npm run build:all    # production build
```

## Vitepress Docs

```bash
npm run docs:dev          # user docs
npm run docs:dev:dev      # developer docs
```
