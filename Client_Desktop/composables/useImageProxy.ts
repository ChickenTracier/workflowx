export function useImageProxy() {
  const config = useRuntimeConfig()
  const base = config.public.apiBase

  function proxyUrl(url: string | undefined | null): string {
    if (!url) return ''
    const u = url.trim()
    if (!u || u.startsWith('data:') || u.startsWith('/')) return u
    if (u.includes('/api/v1/images/civitai')) return u

    if (u.startsWith('https://image.civitai.com/')) {
      const path = u.slice('https://image.civitai.com/'.length)
      const parts = path.split('/')
      if (parts.length >= 3) {
        const filename = parts[parts.length - 1]
        const fileid = parseInt(filename, 10)
        if (!isNaN(fileid)) {
          const imgUUID = parts.slice(0, -2).join('/')
          return `${base}/images/civitai?uuid=${encodeURIComponent(imgUUID)}&fileid=${fileid}`
        }
      }
    }

    return `${base}/images/civitai?url=${encodeURIComponent(u)}`
  }

  return { proxyUrl }
}
