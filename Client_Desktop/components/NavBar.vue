<template>
  <nav class="flex items-center justify-between h-16 px-4 border-b border-gray-800 bg-gray-950/80 backdrop-blur sticky top-0 z-50 gap-4">
    <div class="flex items-center gap-8">
      <NuxtLink to="/" class="text-xl font-bold text-white hover:text-purple-400 transition-colors shrink-0">
        WF
      </NuxtLink>
      <div class="hidden sm:flex gap-4">
        <NuxtLink to="/models" class="text-sm text-gray-300 hover:text-white transition-colors">
          Models
        </NuxtLink>
        <NuxtLink to="/workflows" class="text-sm text-gray-300 hover:text-white transition-colors">
          Workflows
        </NuxtLink>
      </div>
    </div>

    <div class="flex-1 max-w-sm mx-4">
      <div class="relative">
        <input
          v-model="searchText"
          @keyup.enter="doSearch"
          type="text"
          placeholder="Search..."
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
          Upload
        </NuxtLink>
        <span class="text-sm text-gray-400 hidden md:inline">{{ user.username }}</span>
        <button
          @click="logout"
          class="text-sm px-3 py-1.5 rounded-lg border border-gray-700 text-gray-300 hover:border-gray-500 hover:text-white transition-colors"
        >
          Logout
        </button>
      </template>
      <template v-else>
        <NuxtLink
          to="/login"
          class="text-sm px-3 py-1.5 rounded-lg border border-gray-700 text-gray-300 hover:border-gray-500 hover:text-white transition-colors"
        >
          Login
        </NuxtLink>
        <NuxtLink
          to="/register"
          class="text-sm px-3 py-1.5 rounded-lg bg-purple-600 text-white hover:bg-purple-500 transition-colors"
        >
          Register
        </NuxtLink>
      </template>
    </div>
  </nav>
</template>

<script setup lang="ts">
const route = useRoute()
const token = useCookie('token')
const user = ref<any>(null)
const searchText = ref('')

async function fetchUser() {
  if (!token.value) { user.value = null; return }
  try {
    const api = useAPI()
    const res = await api.me()
    if (res.code === 0) user.value = res.data
    else { token.value = null; user.value = null }
  } catch { token.value = null; user.value = null }
}

function doSearch() {
  const q = searchText.value.trim()
  if (!q) return
  const target = route.path.startsWith('/workflows') ? '/workflows' : '/models'
  navigateTo(`${target}?search=${encodeURIComponent(q)}`)
}

watch(token, () => fetchUser(), { immediate: true })

function logout() {
  token.value = null
  user.value = null
  navigateTo('/')
}
</script>
