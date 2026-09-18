<template>
  <main class="mx-auto w-full max-w-3xl px-4 py-8 sm:py-12">
    <header class="mb-8 flex items-center gap-4">
      <div class="grid size-11 shrink-0 place-items-center rounded-2xl bg-primary/10 text-primary ring-1 ring-primary/20">
        <UIcon name="i-lucide-settings-2" class="size-5" />
      </div>
      <div>
        <p class="text-sm font-medium text-primary">WorkflowX</p>
        <h1 class="text-2xl font-semibold tracking-tight text-highlighted sm:text-3xl">{{ t('settings.title') }}</h1>
      </div>
    </header>

    <UCard v-if="loading" variant="subtle" class="overflow-hidden">
      <div class="flex items-center gap-4">
        <USkeleton class="size-20 rounded-full" />
        <div class="flex-1 space-y-2">
          <USkeleton class="h-5 w-36" />
          <USkeleton class="h-4 w-52 max-w-full" />
        </div>
      </div>
      <USkeleton class="mt-8 h-10 w-full" />
    </UCard>

    <div v-else-if="user" class="space-y-5">
      <UCard :ui="{ body: 'p-5 sm:p-6' }">
        <div class="flex flex-col gap-6 sm:flex-row sm:items-center">
          <label class="group relative mx-auto block shrink-0 cursor-pointer sm:mx-0">
            <input type="file" accept=".jpg,.jpeg,.png,.webp" class="sr-only" @change="handleAvatar" />
            <UAvatar :src="avatarSrc" :alt="user.username" :text="user.username?.charAt(0)" size="3xl" class="ring-4 ring-primary/10" />
            <span class="absolute inset-0 grid place-items-center rounded-full bg-neutral-950/60 text-xs font-medium text-white opacity-0 transition-opacity group-hover:opacity-100 group-focus-within:opacity-100">
              {{ t('settings.avatar') }}
            </span>
            <span v-if="avatarFile" class="absolute -bottom-1 -right-1 grid size-7 place-items-center rounded-full bg-success text-white ring-4 ring-default">
              <UIcon name="i-lucide-check" class="size-4" />
            </span>
          </label>

          <div class="min-w-0 flex-1 text-center sm:text-left">
            <h2 class="truncate text-xl font-semibold text-highlighted">{{ user.username }}</h2>
            <p class="truncate text-sm text-muted">{{ user.email }}</p>
          </div>
        </div>

        <USeparator class="my-6" />

        <div class="flex flex-col gap-4 sm:flex-row sm:items-end">
          <UFormField :label="t('settings.username')" class="flex-1">
            <UInput v-model="newUsername" type="text" maxlength="64" size="lg" icon="i-lucide-user" class="w-full" :placeholder="user.username" />
          </UFormField>
          <UButton :label="saving ? t('settings.saving') : t('settings.save')" icon="i-lucide-save" size="lg" :loading="saving" :disabled="saving" class="justify-center sm:min-w-32" @click="saveProfile" />
        </div>
      </UCard>

      <div class="grid gap-5 md:grid-cols-2">
        <UCard :ui="{ body: 'p-5 sm:p-6' }">
          <div class="mb-5 flex items-center gap-3">
            <span class="grid size-9 place-items-center rounded-xl bg-primary/10 text-primary">
              <UIcon name="i-lucide-shield-check" class="size-4" />
            </span>
            <h2 class="font-semibold text-highlighted">{{ t('settings.privacy') }}</h2>
          </div>
          <USwitch
            :model-value="user.private_favorites"
            :label="t('settings.privateFavorites')"
            :description="t('settings.privateFavoritesDesc')"
            :loading="saving"
            :disabled="saving"
            class="w-full justify-between"
            :ui="{ root: 'flex-row-reverse items-center gap-4', wrapper: 'flex-1' }"
            @update:model-value="toggleFavorites"
          />
        </UCard>

        <UCard :ui="{ body: 'p-5 sm:p-6' }">
          <div class="mb-5 flex items-center gap-3">
            <span class="grid size-9 place-items-center rounded-xl bg-primary/10 text-primary">
              <UIcon name="i-lucide-languages" class="size-4" />
            </span>
            <h2 class="font-semibold text-highlighted">{{ t('settings.language') }}</h2>
          </div>
          <div class="grid grid-cols-2 gap-2 rounded-xl bg-elevated p-1">
            <UButton :label="t('settings.languageEn')" :variant="locale === 'en' ? 'solid' : 'ghost'" :color="locale === 'en' ? 'primary' : 'neutral'" block @click="setLang('en')" />
            <UButton :label="t('settings.languageZh')" :variant="locale === 'zh' ? 'solid' : 'ghost'" :color="locale === 'zh' ? 'primary' : 'neutral'" block @click="setLang('zh')" />
          </div>
        </UCard>
      </div>
    </div>

    <UEmpty
      v-else
      icon="i-lucide-lock-keyhole"
      :title="t('settings.loginPrompt')"
      variant="subtle"
      class="min-h-72"
    >
      <template #actions>
        <UButton :label="t('nav.login')" icon="i-lucide-log-in" to="/login?redirect=/settings" />
      </template>
    </UEmpty>
  </main>
