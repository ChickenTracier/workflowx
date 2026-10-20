<script setup lang="ts">
import type { DropdownMenuItem } from '@nuxt/ui'

import { useLocale } from '~/composables/useLocale'

const { locale, t, setLocale } = useLocale()
const colorMode = useColorMode()
const appConfig = useAppConfig()
const api = useAPI()
const toast = useAppToast()
const token = useCookie('token')
const user = ref<any>(null)
const languageSaving = ref(false)
const config = useRuntimeConfig()
const comfy = useComfyConnection()
const downloads = useComfyDownloads()
const { visibleTasks, activeCount } = downloads

const themes = computed(() => [
  { label: t('appearance.light'), value: 'light', icon: 'i-lucide-sun' },
  { label: t('appearance.dark'), value: 'dark', icon: 'i-lucide-moon' },
  { label: t('appearance.system'), value: 'system', icon: 'i-lucide-monitor' },
])

const primaryColors = [
  { label: 'Red', value: 'red', class: 'bg-red-500' },
  { label: 'Orange', value: 'orange', class: 'bg-orange-500' },
  { label: 'Amber', value: 'amber', class: 'bg-amber-500' },
  { label: 'Green', value: 'green', class: 'bg-green-500' },
  { label: 'Emerald', value: 'emerald', class: 'bg-emerald-500' },
  { label: 'Teal', value: 'teal', class: 'bg-teal-500' },
  { label: 'Cyan', value: 'cyan', class: 'bg-cyan-500' },
  { label: 'Sky', value: 'sky', class: 'bg-sky-500' },
  { label: 'Blue', value: 'blue', class: 'bg-blue-500' },
  { label: 'Indigo', value: 'indigo', class: 'bg-indigo-500' },
  { label: 'Violet', value: 'violet', class: 'bg-violet-500' },
  { label: 'Purple', value: 'purple', class: 'bg-purple-500' },
  { label: 'Fuchsia', value: 'fuchsia', class: 'bg-fuchsia-500' },
  { label: 'Pink', value: 'pink', class: 'bg-pink-500' },
  { label: 'Rose', value: 'rose', class: 'bg-rose-500' },
]
const primaryColorCookie = useCookie<string>('primary-color', { default: () => 'violet', maxAge: 31536000, sameSite: 'lax' })
const primaryColor = computed(() => primaryColors.some(color => color.value === primaryColorCookie.value) ? primaryColorCookie.value : 'violet')
appConfig.ui.colors.primary = primaryColor.value

const languages = computed(() => [
  { label: t('appearance.languageEn'), value: 'en' },
  { label: t('appearance.languageZh'), value: 'zh' },
])

const avatarSrc = computed(() => {
  const url = user.value?.avatar_url
  if (!url) return undefined
  if (url.startsWith('http')) return url
  const serverBase = config.public.apiBase.replace(/\/api\/v1$/, '')
  return serverBase + (url.startsWith('/') ? url : `/${url}`).replace(/\/Avatars\//i, '/avatars/')
})

const navItems = computed<DropdownMenuItem[]>(() => [
  { label: t('nav.models'), icon: 'i-lucide-box', to: '/models' },
  { label: t('nav.workflows'), icon: 'i-lucide-workflow', to: '/workflows' },
  { label: t('playground.title'), icon: 'i-lucide-panels-top-left', to: '/playground' },
  { label: 'Docs', icon: 'i-lucide-book-open', to: '/docs/' },
  { label: 'Dev', icon: 'i-lucide-code-xml', to: '/dev/' },
])

const userItems = computed<DropdownMenuItem[][]>(() => [
  [{ label: user.value?.username, type: 'label' }],
  [
    { label: user.value?.username, icon: 'i-lucide-user', to: `/users/${user.value?.id}` },
    { label: t('nav.settings'), icon: 'i-lucide-settings', to: '/settings' },
  ],
  [{ label: t('nav.logout'), icon: 'i-lucide-log-out', color: 'error', onSelect: logout }],
])

async function fetchUser() {
  if (!token.value) {
    user.value = null
    return
  }
  try {
    const res = await api.me()
    if (res.code === 0) {
      user.value = res.data
      if (res.data.preferred_language) setLocale(res.data.preferred_language)
    } else {
      token.value = null
      user.value = null
    }
  } catch {
    token.value = null
    user.value = null
  }
}

async function setLanguage(lang: string) {
  if (lang === locale.value || languageSaving.value) return
  const previous = locale.value
  setLocale(lang)
  if (!token.value) return
  languageSaving.value = true
  try {
    const res = await api.updateSettings({ preferred_language: lang })
    if (res.code !== 0) throw new Error(res.message)
    user.value = res.data
  } catch (e: any) {
    setLocale(previous)
    toast.error(e.message || t('appearance.languageSaveFailed'))
  } finally {
    languageSaving.value = false
  }
}

function setPrimaryColor(color: string) {
  if (!primaryColors.some(item => item.value === color)) return
  primaryColorCookie.value = color
  appConfig.ui.colors.primary = color
}

function logout() {
  token.value = null
  user.value = null
  navigateTo('/')
}

function formatBytes(bytes: number) {
  if (!bytes) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB']
  const unit = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1)
  return `${(bytes / 1024 ** unit).toFixed(unit ? 1 : 0)} ${units[unit]}`
}

