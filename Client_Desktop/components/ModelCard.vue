<template>
  <NuxtLink :to="detailLink" class="block bg-gray-900 rounded-xl overflow-hidden border border-gray-800 hover:border-purple-600/50 transition-all duration-300 hover:shadow-lg hover:shadow-purple-600/5 group">
    <div class="relative aspect-video bg-gray-800 overflow-hidden">
      <img
        v-if="imageUrl"
        :src="imageUrl"
        :alt="item.title || item.name || t('models.preview')"
        loading="lazy"
        class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
      />
      <div v-else class="flex items-center justify-center h-full text-gray-600 text-4xl">
        🎨
      </div>
      <span class="absolute top-2 right-2 px-2 py-0.5 text-xs rounded-full bg-black/60 text-gray-300">
        {{ item.type || item.category || t('models.unknown') }}
      </span>
      <span v-if="downloads > 0" class="absolute bottom-2 right-2 px-2 py-0.5 text-xs rounded-full bg-black/60 text-gray-300">
        ↓{{ formatNum(downloads) }}
      </span>
    </div>

    <div class="p-4">
      <h3 class="font-semibold text-white truncate mb-1" :title="item.title || item.name">
        {{ item.title || item.name || t('models.unknown') }}
      </h3>
      <p class="text-sm text-gray-400 line-clamp-2">{{ description || t('models.noDesc') }}</p>
    </div>
  </NuxtLink>
</template>

<script setup lang="ts">
import { useLocale } from '~/composables/useLocale'

const { t } = useLocale()

const props = defineProps<{
  item: any
  detailLink?: string
}>()

const imageProxy = useImageProxy()

const imageUrl = computed(() => {
  const images = props.item.images || props.item.modelVersions?.[0]?.images
  if (images && images.length > 0) {
    const url = images[0].url || images[0]
    if (typeof url === 'string' && url.trim()) {
      return imageProxy.proxyUrl(url)
    }
  }
  if (props.item.cover_url) {
    const u = props.item.cover_url
    if (u.startsWith('http')) return imageProxy.proxyUrl(u)
    const config = useRuntimeConfig()
    const serverBase = config.public.apiBase.replace(/\/api\/v1$/, '')
    return serverBase + '/' + u.replace(/^\//, '')
  }
  return null
})

const downloads = computed(() => props.item.stats?.downloadCount || 0)

const description = computed(() => {
  const d = props.item.description
  if (!d) return ''
  return d.replace(/<[^>]*>/g, '').substring(0, 300)
})

function formatNum(n: number) {
  if (n >= 1000000) return (n / 1000000).toFixed(1) + 'M'
  if (n >= 1000) return (n / 1000).toFixed(1) + 'K'
  return String(n)
}
</script>
