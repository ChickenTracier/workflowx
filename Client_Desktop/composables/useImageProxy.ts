export function useImageProxy() {
  const config = useRuntimeConfig()
  const base = config.public.apiBase

  function proxyUrl(url: string | undefined | null): string {
    if (!url) return ''
    const u = url.trim()
    if (!u || u.startsWith('data:') || u.startsWith('/')) return u
    if (u.includes('/api/v1/images/civitai')) return u
    return `${base}/images/civitai?url=${encodeURIComponent(u)}`
  }

  return { proxyUrl }
}
