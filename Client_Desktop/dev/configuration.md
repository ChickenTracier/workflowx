# 配置

## config.yaml

```yaml
server:
  host: "0.0.0.0"        # 监听地址
  port: 8080
  mode: "release"
  auto_restart: true      # 配置变化自动重启

jwt:
  secret: "your-key"
  access_expire: 24h

database:
  host: "localhost"
  port: 3306
  user: "root"
  password: ""
  name: "wf"

smtp:
  host: "smtp.example.com"
  port: 587
  user: ""
  password: ""
  from: "WorkflowX"

altcha:
  enabled: true
  complexity: 100000
  expire: 300

civitai:
  api_key: ""
  enable_cache: true
  cache_ttl: 3600
  enable_proxy: true
  image_cache_dir: "data/images"

upload:
  dir: "data/uploads"
  avatar_dir: "data/avatars"
  max_size: 10

security:
  redirect_enabled: false
  redirect_url: ""
```

## 关键字段

| 字段 | 说明 |
|------|------|
| `jwt.secret` | JWT 签名密钥，生产环境务必修改 |
| `smtp.*` | 发送验证邮件的 SMTP 配置 |
| `civitai.api_key` | Civitai API 密钥，用于搜索和下载 |
| `altcha.complexity` | PBKDF2 迭代次数，越大越安全但越慢 |
| `server.auto_restart` | 修改 host/port/mode 后自动重启 |
