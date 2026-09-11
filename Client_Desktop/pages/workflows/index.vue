<template>
  <div>
    <div class="text-center py-12">
      <h1 class="text-4xl sm:text-5xl font-bold mb-4 bg-gradient-to-r from-purple-400 to-pink-400 bg-clip-text text-transparent">
        {{ t('workflows.title') }}
      </h1>
      <p class="text-gray-400 text-lg">{{ t('workflows.browse') }}</p>
    </div>

    <div v-if="loading" class="text-center py-20">
      <div class="inline-block w-8 h-8 border-2 border-purple-600 border-t-transparent rounded-full animate-spin"></div>
    </div>

    <div v-else-if="error" class="text-center py-20">
        <button @click="fetchData" class="mt-4 text-sm text-purple-400 hover:text-purple-300">{{ t('workflows.retry') }}</button>
    </div>

    <div v-else-if="items.length > 0" class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
      <ModelCard v-for="item in items" :key="item.id" :item="item" :detailLink="`/workflows/${item.id}`" />
    </div>

    <div v-else class="text-center py-20">
      <p class="text-gray-500 text-lg">{{ t('workflows.noResults') }}</p>
    </div>

    <div v-if="totalPages > 1" class="flex justify-center gap-2 mt-10">
      <button v-for="p in totalPages" :key="p" @click="page = p; fetchData()"
        class="px-4 py-2 text-sm rounded-lg transition-colors"
        :class="p === page ? 'bg-purple-600 text-white' : 'bg-gray-900 text-gray-400 hover:text-white border border-gray-800'">
        {{ p }}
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
const error = ref('')

useHead(() => ({
  title: search.value
    ? `${t('workflows.search')}: ${search.value} - ${t('workflows.title')} - WF`
    : `${t('workflows.title')} - WF`,
}))

async function fetchData() {
  loading.value = true
  error.value = ''
  items.value = []
  try {
    const params: Record<string, string> = { page: String(page.value), page_size: '20' }
    if (search.value) params.search = search.value
    const res = await api.listWorkflows(params)
    if (res.code === 0) {
      items.value = res.data.list || []
      totalPages.value = res.data.total_pages || 1
    }
  } catch (e: any) { error.value = 'error'; toast.error(e.message || t('errors.loadFailed')) }
  finally { loading.value = false }
}

watch(() => route.query.search, (v) => { search.value = (v as string) || ''; page.value = 1; fetchData() })
onMounted(fetchData)
</script>
