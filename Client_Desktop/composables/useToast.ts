import { translateServerError, useLocale } from './useLocale'

interface Toast {
  id: number
  type: 'success' | 'error'
  message: string
}

const toasts = ref<Toast[]>([])
let nextId = 0

function sanitize(msg: string): string {
  return msg
    .replace(/https?:\/\/[^\s]+/gi, '[URL]')
    .replace(/\/api\/v1\/[^\s]*/gi, '[...]')
}

function addToast(type: Toast['type'], message: string) {
  const id = nextId++
  toasts.value.push({ id, type, message: sanitize(message) })
  setTimeout(() => { dismiss(id) }, 5000)
}

function dismiss(id: number) {
  toasts.value = toasts.value.filter(t => t.id !== id)
}

export function useToast() {
  const { locale } = useLocale()
  return {
    toasts: readonly(toasts),
    success: (msg: string) => addToast('success', msg),
    error: (msg: string, code?: number) => {
      const lower = msg.toLowerCase()
      if (lower.includes('civitai') || lower.includes('upstream returned')
        || lower.includes('fetch image failed') || lower.includes('create request failed')
        || lower.includes('read image failed')) {
        msg = 'Internal error'
      }
      const translated = translateServerError(msg, locale.value) || msg
      const display = code ? `${translated} [${code}]` : translated
      addToast('error', display)
    },
    dismiss,
  }
}
