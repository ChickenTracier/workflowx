<template>
  <div class="pb-8">
    <div v-if="loading" class="grid min-h-[50vh] place-items-center">
      <UIcon name="i-lucide-loader-circle" class="size-8 animate-spin text-primary" />
    </div>

    <div v-else-if="error" class="grid min-h-[50vh] place-items-center">
      <UButton to="/" :label="t('models.back')" icon="i-lucide-arrow-left" color="neutral" variant="soft" />
    </div>

    <template v-else-if="model">
      <UButton to="/" :label="t('models.back')" icon="i-lucide-arrow-left" color="neutral" variant="ghost" class="mb-5 -ml-2" />

      <div class="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,2fr)_minmax(18rem,1fr)] lg:gap-8">
        <div class="min-w-0 space-y-4 sm:space-y-6">
          <div class="aspect-video overflow-hidden rounded-2xl border border-default bg-muted shadow-sm">
            <img
              v-if="currentImage"
              :src="imageProxy.proxyUrl(currentImage.url)"
              :alt="model.name"
              loading="lazy"
              class="h-full w-full object-contain"
            />
            <div v-else class="grid h-full place-items-center text-dimmed">
              <UIcon name="i-lucide-image" class="size-14" />
            </div>
          </div>

          <div v-if="images.length > 1" class="flex snap-x gap-2 overflow-x-auto pb-2">
            <button
              v-for="(img, i) in images"
              :key="i"
              @click="currentImage = img"
              :aria-label="`${model.name} ${Number(i) + 1}`"
              class="h-16 w-24 shrink-0 snap-start overflow-hidden rounded-xl border-2 bg-muted transition sm:h-18 sm:w-28"
              :class="currentImage?.url === img.url ? 'border-primary ring-2 ring-primary/15' : 'border-default hover:border-accented'"
            >
              <img :src="imageProxy.proxyUrl(img.url)" :alt="`${model.name} ${Number(i) + 1}`" loading="lazy" class="h-full w-full object-cover" />
            </button>
          </div>

          <ClientOnly>
            <ModelAISummary
              v-if="model"
              :model-id="model.id"
              :original-description="model.description"
            />
          </ClientOnly>
        </div>

        <aside class="space-y-5 lg:sticky lg:top-24 lg:self-start">
          <UCard>
            <div class="flex flex-wrap items-center gap-2">
              <UBadge color="primary" variant="subtle">{{ model.type || t('models.unknown') }}</UBadge>
              <UBadge v-if="baseModel" color="neutral" variant="soft">{{ baseModel }}</UBadge>
            </div>
            <h1 class="mt-3 break-words text-2xl font-semibold tracking-tight text-highlighted sm:text-3xl">{{ model.name }}</h1>
            <UButton
              v-if="token"
              @click="toggleModelStar"
              :disabled="starLoading"
              :loading="starLoading"
              :color="isStarred ? 'warning' : 'neutral'"
              :variant="isStarred ? 'soft' : 'outline'"
              icon="i-lucide-star"
              size="sm"
              class="mt-4"
            >
              {{ isStarred ? t('models.favorited') : t('models.favorite') }}
            </UButton>
          </UCard>

          <UCard>
            <template #header>
              <div class="flex items-center justify-between gap-3">
                <h2 class="font-semibold text-highlighted">{{ t('models.files') }}</h2>
                <UBadge color="neutral" variant="soft">{{ files.length }}</UBadge>
              </div>
            </template>
            <div class="divide-y divide-default">
              <div
                v-for="(f, i) in files"
                :key="i"
                class="flex items-center justify-between gap-3 py-3 first:pt-0 last:pb-0"
              >
                <div class="min-w-0 flex-1">
                  <p class="truncate text-sm font-medium text-highlighted" :title="f.name">{{ f.name }}</p>
                  <p class="mt-1 text-xs text-muted">
                    {{ formatSize(f.sizeKB) }} · {{ f.type || t('models.unknown') }}
                  </p>
                </div>
                <div v-if="token" class="flex shrink-0 flex-col gap-1.5">
                  <UButton
                    :disabled="directDownloading === f.id"
                    :loading="directDownloading === f.id"
                    @click="downloadToComfy(f)"
                    :label="t('models.downloadToComfy')"
                    icon="i-lucide-monitor-down"
                    size="xs"
                  />
                  <UButton
                    :disabled="downloading === f.id"
                    :loading="downloading === f.id"
                    @click="downloadFile(f)"
                    :label="t('models.browserDownload')"
                    icon="i-lucide-download"
                    color="neutral"
                    variant="soft"
                    size="xs"
                  />
                </div>
                <NuxtLink
                  v-else
                  :to="`/login?redirect=/models/${model?.id}`"
                  class="download-btn group relative ml-2 shrink-0 rounded-md bg-primary px-3 py-1.5 text-center text-xs font-medium text-white transition hover:bg-primary/90"
                >
                  <span class="label-dl">{{ t('models.download') }}</span>
                  <span class="label-login">{{ t('models.loginToDownload') }}</span>
                </NuxtLink>
              </div>
            </div>
          </UCard>
        </aside>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { useLocale } from '~/composables/useLocale'

