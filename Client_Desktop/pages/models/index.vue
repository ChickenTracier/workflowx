<template>
  <div class="space-y-8 sm:space-y-10">
    <header class="relative isolate overflow-hidden rounded-3xl border border-gray-200 bg-white px-6 py-12 shadow-sm dark:border-gray-800 dark:bg-gray-950 sm:px-10 sm:py-16">
      <div class="absolute inset-0 -z-10 bg-[radial-gradient(circle_at_top_left,rgba(139,92,246,0.18),transparent_42%),radial-gradient(circle_at_bottom_right,rgba(236,72,153,0.12),transparent_38%)] dark:bg-[radial-gradient(circle_at_top_left,rgba(139,92,246,0.22),transparent_42%),radial-gradient(circle_at_bottom_right,rgba(236,72,153,0.16),transparent_38%)]" />
      <div class="absolute -right-12 -top-12 -z-10 size-48 rounded-full border border-violet-300/50 dark:border-violet-500/20" />
      <div class="mx-auto max-w-3xl text-center">
        <div class="mb-5 flex justify-center">
          <UBadge color="primary" variant="subtle" size="lg" class="rounded-full px-3">
            <UIcon name="i-lucide-box" class="size-4" />
            {{ t('nav.models') }}
          </UBadge>
        </div>
        <h1 class="text-balance text-4xl font-bold tracking-tight text-gray-950 sm:text-6xl dark:text-white">
          {{ t('models.title') }}
        </h1>
        <p class="mx-auto mt-4 max-w-2xl text-pretty text-base leading-7 text-gray-600 sm:text-lg dark:text-gray-300">
          {{ t('models.browse') }}
        </p>
        <UBadge v-if="search" color="neutral" variant="outline" class="mt-6 max-w-full rounded-full">
          <UIcon name="i-lucide-search" class="size-3.5 shrink-0" />
          <span class="truncate">{{ t('models.search') }}: {{ search }}</span>
        </UBadge>
      </div>
    </header>

    <section :aria-busy="loading" :aria-label="t('models.title')">
      <div v-if="loading" class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
        <UCard v-for="n in 8" :key="n" :ui="{ body: 'p-0 sm:p-0' }" class="overflow-hidden">
          <USkeleton class="aspect-[4/3] w-full rounded-none" />
          <div class="space-y-3 p-4">
            <USkeleton class="h-5 w-3/4" />
            <USkeleton class="h-4 w-full" />
            <USkeleton class="h-4 w-2/3" />
          </div>
        </UCard>
      </div>

      <UCard v-else-if="error" class="mx-auto max-w-xl">
        <div class="flex flex-col items-center px-4 py-10 text-center">
          <span class="mb-5 grid size-12 place-items-center rounded-2xl bg-red-50 text-red-600 dark:bg-red-950/50 dark:text-red-400">
            <UIcon name="i-lucide-circle-alert" class="size-6" />
          </span>
          <p class="text-base font-medium text-gray-950 dark:text-white">{{ t('errors.loadFailed') }}</p>
          <UButton class="mt-6" icon="i-lucide-refresh-cw" :label="t('models.retry')" @click="fetchData" />
        </div>
      </UCard>

      <div v-else-if="items.length > 0" class="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
        <ModelCard v-for="item in items" :key="item.id" :item="item" :detail-link="`/models/${item.id}`" />
      </div>

      <UCard v-else class="mx-auto max-w-xl">
        <div class="flex flex-col items-center px-4 py-12 text-center">
          <span class="mb-5 grid size-14 place-items-center rounded-2xl bg-gray-100 text-gray-500 dark:bg-gray-800 dark:text-gray-400">
            <UIcon name="i-lucide-package-open" class="size-7" />
          </span>
          <p class="text-lg font-semibold text-gray-950 dark:text-white">{{ t('models.noResults') }}</p>
        </div>
      </UCard>

      <nav v-if="!loading && !error && paginationTotal > pageSize" class="mt-10 flex justify-center" :aria-label="t('models.title')">
        <UPagination v-model:page="page" :total="paginationTotal" :items-per-page="pageSize" show-edges @update:page="fetchData" />
      </nav>
    </section>
  </div>
</template>

<script setup lang="ts">
import { useLocale } from '~/composables/useLocale'

const { t } = useLocale()

const route = useRoute()
const api = useAPI()
const toast = useAppToast()
const search = ref((route.query.search as string) || '')
const pageSize = 20
const page = ref(1)
const totalItems = ref(0)
const maxSearchPage = ref(1)
const searchCursors = ref<Record<number, string>>({ 1: '' })
const items = ref<any[]>([])
const loading = ref(false)
const error = ref('')
const paginationTotal = computed(() => search.value ? maxSearchPage.value * pageSize : totalItems.value)

useHead(() => ({
  title: search.value
    ? `${t('models.search')}: ${search.value} - ${t('models.title')} - WF`
    : `${t('models.title')} - WF`,
}))

async function fetchData() {
  loading.value = true
  error.value = ''
  items.value = []
  try {
    const params: Record<string, string> = { limit: String(pageSize) }
    if (search.value) {
      params.query = search.value
      if (page.value > 1) params.cursor = searchCursors.value[page.value] || ''
    }
    else { params.page = String(page.value) }
    const res = await api.searchModels(params)
    if (res.code === 0) {
      items.value = res.data.items || []
      if (search.value) {
        const nextCursor = res.data.metadata?.nextCursor || ''
        if (nextCursor) {
          searchCursors.value[page.value + 1] = nextCursor
          maxSearchPage.value = Math.max(maxSearchPage.value, page.value + 1)
        }
      } else {
        totalItems.value = res.data.metadata?.totalItems || items.value.length
      }
    }
  } catch (e: any) { error.value = 'error'; toast.error(e.message || t('errors.loadFailed')) }
  finally { loading.value = false }
}

watch(() => route.query.search, (v) => {
  search.value = (v as string) || ''
  page.value = 1
  maxSearchPage.value = 1
  searchCursors.value = { 1: '' }
  fetchData()
})
onMounted(fetchData)
</script>
