<template>
  <div class="max-w-lg mx-auto">
    <h1 class="text-2xl font-bold text-white mb-8">{{ t('settings.title') }}</h1>

    <div v-if="loading" class="text-center py-10">
      <div class="inline-block w-6 h-6 border-2 border-purple-600 border-t-transparent rounded-full animate-spin"></div>
    </div>

    <template v-else-if="user">
      <div class="space-y-6">
        <div class="p-4 rounded-xl bg-gray-900 border border-gray-800">
          <div class="flex items-center gap-4 mb-4">
            <label class="cursor-pointer group relative">
              <input type="file" accept=".jpg,.jpeg,.png,.webp" @change="handleAvatar" class="hidden" />
              <img
                v-if="user.avatar_url"
                :src="avatarSrc"
                class="w-16 h-16 rounded-full object-cover group-hover:opacity-70 transition-opacity"
                :alt="user.username"
              />
              <div
                v-else
                class="w-16 h-16 rounded-full bg-purple-600 flex items-center justify-center text-white font-bold text-xl group-hover:opacity-70 transition-opacity"
              >
                {{ user.username?.charAt(0).toUpperCase() }}
              </div>
              <span class="absolute inset-0 flex items-center justify-center opacity-0 group-hover:opacity-100 text-xs text-white bg-black/40 rounded-full">{{ t('settings.avatar') }}</span>
            </label>
            <div>
              <p class="text-lg text-white font-semibold">{{ user.username }}</p>
              <p class="text-sm text-gray-400">{{ user.email }}</p>
            </div>
          </div>

          <div class="space-y-3">
            <div>
              <label class="block text-xs text-gray-400 mb-1">{{ t('settings.username') }}</label>
              <input
                v-model="newUsername"
                type="text"
                maxlength="64"
                class="w-full px-3 py-2 text-sm rounded-lg bg-gray-800 border border-gray-700 text-white placeholder-gray-500 focus:outline-none focus:border-purple-600"
                :placeholder="user.username"
              />
            </div>
            <button
              @click="saveProfile"
              :disabled="saving"
              class="px-4 py-2 text-sm rounded-lg bg-purple-600 text-white hover:bg-purple-500 disabled:opacity-50 transition-colors"
            >
              {{ saving ? t('settings.saving') : t('settings.save') }}
            </button>
          </div>
        </div>

        <div class="p-4 rounded-xl bg-gray-900 border border-gray-800">
          <h3 class="text-sm font-semibold text-gray-300 mb-4">{{ t('settings.privacy') }}</h3>
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-white">{{ t('settings.privateFavorites') }}</p>
              <p class="text-xs text-gray-500 mt-0.5">{{ t('settings.privateFavoritesDesc') }}</p>
            </div>
            <button
              @click="toggleFavorites"
              :disabled="saving"
              class="relative w-11 h-6 rounded-full transition-colors duration-200"
              :class="user.private_favorites ? 'bg-purple-600' : 'bg-gray-700'"
            >
              <span
                class="absolute top-0.5 left-0.5 w-5 h-5 rounded-full bg-white shadow transition-transform duration-200"
                :class="user.private_favorites ? 'translate-x-5' : 'translate-x-0'"
              ></span>
            </button>
          </div>
        </div>

        <div class="p-4 rounded-xl bg-gray-900 border border-gray-800">
          <h3 class="text-sm font-semibold text-gray-300 mb-4">{{ t('settings.language') }}</h3>
          <div class="flex gap-2">
            <button
              @click="setLang('en')"
              class="px-4 py-2 text-sm rounded-lg border transition-colors"
              :class="locale === 'en' ? 'bg-purple-600 text-white border-purple-600' : 'bg-gray-800 text-gray-400 border-gray-700 hover:text-white'"
            >{{ t('settings.languageEn') }}</button>
            <button
              @click="setLang('zh')"
              class="px-4 py-2 text-sm rounded-lg border transition-colors"
              :class="locale === 'zh' ? 'bg-purple-600 text-white border-purple-600' : 'bg-gray-800 text-gray-400 border-gray-700 hover:text-white'"
            >{{ t('settings.languageZh') }}</button>
          </div>
        </div>
      </div>
    </template>

    <div v-else class="text-center py-10">
      <p class="text-gray-400">{{ t('settings.loginPrompt') }}</p>
      <NuxtLink to="/login?redirect=/settings" class="mt-4 inline-block text-sm text-purple-400 hover:text-purple-300">{{ t('nav.login') }}</NuxtLink>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useLocale } from '~/composables/useLocale'

const api = useAPI()
const token = useCookie('token')
const config = useRuntimeConfig()
const { locale, setLocale, t } = useLocale()
const toast = useToast()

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
