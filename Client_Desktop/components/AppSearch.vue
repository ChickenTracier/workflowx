<script setup lang="ts">
import { useLocale } from '~/composables/useLocale'

const { t } = useLocale()
const route = useRoute()
const searchTerm = ref(typeof route.query.search === 'string' ? route.query.search : '')
let timer: ReturnType<typeof setTimeout> | undefined

watch(searchTerm, (value) => {
  clearTimeout(timer)
  if (value === (typeof route.query.search === 'string' ? route.query.search : '')) return
  timer = setTimeout(() => {
    const path = route.path.startsWith('/workflows') ? '/workflows' : '/models'
    const search = value.trim()
    if (route.path === path && (route.query.search || '') === search) return
    navigateTo({ path, query: search ? { search } : {} })
  }, 300)
})

watch(() => route.fullPath, () => {
  searchTerm.value = typeof route.query.search === 'string' ? route.query.search : ''
})

onUnmounted(() => clearTimeout(timer))
</script>

<template>
  <UInput
    v-model="searchTerm"
    type="search"
    icon="i-lucide-search"
    color="neutral"
    variant="soft"
    :placeholder="t('nav.search')"
    :aria-label="t('nav.search')"
    class="w-full"
  />
</template>
