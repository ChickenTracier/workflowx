# Configuration

## config.yaml

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  mode: "release"
  auto_restart: true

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

altcha:
  enabled: true
  complexity: 100000

civitai:
  api_key: ""
  enable_cache: true
  cache_ttl: 3600

upload:
  dir: "data/uploads"
  avatar_dir: "data/avatars"
```

## Key Fields

| Field | Purpose |
|-------|---------|
| `jwt.secret` | Must be changed in production |
| `smtp.*` | Verification email config |
| `civitai.api_key` | Civitai API key |
| `server.auto_restart` | Auto-restart on config change |
