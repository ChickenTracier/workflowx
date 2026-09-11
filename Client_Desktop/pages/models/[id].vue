<template>
  <div>
    <div v-if="loading" class="text-center py-20">
      <div class="inline-block w-8 h-8 border-2 border-purple-600 border-t-transparent rounded-full animate-spin"></div>
    </div>

    <div v-else-if="error" class="text-center py-20">
      <NuxtLink to="/" class="mt-4 inline-block text-sm text-purple-400 hover:text-purple-300">{{ t('models.back') }}</NuxtLink>
    </div>

    <template v-else-if="model">
      <NuxtLink to="/" class="inline-flex items-center gap-1 text-sm text-gray-400 hover:text-white mb-6 transition-colors">
        ← {{ t('models.back') }}
      </NuxtLink>

      <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <div class="lg:col-span-2 space-y-6">
          <div class="aspect-video bg-gray-900 rounded-xl overflow-hidden border border-gray-800">
            <img
              v-if="currentImage"
              :src="imageProxy.proxyUrl(currentImage.url)"
              :alt="model.name"
              loading="lazy"
              class="w-full h-full object-contain"
            />
            <div v-else class="flex items-center justify-center h-full text-gray-600 text-6xl">🎨</div>
          </div>

          <div v-if="images.length > 1" class="flex gap-2 overflow-x-auto pb-2">
            <button
              v-for="(img, i) in images"
              :key="i"
              @click="currentImage = img"
              class="flex-shrink-0 w-20 h-14 rounded-lg overflow-hidden border-2 transition-colors"
              :class="currentImage?.url === img.url ? 'border-purple-500' : 'border-gray-800 hover:border-gray-600'"
            >
              <img :src="imageProxy.proxyUrl(img.url)" loading="lazy" class="w-full h-full object-cover" />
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

        <div class="space-y-6">
          <div>
            <div class="flex items-center gap-2 mb-2">
              <span class="px-2 py-0.5 text-xs rounded-full bg-purple-600/20 text-purple-400 border border-purple-600/30">
                {{ model.type || t('models.unknown') }}
              </span>
              <span v-if="baseModel" class="px-2 py-0.5 text-xs rounded-full bg-gray-800 text-gray-400">
                {{ baseModel }}
              </span>
            </div>
            <h1 class="text-2xl font-bold text-white">{{ model.name }}</h1>
            <button
              v-if="token"
              @click="toggleModelStar"
              :disabled="starLoading"
              class="mt-2 px-3 py-1.5 text-xs rounded-lg border transition-colors"
              :class="isStarred ? 'bg-amber-600/20 text-amber-400 border-amber-600/30' : 'bg-gray-800 text-gray-400 hover:text-white border-gray-700'"
            >
              {{ isStarred ? `★ ${t('models.favorited')}` : `☆ ${t('models.favorite')}` }}
            </button>
          </div>

          <div>
            <h3 class="text-sm font-semibold text-gray-300 mb-3">{{ t('models.files') }} ({{ files.length }})</h3>
            <div class="space-y-2">
              <div
                v-for="(f, i) in files"
                :key="i"
                class="flex items-center justify-between p-3 rounded-lg bg-gray-900 border border-gray-800"
              >
                <div class="min-w-0 flex-1">
                  <p class="text-sm text-white truncate" :title="f.name">{{ f.name }}</p>
                  <p class="text-xs text-gray-500 mt-0.5">
                    {{ formatSize(f.sizeKB) }}  ·  {{ f.type || t('models.unknown') }}
                  </p>
                </div>
                <button
                  v-if="token"
                  :disabled="downloading === f.id"
                  @click="downloadFile(f)"
                  class="flex-shrink-0 ml-3 px-3 py-1.5 text-xs rounded-lg bg-purple-600 text-white hover:bg-purple-500 transition-colors disabled:opacity-50"
                >
                  {{ downloading === f.id ? '...' : t('models.download') }}
                </button>
                <NuxtLink
                  v-else
                  :to="`/login?redirect=/models/${model?.id}`"
                  class="download-btn flex-shrink-0 ml-3 px-3 py-1.5 text-xs rounded-lg bg-purple-600/30 text-purple-300 hover:bg-purple-600 hover:text-white transition-all relative text-center"
                >
                  <span class="label-dl">{{ t('models.download') }}</span>
                  <span class="label-login">{{ t('models.loginToDownload') }}</span>
                </NuxtLink>
              </div>
            </div>
          </div>
        </div>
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
const toast = useToast()

const model = ref<any>(null)
const currentImage = ref<any>(null)
const loading = ref(true)
const error = ref('')
const downloading = ref(0)
const isStarred = ref(false)
const starLoading = ref(false)

const images = computed(() => {
  return model.value?.modelVersions?.[0]?.images || model.value?.images || []
})

const files = computed(() => {
  return model.value?.modelVersions?.[0]?.files || []
})

const baseModel = computed(() => {
  return model.value?.modelVersions?.[0]?.baseModel || ''
})

async function downloadFile(file: any) {
  if (!file.downloadUrl) return
  downloading.value = file.id
  try {
    const res = await api.downloadByURL(file.downloadUrl)
    if (res.code === 0 && res.data?.url) {
      window.open(res.data.url, '_blank')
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