</template>

<script setup lang="ts">
import { useLocale } from '~/composables/useLocale'

const api = useAPI()
const token = useCookie('token')
const config = useRuntimeConfig()
const { locale, setLocale, t } = useLocale()
const toast = useAppToast()

const user = ref<any>(null)
const loading = ref(true)
const saving = ref(false)
const newUsername = ref('')
const avatarFile = ref<File | null>(null)

const avatarSrc = computed(() => {
  const u = user.value?.avatar_url
  if (!u) return ''
  if (u.startsWith('http')) return u
  const serverBase = config.public.apiBase.replace(/\/api\/v1$/, '')
  const path = u.startsWith('/') ? u : '/' + u
  return serverBase + path.replace(/\/Avatars\//i, '/avatars/')
})

async function fetchUser() {
  if (!token.value) { loading.value = false; return }
  try {
    const res = await api.me()
    if (res.code === 0) {
      user.value = res.data
    }
  } catch { /* ignore */ }
  loading.value = false
}

function handleAvatar(e: Event) {
  const f = (e.target as HTMLInputElement).files?.[0]
  if (f) avatarFile.value = f
}

async function saveProfile() {
  if (!user.value) return
  saving.value = true
  try {
    const form = new FormData()
    if (newUsername.value.trim() && newUsername.value.trim() !== user.value.username) {
      form.append('username', newUsername.value.trim())
    }
    if (avatarFile.value) {
      form.append('avatar', avatarFile.value)
    }
    if ([...form.keys()].length > 0) {
      const res = await api.updateProfile(form)
      if (res.code === 0) {
        user.value = res.data
        newUsername.value = ''
        avatarFile.value = null
      }
    }
  } catch { toast.error(t('errors.loadFailed')) }
  finally { saving.value = false }
}

async function toggleFavorites() {
  if (!user.value) return
  saving.value = true
  const newValue = !user.value.private_favorites
  try {
    const res = await api.updateSettings({ private_favorites: newValue })
    if (res.code === 0) {
      user.value = res.data
    }
  } catch { /* ignore */ }
  finally { saving.value = false }
}

async function setLang(lang: string) {
  const previous = locale.value
  setLocale(lang)
  if (!token.value) return
  try {
    const res = await api.updateSettings({ preferred_language: lang })
    if (res.code !== 0) throw new Error(res.message)
    user.value = res.data
  } catch (e: any) {
    setLocale(previous)
    toast.error(e.message || t('settings.languageSaveFailed'))
  }
}

useHead(() => ({ title: t('settings.title') + ' - WF' }))
onMounted(fetchUser)
</script>
