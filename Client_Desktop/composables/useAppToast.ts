import { translateServerError, useLocale } from './useLocale'

function sanitize(msg: string): string {
  return msg
    .replace(/https?:\/\/[^\s]+/gi, '[URL]')
    .replace(/\/api\/v1\/[^\s]*/gi, '[...]')
}

export function useAppToast() {
  const { locale } = useLocale()
  const toast = useToast()

  return {
    success: (msg: string) => toast.add({
      title: sanitize(msg),
      color: 'success',
      icon: 'i-lucide-circle-check',
    }),
    error: (msg: string, code?: number) => {
      const lower = msg.toLowerCase()
      if (lower.includes('civitai') || lower.includes('upstream returned')
        || lower.includes('fetch image failed') || lower.includes('create request failed')
        || lower.includes('read image failed')) {
        msg = 'Internal error'
      }
      const translated = translateServerError(msg, locale.value) || msg
      const display = code ? `${translated} [${code}]` : translated
      toast.add({
        title: sanitize(display),
        color: 'error',
        icon: 'i-lucide-circle-alert',
      })
    },
  }
}
