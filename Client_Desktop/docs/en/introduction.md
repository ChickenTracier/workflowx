# Introduction

WorkflowX is a ComfyUI workflow sharing platform. Browse community workflows, preview node graphs, and connect to remote ComfyUI backends for execution.

## Features

### Workflow Management

- **Browse & Search** — Explore community-shared workflows with category filtering and keyword search
- **Like & Favorite** — Like workflows and save favorites to your personal list
- **Comments** — Comment on workflows and interact with other users
- **Model References** — Auto-parses Checkpoint, LoRA, VAE and 30+ node types, linking to Civitai model pages

### Model Browser

- **Civitai Proxy** — Server-side API key proxy for Civitai with SQLite cache and search index
- **Model Favorites** — Save Civitai models to your favorites
- **Image Proxy** — Server-side image caching with MD5 keys, protecting original URLs

### Workflow Preview

- **Node Graph Rendering** — Full LiteGraph canvas with pan and zoom
- **Pure Preview** — Read-only graph viewing, no backend required
- **Proxy Mode** — Route through Go server to remote ComfyUI, zero CORS requirements
- **Direct Mode** — Browser connects directly to local ComfyUI (requires `--enable-cors-header`)

### Account System

- **Email Registration** — SMTP verification code
- **JWT Auth** — Stateless authentication
- **ALTCHA** — Self-hosted PoW CAPTCHA (PBKDF2/SHA-256), zero external API calls
- **Profile** — View your workflows and favorites
- **Privacy** — One-click toggle for private favorites

[View FAQ →](/faq)
