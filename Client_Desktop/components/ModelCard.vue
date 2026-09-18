<template>
  <NuxtLink :to="detailLink" class="group block h-full rounded-2xl focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary">
    <UCard
      as="article"
      :ui="{ body: 'p-0 sm:p-0' }"
      class="h-full overflow-hidden border-gray-200 bg-white transition duration-300 group-hover:-translate-y-1 group-hover:border-primary/40 group-hover:shadow-xl group-hover:shadow-primary/10 dark:border-gray-800 dark:bg-gray-950"
    >
      <div class="relative aspect-[4/3] overflow-hidden bg-gray-100 dark:bg-gray-900">
        <img
          v-if="imageUrl && !imageFailed"
          :src="imageUrl"
          :alt="item.title || item.name || t('models.preview')"
          loading="lazy"
          class="size-full object-cover transition duration-500 group-hover:scale-105"
          @error="imageFailed = true"
        />
        <div v-else-if="imageFailed" class="grid size-full place-content-center gap-2 text-center text-gray-500 dark:text-gray-400">
          <UIcon name="i-lucide-image-off" class="mx-auto size-10" />
          <span class="text-sm font-medium">{{ t('models.imageFailed') }}</span>
        </div>
        <div v-else class="grid size-full place-items-center bg-[radial-gradient(circle_at_center,rgba(139,92,246,0.14),transparent_65%)] text-gray-400 dark:text-gray-600">
          <UIcon :name="isWorkflow ? 'i-lucide-workflow' : 'i-lucide-image'" class="size-10" />
        </div>
        <div class="absolute inset-x-0 top-0 flex items-start justify-between gap-2 bg-gradient-to-b from-black/55 to-transparent p-3 pb-8">
          <UTooltip
            v-if="typeInfo"
            arrow
            :delay-duration="250"
            :content="{ side: 'bottom', sideOffset: 6 }"
            :ui="{ content: 'h-auto max-w-xs px-3 py-2' }"
          >
            <UBadge tabindex="0" color="neutral" variant="solid" size="sm" class="max-w-[75%] bg-gray-950/75 text-white ring-white/10 backdrop-blur-sm">
              <span class="truncate">{{ typeInfo.label }}</span>
            </UBadge>
            <template #content>
              <div>
                <p class="font-medium">{{ typeInfo.english }}</p>
                <p class="mt-1 whitespace-normal text-muted">{{ typeInfo.summary }}</p>
              </div>
            </template>
          </UTooltip>
          <UBadge v-else color="neutral" variant="solid" size="sm" class="max-w-[75%] bg-gray-950/75 text-white ring-white/10 backdrop-blur-sm">
            <span class="truncate">{{ item.category || t('models.unknown') }}</span>
          </UBadge>
          <span class="grid size-8 shrink-0 place-items-center rounded-full bg-black/45 text-white opacity-0 backdrop-blur-sm transition group-hover:opacity-100">
            <UIcon name="i-lucide-arrow-up-right" class="size-4" />
          </span>
        </div>
      </div>

      <div class="flex min-h-36 flex-col p-4 sm:p-5">
        <h3 class="truncate text-base font-semibold text-gray-950 transition-colors group-hover:text-primary dark:text-white" :title="item.title || item.name">
          {{ item.title || item.name || t('models.unknown') }}
        </h3>
        <p class="mt-2 line-clamp-2 text-sm leading-6 text-gray-600 dark:text-gray-400">
          {{ description || t('models.noDesc') }}
        </p>
        <div v-if="statValue !== null" class="mt-auto flex items-center gap-1.5 pt-4 text-xs font-medium text-gray-500 dark:text-gray-400" :title="statTitle">
          <UIcon :name="statIcon" class="size-3.5" />
          <span>{{ formatNum(statValue) }}</span>
        </div>
      </div>
    </UCard>
  </NuxtLink>
</template>

<script setup lang="ts">
import { useLocale } from '~/composables/useLocale'

const { t, modelTypeInfo } = useLocale()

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
const imageFailed = ref(false)

watch(imageUrl, () => { imageFailed.value = false })

const isWorkflow = computed(() => props.item.workflow_json !== undefined || props.item.view_count !== undefined)
const typeInfo = computed(() => !isWorkflow.value && props.item.type ? modelTypeInfo(props.item.type) : null)
const downloads = computed(() => props.item.stats?.downloadCount || 0)
const statValue = computed(() => isWorkflow.value ? (props.item.view_count || 0) : (downloads.value || null))
const statIcon = computed(() => isWorkflow.value ? 'i-lucide-eye' : 'i-lucide-download')
const statTitle = computed(() => isWorkflow.value ? t('workflows.views') : t('models.download'))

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
