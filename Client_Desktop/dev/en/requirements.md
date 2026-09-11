# Requirements

| Tool | Version | Purpose |
|------|---------|---------|
| Go | 1.21+ | Backend server |
| Node.js | 18+ | Nuxt frontend + Vitepress docs |
| pnpm | 9+ | ComfyUI frontend submodule |
| MySQL | 8.0+ | Primary database |
| ComfyUI | latest | Local workflow execution |

## External Services

| Service | Purpose |
|---------|---------|
| SMTP | Verification email delivery |
| Civitai API Key | Model search and download proxy |
| ComfyUI (`--enable-cors-header`) | Required for Direct mode |