const route = useRoute()
const api = useAPI()
const token = useCookie('token')
const imageProxy = useImageProxy()
const { t } = useLocale()
const toast = useAppToast()
const comfyDownloads = useComfyDownloads()

const model = ref<any>(null)
const currentImage = ref<any>(null)
const loading = ref(true)
const error = ref('')
const downloading = ref(0)
const directDownloading = ref(0)
const isStarred = ref(false)
const starLoading = ref(false)

const images = computed(() => {
  return model.value?.modelVersions?.[0]?.images || model.value?.images || []
})

const files = computed(() => {
  return version.value?.files || []
})

const version = computed(() => model.value?.modelVersions?.[0])

const baseModel = computed(() => {
  return version.value?.baseModel || ''
})

async function downloadToComfy(file: any) {
  if (!model.value?.id || !version.value?.id || !file.id) return
  directDownloading.value = file.id
  try {
    await comfyDownloads.enqueueManifest({
      model_id: Number(model.value.id),
      version_id: Number(version.value.id),
      file_id: Number(file.id),
      model_type: model.value.type,
      filename: file.name,
    })
    toast.success(t('downloads.queued'))
  } catch (e: any) {
    toast.error(e.message || t('errors.downloadFailed'))
  } finally {
    directDownloading.value = 0
  }
}

async function downloadFile(file: any) {
  if (!model.value?.id || !version.value?.id || !file.id) return
  downloading.value = file.id
  try {
    const res = await api.getDownloadManifest({
      model_id: Number(model.value.id),
      version_id: Number(version.value.id),
      file_id: Number(file.id),
    })
    const url = res.data?.url ?? res.data?.download_url
    if (res.code === 0 && url) {
      window.open(url, '_blank', 'noopener,noreferrer')
    }
  } catch (e: any) {
    toast.error(e.message || t('errors.downloadFailed'))
  } finally {
    downloading.value = 0
  }
}

function formatSize(kb: number) {
  if (!kb) return '?'
  if (kb >= 1048576) return (kb / 1048576).toFixed(1) + ' GB'
  if (kb >= 1024) return (kb / 1024).toFixed(1) + ' MB'
  return kb.toFixed(0) + ' KB'
}

async function toggleModelStar() {
  if (!model.value) return
  starLoading.value = true
  try {
    if (isStarred.value) {
      await api.unstarModel(model.value.id)
      isStarred.value = false
    } else {
      await api.starModel(model.value.id)
      isStarred.value = true
    }
  } catch { /* ignore */ }
  finally { starLoading.value = false }
}

async function fetchModelStar() {
  if (!token.value || !model.value) return
  try {
    const res = await api.isModelStarred(model.value.id)
    if (res.code === 0) {
      isStarred.value = res.data?.starred || false
    }
  } catch { /* ignore */ }
}

async function loadModel() {
  loading.value = true
  error.value = ''
  model.value = null
  currentImage.value = null
  isStarred.value = false
  try {
    const id = Number(route.params.id)
    const res = await api.getModel(id)
    if (res.code === 0) {
      model.value = res.data
    } else {
      error.value = 'error'
      toast.error(res.message || t('errors.notFound'), res.code)
      navigateTo('/models')
    }
  } catch (e: any) {
    error.value = 'error'
    toast.error(e.message || t('errors.loadFailed'))
    navigateTo('/models')
  } finally {
    loading.value = false
  }
  if (model.value) {
    currentImage.value = images.value[0] || null
    await fetchModelStar()
  }
}

watch(() => route.params.id, loadModel, { immediate: true })
</script>

<style scoped>
.download-btn { min-width: 70px; }
.download-btn .label-dl { display: inline; }
.download-btn .label-login { display: none; }
.download-btn:hover .label-dl { display: none; }
.download-btn:hover .label-login { display: inline; }
</style>
