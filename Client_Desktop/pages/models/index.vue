<template>
  <div>
    <div class="text-center py-12">
      <h1 class="text-4xl sm:text-5xl font-bold mb-4 bg-gradient-to-r from-purple-400 to-pink-400 bg-clip-text text-transparent">
        {{ t('models.title') }}
      </h1>
      <p class="text-gray-400 text-lg">{{ t('models.browse') }}</p>
    </div>

    <div v-if="loading" class="text-center py-20">
      <div class="inline-block w-8 h-8 border-2 border-purple-600 border-t-transparent rounded-full animate-spin"></div>
    </div>

    <div v-else-if="error" class="text-center py-20">
      <button @click="fetchData" class="mt-4 text-sm text-purple-400 hover:text-purple-300">{{ t('models.retry') }}</button>
    </div>

    <div v-else-if="items.length > 0" class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
      <ModelCard v-for="item in items" :key="item.id" :item="item" :detailLink="`/models/${item.id}`" />
    </div>

    <div v-else class="text-center py-20">
      <p class="text-gray-500 text-lg">{{ t('models.noResults') }}</p>
    </div>

    <div v-if="!search && totalPages > 1" class="flex justify-center gap-2 mt-10">
      <button v-for="p in totalPages" :key="p" @click="page = p; fetchData()"
        class="px-4 py-2 text-sm rounded-lg transition-colors"
        :class="p === page ? 'bg-purple-600 text-white' : 'bg-gray-900 text-gray-400 hover:text-white border border-gray-800'">
        {{ p }}
      </button>
    </div>

    <div v-if="search && nextCursor" class="flex justify-center mt-10">
      <button @click="loadMore" :disabled="loadingMore"
        class="px-8 py-3 rounded-xl bg-gray-900 border border-gray-800 text-gray-300 hover:border-purple-600 hover:text-white disabled:opacity-50 transition-colors text-sm">
        {{ loadingMore ? t('models.loading') : t('models.loadMore') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useLocale } from '~/composables/useLocale'

const { t } = useLocale()

const route = useRoute()
const api = useAPI()
const toast = useToast()
const search = ref((route.query.search as string) || '')
const page = ref(1)
const totalPages = ref(1)
const items = ref<any[]>([])
const loading = ref(false)
const loadingMore = ref(false)
const error = ref('')
const nextCursor = ref('')

useHead(() => ({
  title: search.value
    ? `${t('models.search')}: ${search.value} - ${t('models.title')} - WF`
    : `${t('models.title')} - WF`,
}))

async function fetchData() {
  loading.value = true
  error.value = ''
  items.value = []
  nextCursor.value = ''
  try {
    const params: Record<string, string> = { limit: '100' }
    if (search.value) { params.query = search.value }
    else { params.page = String(page.value) }
    const res = await api.searchModels(params)
    if (res.code === 0) {
      items.value = res.data.items || []
      nextCursor.value = res.data.metadata?.nextCursor || ''
      totalPages.value = res.data.metadata?.totalPages || 1
    }
  } catch (e: any) { error.value = 'error'; toast.error(e.message || t('errors.loadFailed')) }
  finally { loading.value = false }
}

async function loadMore() {
  if (!nextCursor.value) return
  loadingMore.value = true
  try {
    const res = await api.searchModels({ query: search.value, cursor: nextCursor.value, limit: '100' })
    if (res.code === 0) {
      items.value = [...items.value, ...(res.data.items || [])]
      nextCursor.value = res.data.metadata?.nextCursor || ''
    }
  } catch (e: any) { toast.error(e.message || t('errors.loadFailed')) }
  finally { loadingMore.value = false }
}

watch(() => route.query.search, (v) => { search.value = (v as string) || ''; page.value = 1; fetchData() })
onMounted(fetchData)
</script>
