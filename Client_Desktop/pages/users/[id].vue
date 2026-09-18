<template>
  <main class="mx-auto w-full max-w-6xl px-4 py-8 sm:py-12">
    <div v-if="loading" class="space-y-8">
      <UCard variant="subtle" :ui="{ body: 'p-6 sm:p-8' }">
        <div class="flex items-center gap-5">
          <USkeleton class="size-20 shrink-0 rounded-full sm:size-24" />
          <div class="flex-1 space-y-3">
            <USkeleton class="h-7 w-40" />
            <USkeleton class="h-4 w-56 max-w-full" />
          </div>
        </div>
      </UCard>
      <div class="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
        <USkeleton v-for="i in 3" :key="i" class="aspect-[4/3] rounded-xl" />
      </div>
    </div>

    <UEmpty v-else-if="error" icon="i-lucide-user-x" :title="t('errors.notFound')" variant="subtle" class="min-h-80">
      <template #actions>
        <UButton :label="t('workflows.back')" icon="i-lucide-arrow-left" to="/" color="neutral" variant="soft" />
      </template>
    </UEmpty>

    <template v-else-if="user">
      <UCard class="relative mb-8 overflow-hidden" :ui="{ body: 'p-6 sm:p-8' }">
        <div class="pointer-events-none absolute inset-x-0 top-0 h-24 bg-gradient-to-r from-primary/15 via-primary/5 to-transparent" />
        <div class="relative flex flex-col items-center gap-5 pt-6 text-center sm:flex-row sm:pt-8 sm:text-left">
          <UAvatar :src="avatarSrc" :alt="user.username" :text="user.username?.charAt(0)" size="3xl" class="ring-4 ring-default shadow-lg" />
          <div class="min-w-0 flex-1">
            <UBadge color="primary" variant="subtle" size="sm" class="mb-2">WorkflowX</UBadge>
            <h1 class="truncate text-2xl font-semibold tracking-tight text-highlighted sm:text-3xl">{{ user.username }}</h1>
            <p class="mt-1 truncate text-sm text-muted">{{ user.email }}</p>
          </div>
          <div class="flex gap-6 rounded-2xl border border-default bg-default/70 px-5 py-3 backdrop-blur">
            <div class="text-center">
              <p class="text-lg font-semibold text-highlighted">{{ workflows.length }}</p>
              <p class="text-xs text-muted">{{ t('profile.workflows') }}</p>
            </div>
            <USeparator orientation="vertical" />
            <div class="text-center">
              <p class="text-lg font-semibold text-highlighted">{{ favorites.length }}</p>
              <p class="text-xs text-muted">{{ t('profile.favorites') }}</p>
            </div>
          </div>
        </div>
      </UCard>

      <UTabs
        :items="[
          { label: t('profile.workflows'), icon: 'i-lucide-workflow', badge: workflows.length, slot: 'workflows' },
          { label: t('profile.favorites'), icon: 'i-lucide-heart', badge: favorites.length, slot: 'favorites' }
        ]"
        variant="link"
        class="w-full"
        :ui="{ list: 'mb-6 w-full border-b border-default', trigger: 'flex-1 sm:flex-none' }"
      >
        <template #workflows>
          <div v-if="loadingWorkflows" class="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
            <USkeleton v-for="i in 3" :key="i" class="aspect-[4/3] rounded-xl" />
          </div>
          <div v-else-if="workflows.length > 0" class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-3">
            <ModelCard v-for="w in workflows" :key="w.id" :item="w" :detailLink="`/workflows/${w.id}`" />
          </div>
          <UEmpty v-else icon="i-lucide-workflow" :title="t('profile.noWorkflows')" variant="subtle" class="min-h-64" />
        </template>

        <template #favorites>
          <div v-if="loadingFavorites" class="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
            <USkeleton v-for="i in 3" :key="i" class="aspect-[4/3] rounded-xl" />
          </div>
          <div v-else-if="favorites.length > 0" class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-3">
            <ModelCard v-for="f in favorites" :key="'fav-' + f.id" :item="f" :detailLink="f.workflow_json !== undefined ? `/workflows/${f.id}` : `/models/${f.id}`" />
          </div>
          <UEmpty v-else icon="i-lucide-heart" :title="t('profile.noFavorites')" variant="subtle" class="min-h-64" />
        </template>
      </UTabs>
    </template>
  </main>
</template>

<script setup lang="ts">
import { useLocale } from '~/composables/useLocale'

const { t } = useLocale()
const route = useRoute()
const api = useAPI()
const config = useRuntimeConfig()
const token = useCookie('token')
const toast = useAppToast()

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
