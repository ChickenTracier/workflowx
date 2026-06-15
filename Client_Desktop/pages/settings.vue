<template>
  <div class="max-w-lg mx-auto">
    <h1 class="text-2xl font-bold text-white mb-8">Account Settings</h1>

    <div v-if="loading" class="text-center py-10">
      <div class="inline-block w-6 h-6 border-2 border-purple-600 border-t-transparent rounded-full animate-spin"></div>
    </div>

    <template v-else-if="user">
      <div class="space-y-6">
        <div class="p-4 rounded-xl bg-gray-900 border border-gray-800">
          <div class="flex items-center gap-4 mb-4">
            <img
              v-if="user.avatar_url"
              :src="user.avatar_url"
              class="w-16 h-16 rounded-full object-cover"
              :alt="user.username"
            />
            <div
              v-else
              class="w-16 h-16 rounded-full bg-purple-600 flex items-center justify-center text-white font-bold text-xl"
            >
              {{ user.username?.charAt(0).toUpperCase() }}
            </div>
            <div>
              <p class="text-lg text-white font-semibold">{{ user.username }}</p>
              <p class="text-sm text-gray-400">{{ user.email }}</p>
            </div>
          </div>
        </div>

        <div class="p-4 rounded-xl bg-gray-900 border border-gray-800">
          <h3 class="text-sm font-semibold text-gray-300 mb-4">Privacy</h3>
          <div class="flex items-center justify-between">
            <div>
              <p class="text-sm text-white">Private Favorites</p>
              <p class="text-xs text-gray-500 mt-0.5">Hide your favorited models from public view</p>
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
      </div>
    </template>

    <div v-else class="text-center py-10">
      <p class="text-gray-400">Please log in to view settings.</p>
      <NuxtLink to="/login?redirect=/settings" class="mt-4 inline-block text-sm text-purple-400 hover:text-purple-300">Login</NuxtLink>
    </div>
  </div>
</template>

<script setup lang="ts">
const api = useAPI()
const token = useCookie('token')

const user = ref<any>(null)
const loading = ref(true)
const saving = ref(false)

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

async function toggleFavorites() {
  if (!user.value) return
  saving.value = true
  const newValue = !user.value.private_favorites
  try {
    const res = await api.updateSettings(newValue)
    if (res.code === 0) {
      user.value = res.data
    }
  } catch { /* ignore */ }
  finally { saving.value = false }
}

useHead({ title: 'Settings - WF' })
onMounted(fetchUser)
</script>
