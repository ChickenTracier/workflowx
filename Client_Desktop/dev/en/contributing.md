# Contributing

## How to Contribute

1. Fork → feature branch
2. Make changes
3. Test locally
4. Submit PR

::: warning Repository
Repo links are `https://example.com/`. Replace with actual URLs.
:::

## Build Verification

```bash
cd Server && go build -tags noswagger ./... && go test ./... -v
cd frontend && pnpm build
cd Client_Desktop && npm run build:all
```

## Commit Convention

- **feat:** New feature
- **fix:** Bug fix
- **docs:** Documentation
- **chore:** Build/tools

## Testing Requirements

- Backend API changes → update `Server/API.md`
- Frontend component changes → ensure i18n keys added
- Preview system changes → verify Pure/Proxy/Direct modes
- Doc changes → run `npm run build:docs` to verify no dead links
