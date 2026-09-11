# FAQ

## Workflows

### How to upload a workflow?

1. Login and click **Upload** in the navbar
2. Drag & drop a ComfyUI `.json` file
3. The system auto-detects model nodes (Checkpoint, LoRA, VAE, etc.)
4. Fill in title, description, category, and tags
5. Optionally upload a cover image
6. Click **Upload Workflow**

### How to download others' workflows?

Click **Download** on the workflow detail page, save the `.json`, drag into ComfyUI.

### How are model references matched?

The parser scans model node types (30+) in the workflow JSON, extracts model names, and searches Civitai API for matches.

---

## Preview

### How to use the workflow preview?

Hover over the cover image on the detail page. A **Preview Graph** button appears at the top-left. Supports mouse pan and scroll zoom. Click `⛶` to expand fullscreen. **Read-only** — no execution.

### Differences from ComfyUI?

| Feature | Preview | ComfyUI |
|---------|---------|---------|
| Node graph | ✅ LiteGraph | ✅ LiteGraph |
| Edit nodes | ❌ | ✅ |
| Run workflow | Requires backend | ✅ |
| View results | Requires backend | ✅ |

---

## Remote Connection

### How to connect my local ComfyUI?

1. In preview, select **Direct** mode
2. Enter `http://127.0.0.1:8188`, click **Connect**

::: warning Prerequisite
ComfyUI must be started with `--enable-cors-header`:
```bash
python main.py --enable-cors-header
```
:::

### Direct vs Proxy?

| Mode | Use case | CORS | Status |
|------|---------|------|--------|
| **Direct** | Local / LAN | Required | ✅ Real-time |
| **Proxy** | Remote relay | None | ⚠ May lag |

- Local: `127.0.0.1` + Direct
- LAN: `192.168.x.x` + Direct
- Remote: `https://example.com:8188` + Proxy

### Why does Direct mode show CORS errors?

Ensure ComfyUI is started with `--enable-cors-header`.

### Why is 127.0.0.1 blocked on HTTPS?

Chrome's **Private Network Access** blocks loopback from HTTPS public sites. Use `127.0.0.2` instead (requires ComfyUI to bind `0.0.0.0`).

### Missing models?

Referenced models must exist in the remote ComfyUI's `models/` directory. Install via ComfyUI Manager or download from Civitai.

---

## Account

### Didn't receive verification email?

- Check spam folder
- Click **Resend code** on the verification page
- If wrong email, register again

### How to protect privacy?

**Settings** → Enable **Private Favorites**. Your favorites won't be visible to others.
