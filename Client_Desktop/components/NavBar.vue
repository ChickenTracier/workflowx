<template>
  <nav class="flex items-center justify-between h-16 px-4 border-b border-gray-800 bg-gray-950/80 backdrop-blur sticky top-0 z-50 gap-4">
    <div class="flex items-center gap-8">
      <NuxtLink to="/" class="flex items-center shrink-0">
        <img src="/favicon.png" alt="WorkflowX" class="h-10 w-10" />
      </NuxtLink>
      <div class="hidden sm:flex gap-4">
        <NuxtLink to="/models" class="text-sm text-gray-300 hover:text-white transition-colors">
          {{ t('nav.models') }}
        </NuxtLink>
        <NuxtLink to="/workflows" class="text-sm text-gray-300 hover:text-white transition-colors">
          {{ t('nav.workflows') }}
        </NuxtLink>
      </div>
    </div>

    <div class="flex-1 max-w-sm mx-4">
      <div class="relative">
        <input
          v-model="searchText"
          @keyup.enter="doSearch"
          type="text"
          :placeholder="t('nav.search')"
          class="w-full pl-8 pr-3 py-2 text-sm rounded-lg bg-gray-900 border border-gray-700 text-white placeholder-gray-500 focus:outline-none focus:border-purple-600 transition-colors"
        />
        <span class="absolute left-2.5 top-1/2 -translate-y-1/2 text-gray-500 text-xs">🔍</span>
      </div>
    </div>

    <div class="flex items-center gap-3 shrink-0">
      <template v-if="user">
        <NuxtLink
          to="/upload"
          class="text-sm px-3 py-1.5 rounded-lg bg-purple-600 text-white hover:bg-purple-500 transition-colors"
        >
          {{ t('nav.upload') }}
        </NuxtLink>
        <div ref="dropdownRef" class="relative">
          <button
            @click="showDropdown = !showDropdown"
            class="w-8 h-8 rounded-full overflow-hidden border-2 border-transparent hover:border-purple-500 transition-colors focus:outline-none"
          >
            <img
              v-if="user.avatar_url"
              :src="avatarSrc"
              class="w-full h-full object-cover"
              :alt="user.username"
            />
            <div
              v-else
              class="w-full h-full bg-purple-600 flex items-center justify-center text-white font-bold text-sm"
            >
              {{ user.username?.charAt(0).toUpperCase() }}
            </div>
          </button>
          <div
            v-if="showDropdown"
            class="absolute right-0 mt-2 w-48 bg-gray-900 border border-gray-700 rounded-lg shadow-xl z-50 overflow-hidden"
          >
            <NuxtLink
              :to="`/users/${user?.id}`"
              @click="showDropdown = false"
              class="block px-4 py-2 border-b border-gray-800 text-sm text-gray-300 hover:bg-gray-800 transition-colors"
            >
              {{ user.username }}
            </NuxtLink>
            <NuxtLink
              to="/settings"
              @click="showDropdown = false"
              class="block px-4 py-2 text-sm text-gray-300 hover:bg-gray-800 transition-colors"
            >
              {{ t('nav.settings') }}
            </NuxtLink>
            <button
              @click="logout"
              class="w-full text-left px-4 py-2 text-sm text-gray-300 hover:bg-gray-800 transition-colors"
            >
              {{ t('nav.logout') }}
            </button>
          </div>
        </div>
      </template>
      <template v-else>
        <NuxtLink
          to="/login"
          class="text-sm px-3 py-1.5 rounded-lg border border-gray-700 text-gray-300 hover:border-gray-500 hover:text-white transition-colors"
        >
          {{ t('nav.login') }}
        </NuxtLink>
        <NuxtLink
          to="/register"
          class="text-sm px-3 py-1.5 rounded-lg bg-purple-600 text-white hover:bg-purple-500 transition-colors"
        >
          {{ t('nav.register') }}
        </NuxtLink>
      </template>
    </div>
  </nav>
</template>

<script setup lang="ts">
import { useLocale } from '~/composables/useLocale'

const { t, setLocale } = useLocale()

const route = useRoute()
const token = useCookie('token')
const user = ref<any>(null)
const searchText = ref('')
const showDropdown = ref(false)
const dropdownRef = ref<HTMLElement | null>(null)

const config = useRuntimeConfig()
const avatarSrc = computed(() => {
  const u = user.value?.avatar_url
  if (!u) return ''
  if (u.startsWith('http')) return u
  const serverBase = config.public.apiBase.replace(/\/api\/v1$/, '')
  const path = u.startsWith('/') ? u : '/' + u
  return serverBase + path.replace(/\/Avatars\//i, '/avatars/')
})

async function fetchUser() {
  if (!token.value) { user.value = null; return }
  try {
    const api = useAPI()
    const res = await api.me()
    if (res.code === 0) {
      user.value = res.data
      if (res.data.preferred_language) setLocale(res.data.preferred_language)
    }
    else { token.value = null; user.value = null }
  } catch { token.value = null; user.value = null }
}

function doSearch() {
  const q = searchText.value.trim()
  if (!q) return
  const target = route.path.startsWith('/workflows') ? '/workflows' : '/models'
  navigateTo(`${target}?search=${encodeURIComponent(q)}`)
}

function onDocClick(e: MouseEvent) {
  if (dropdownRef.value && !dropdownRef.value.contains(e.target as Node)) {
    showDropdown.value = false
  }
}

onMounted(() => document.addEventListener('click', onDocClick))
onUnmounted(() => document.removeEventListener('click', onDocClick))

watch(token, () => fetchUser(), { immediate: true })

function logout() {
  token.value = null
  user.value = null
  navigateTo('/')
}
</script>
