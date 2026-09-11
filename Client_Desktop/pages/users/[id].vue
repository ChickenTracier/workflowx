<template>
  <div>
    <div v-if="loading" class="text-center py-20">
      <div class="inline-block w-8 h-8 border-2 border-purple-600 border-t-transparent rounded-full animate-spin"></div>
    </div>

    <div v-else-if="error" class="text-center py-20">
      <NuxtLink to="/" class="mt-4 inline-block text-sm text-purple-400 hover:text-purple-300">{{ t('workflows.back') }}</NuxtLink>
    </div>

    <template v-else-if="user">
      <div class="max-w-3xl mx-auto">
        <div class="flex items-center gap-6 mb-8">
          <img
            v-if="avatarSrc"
            :src="avatarSrc"
            class="w-20 h-20 rounded-full object-cover border-2 border-purple-600/30"
            :alt="user.username"
          />
          <div
            v-else
            class="w-20 h-20 rounded-full bg-purple-600 flex items-center justify-center text-white font-bold text-2xl"
          >
            {{ user.username?.charAt(0).toUpperCase() }}
          </div>
          <div>
            <h1 class="text-2xl font-bold text-white">{{ user.username }}</h1>
            <p class="text-sm text-gray-400">{{ user.email }}</p>
          </div>
        </div>

        <div class="grid grid-cols-1 gap-8">
          <div>
            <h2 class="text-lg font-semibold text-white mb-4">{{ t('profile.workflows') }}</h2>
            <div v-if="workflows.length > 0" class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
              <ModelCard v-for="w in workflows" :key="w.id" :item="w" :detailLink="`/workflows/${w.id}`" />
            </div>
            <p v-else-if="!loadingWorkflows" class="text-gray-500">{{ t('profile.noWorkflows') }}</p>
          </div>

          <div>
            <h2 class="text-lg font-semibold text-white mb-4">{{ t('profile.favorites') }}</h2>
            <div v-if="favorites.length > 0" class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
              <ModelCard v-for="f in favorites" :key="'fav-' + f.id" :item="f" :detailLink="f.workflow_json !== undefined ? `/workflows/${f.id}` : `/models/${f.id}`" />
            </div>
            <p v-else-if="!loadingFavorites" class="text-gray-500">{{ t('profile.noFavorites') }}</p>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { useLocale } from '~/composables/useLocale'

const { t } = useLocale()
const route = useRoute()
const api = useAPI()
const config = useRuntimeConfig()
const token = useCookie('token')
const toast = useToast()

const user = ref<any>(null)
const error = ref('')
const loading = ref(true)
const workflows = ref<any[]>([])
const favorites = ref<any[]>([])
const loadingWorkflows = ref(false)
const loadingFavorites = ref(false)

const avatarSrc = computed(() => {
  const u = user.value?.avatar_url
  if (!u) return ''
  if (u.startsWith('http')) return u
  const serverBase = config.public.apiBase.replace(/\/api\/v1$/, '')
  const path = u.startsWith('/') ? u : '/' + u
  return serverBase + path.replace(/\/Avatars\//i, '/avatars/')
})

async function fetchProfile() {
  const id = Number(route.params.id)
  try {
    const res = await api.getUser(id)
    if (res.code === 0) {
      user.value = res.data
    } else {
      error.value = 'error'
      toast.error(res.message || t('errors.notFound'), res.code)
      navigateTo('/')
    }
  } catch (e: any) {
    error.value = 'error'
    toast.error(e.message || t('errors.loadFailed'))
    navigateTo('/')
  }
  loading.value = false
}

async function fetchWorkflows() {
  loadingWorkflows.value = true
  try {
    const id = Number(route.params.id)
    const res = await api.getUserWorkflows(id)
    if (res.code === 0) workflows.value = res.data.list || []
  } catch { /* ignore */ }
  finally { loadingWorkflows.value = false }
}

async function fetchFavorites() {
  loadingFavorites.value = true
  try {
    const id = Number(route.params.id)
    const res = await api.getUserFavorites(id)
    if (res.code === 0) favorites.value = res.data.list || []
  } catch { /* ignore */ }
  finally { loadingFavorites.value = false }
}

useHead(() => ({ title: user.value ? `${user.value.username} - WF` : t('profile.title') + ' - WF' }))
onMounted(async () => {
  await fetchProfile()
  if (user.value) {
    fetchWorkflows()
    fetchFavorites()
  }
})
</script>