async function retryDownload(task: any) {
  try {
    if (!task.model_id || !task.version_id || !task.file_id) throw new Error('Download source is unavailable')
    await downloads.dismiss(task)
    await downloads.enqueueManifest({
      model_id: task.model_id,
      version_id: task.version_id,
      file_id: task.file_id,
      filename: task.filename,
      folder_key: task.folder_key,
      context_id: task.context_id,
      bindings: task.bindings,
    })
  } catch (e: any) {
    toast.error(e.message || t('errors.downloadFailed'))
  }
}

async function cancelDownload(task: any) {
  try {
    await downloads.cancel(task)
  } catch (e: any) {
    toast.error(e.message || t('errors.downloadFailed'))
  }
}

watch(token, fetchUser, { immediate: true })
</script>

<template>
  <header class="sticky top-0 z-50 border-b border-default bg-default/85 backdrop-blur-xl">
    <div class="mx-auto flex h-16 max-w-7xl items-center gap-3 px-4">
      <NuxtLink to="/" class="group flex shrink-0 items-center gap-2" aria-label="WorkflowX">
        <span class="grid size-9 place-items-center rounded-xl bg-primary text-white shadow-lg shadow-primary/20 transition-transform group-hover:-rotate-3">
          <UIcon name="i-lucide-workflow" class="size-5" />
        </span>
        <span class="hidden text-lg font-semibold tracking-tight sm:block">Workflow<span class="text-primary">X</span></span>
      </NuxtLink>

      <nav class="hidden items-center gap-1 md:flex" aria-label="Primary navigation">
        <UButton v-for="item in navItems" :key="String(item.label)" :to="item.to" :label="item.label" color="neutral" variant="ghost" />
      </nav>

      <div class="ml-auto w-auto sm:w-full sm:max-w-xs lg:max-w-sm">
        <AppSearch />
      </div>

      <UPopover :content="{ align: 'end', sideOffset: 8 }">
        <UButton color="neutral" variant="ghost" :aria-label="t('downloads.title')" class="relative">
          <UIcon name="i-lucide-download" class="size-5" />
          <span v-if="activeCount" class="absolute -top-0.5 -right-0.5 grid min-w-4 rounded-full bg-primary px-1 text-[10px] leading-4 text-white">{{ activeCount }}</span>
          <span class="absolute right-1 bottom-1 size-2 rounded-full ring-2 ring-default" :class="comfy.connected.value && comfy.connectionMode.value === 'direct' ? 'bg-success' : 'bg-dimmed'" />
        </UButton>

        <template #content>
          <div class="w-80 max-w-[calc(100vw-2rem)] p-4">
            <div class="mb-3 flex items-center justify-between gap-3">
              <p class="font-semibold text-highlighted">{{ t('downloads.title') }}</p>
              <UBadge :color="comfy.connected.value && comfy.connectionMode.value === 'direct' ? 'success' : 'neutral'" variant="soft">
                {{ comfy.connected.value && comfy.connectionMode.value === 'direct' ? t('downloads.connected') : t('downloads.disconnected') }}
              </UBadge>
            </div>
            <p v-if="!visibleTasks.length" class="py-5 text-center text-sm text-muted">{{ t('downloads.empty') }}</p>
            <div v-else class="max-h-96 space-y-3 overflow-y-auto">
              <div v-for="task in visibleTasks" :key="task.id" class="rounded-lg border border-default p-3">
                <div class="flex items-start justify-between gap-2">
                  <p class="min-w-0 truncate text-sm font-medium text-highlighted" :title="task.filename">{{ task.filename }}</p>
                  <UBadge :color="task.status === 'failed' ? 'error' : 'neutral'" variant="soft" size="sm">{{ t(`downloads.status.${task.status}`) }}</UBadge>
                </div>
                <UProgress v-if="task.status !== 'failed'" :model-value="task.total ? Math.min(100, task.bytes / task.total * 100) : undefined" size="sm" class="mt-2" />
                <p v-if="task.status === 'failed'" class="mt-2 text-xs text-error">{{ task.error || t('downloads.failed') }}</p>
                <div class="mt-2 flex items-center justify-between gap-2 text-xs text-muted">
                  <span>{{ formatBytes(task.bytes) }}<template v-if="task.total"> / {{ formatBytes(task.total) }}</template><template v-if="task.speed"> · {{ formatBytes(task.speed) }}/s</template></span>
                  <div class="flex shrink-0 gap-1">
                    <UButton v-if="task.status === 'failed'" :label="t('downloads.retry')" color="neutral" variant="ghost" size="xs" @click="retryDownload(task)" />
                    <UButton v-if="task.status === 'failed'" icon="i-lucide-x" color="neutral" variant="ghost" size="xs" square :aria-label="t('downloads.dismiss')" @click="downloads.dismiss(task)" />
                    <UButton v-else :label="t('downloads.cancel')" color="error" variant="ghost" size="xs" @click="cancelDownload(task)" />
                  </div>
                </div>
              </div>
            </div>
          </div>
        </template>
      </UPopover>

      <UPopover :content="{ align: 'end', sideOffset: 8 }">
        <UButton icon="i-lucide-palette" color="neutral" variant="ghost" :aria-label="t('appearance.title')" />

        <template #content>
          <div class="w-72 space-y-4 p-4">
            <div>
              <p class="mb-2 text-xs font-medium text-muted">
                {{ t('appearance.theme') }}
              </p>
              <div class="grid grid-cols-3 gap-1">
                <UButton
                  v-for="theme in themes"
                  :key="theme.value"
                  :label="theme.label"
                  :icon="theme.icon"
                  :color="colorMode.preference === theme.value ? 'primary' : 'neutral'"
                  :variant="colorMode.preference === theme.value ? 'soft' : 'ghost'"
                  class="justify-center"
                  @click="colorMode.preference = theme.value"
                />
              </div>
            </div>

            <div class="border-t border-default pt-4">
              <p class="mb-3 text-xs font-medium text-muted">
                {{ t('appearance.primaryColor') }}
              </p>
              <div class="grid grid-cols-8 gap-2">
                <UTooltip v-for="color in primaryColors" :key="color.value" :text="color.label">
                  <button
                    type="button"
                    :aria-label="color.label"
                    :aria-pressed="primaryColor === color.value"
                    class="grid size-6 place-items-center rounded-full transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                    :class="[color.class, primaryColor === color.value ? 'ring-2 ring-inverted ring-offset-2 ring-offset-default' : 'hover:scale-110']"
                    @click="setPrimaryColor(color.value)"
                  >
                    <UIcon v-if="primaryColor === color.value" name="i-lucide-check" class="size-4 text-white drop-shadow" />
                  </button>
                </UTooltip>
              </div>
            </div>

            <div class="border-t border-default pt-4">
              <p class="mb-2 text-xs font-medium text-muted">
                {{ t('appearance.language') }}
              </p>
              <div class="grid grid-cols-2 gap-1">
                <UButton
                  v-for="language in languages"
                  :key="language.value"
                  :label="language.label"
                  color="neutral"
                  :disabled="languageSaving"
                  :loading="languageSaving && locale === language.value"
                  :variant="locale === language.value ? 'soft' : 'ghost'"
                  :class="locale === language.value ? 'justify-center text-primary' : 'justify-center'"
                  @click="setLanguage(language.value)"
                />
              </div>
            </div>
          </div>
        </template>
      </UPopover>

      <template v-if="user">
        <UButton :label="t('nav.upload')" icon="i-lucide-upload" to="/upload" class="hidden sm:flex" />
        <UDropdownMenu :items="userItems" :content="{ align: 'end' }">
          <UButton color="neutral" variant="ghost" class="rounded-full p-0.5" :aria-label="user.username">
            <UAvatar :src="avatarSrc" :alt="user.username" :text="user.username?.charAt(0)" size="sm" />
          </UButton>
        </UDropdownMenu>
      </template>
      <template v-else>
        <UButton :label="t('nav.login')" to="/login" color="neutral" variant="ghost" class="hidden sm:flex" />
        <UButton :label="t('nav.register')" to="/register" class="hidden sm:flex" />
      </template>

      <UDropdownMenu :items="navItems" :content="{ align: 'end' }" class="md:hidden">
        <UButton icon="i-lucide-menu" color="neutral" variant="ghost" aria-label="Menu" />
      </UDropdownMenu>
    </div>
  </header>
</template>
