import zh from '~/locales/zh'
import en from '~/locales/en'

export const packs: Record<string, any> = { zh, en }

const modelTypeKeys: Record<string, string> = {
  checkpoint: 'Checkpoint',
  textualinversion: 'TextualInversion',
  hypernetwork: 'Hypernetwork',
  aestheticgradient: 'AestheticGradient',
  lora: 'LORA',
  locon: 'LoCon',
  dora: 'DoRA',
  controlnet: 'Controlnet',
  upscaler: 'Upscaler',
  motionmodule: 'MotionModule',
  vae: 'VAE',
  poses: 'Poses',
  wildcards: 'Wildcards',
  workflows: 'Workflows',
  detection: 'Detection',
  other: 'Other',
}

export function useLocale() {
  const localeCookie = useCookie<string | null>('locale', { maxAge: 31536000, sameSite: 'lax' })
  const locale = useState<string>('locale', () => {
    if (localeCookie.value && packs[localeCookie.value]) return localeCookie.value
    if (import.meta.server) {
      return useRequestHeader('accept-language')?.toLowerCase().startsWith('zh') ? 'zh' : 'en'
    }
    return navigator.language?.toLowerCase().startsWith('zh') ? 'zh' : 'en'
  })

  function setLocale(lang: string) {
    if (!packs[lang]) return
    locale.value = lang
    localeCookie.value = lang
    if (import.meta.client) localStorage.setItem('locale', lang)
  }

  function initLocale() {
    if (!import.meta.client || localeCookie.value) return
    const stored = localStorage.getItem('locale')
    setLocale(stored && packs[stored] ? stored : locale.value)
  }

  function t(key: string): string {
    const pack = packs[locale.value]
    if (!pack) return key
    let val: any = pack
    for (const k of key.split('.')) {
      if (val == null) return key
      val = val[k]
    }
    return val ?? key
  }

  function modelTypeInfo(type: string | undefined | null) {
    const raw = type?.trim()
    const key = raw && modelTypeKeys[raw.toLowerCase()]
    if (!raw || !key) {
      const label = raw || t('models.unknown')
      return { label, english: label, summary: '' }
    }
    const localized = packs[locale.value]?.modelTypes?.[key]
    const english = packs.en.modelTypes[key]
    return {
      label: localized?.label || raw,
      english: english?.label || raw,
      summary: localized?.summary || '',
    }
  }

  return { locale, t, setLocale, initLocale, modelTypeInfo }
}

export function translateServerError(msg: string, lang: string): string | null {
  const pack = packs[lang]
  if (!pack?.serverErrors) return null
  return pack.serverErrors[msg] || null
}
