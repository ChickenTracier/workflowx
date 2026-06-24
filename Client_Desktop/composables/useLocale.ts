import zh from '~/locales/zh'
import en from '~/locales/en'

export const packs: Record<string, any> = { zh, en }

export const locale = ref<string>('en')

function setLocale(lang: string) {
  if (packs[lang]) {
    locale.value = lang
    if (import.meta.client) {
      localStorage.setItem('locale', lang)
    }
  }
}

function t(key: string): string {
  const pack = packs[locale.value]
  if (!pack) return key
  const keys = key.split('.')
  let val: any = pack
  for (const k of keys) {
    if (val == null) return key
    val = val[k]
  }
  return val ?? key
}

function initLocale() {
  if (import.meta.client) {
    const stored = localStorage.getItem('locale')
    if (stored && packs[stored]) {
      locale.value = stored
      return
    }
    try {
      const nav = navigator.language?.toLowerCase() || ''
      if (nav.startsWith('zh')) {
        locale.value = 'zh'
      }
    } catch { /* SSR guard */ }
  }
}

export function useLocale() {
  return { locale, t, setLocale, initLocale }
}

export function translateServerError(msg: string): string | null {
  const pack = packs[locale.value]
  if (!pack?.serverErrors) return null
  return pack.serverErrors[msg] || null
}
