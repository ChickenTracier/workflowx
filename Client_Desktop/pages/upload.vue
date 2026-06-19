<template>
  <div class="max-w-2xl mx-auto mt-12">
    <h1 class="text-2xl font-bold text-center mb-2">{{ t('upload.title') }}</h1>
    <p class="text-sm text-gray-400 text-center mb-8">{{ t('upload.subtitle') }}</p>

    <form @submit.prevent="handleSubmit" class="space-y-5">
      <!-- JSON Upload -->
      <div>
          <label class="block text-sm text-gray-400 mb-1">{{ t('upload.jsonLabel') }}</label>
        <div
          class="border-2 border-dashed rounded-xl p-8 text-center transition-colors cursor-pointer"
          :class="jsonDrag ? 'border-purple-500 bg-purple-600/5' : jsonFile ? 'border-green-700 bg-green-900/10' : 'border-gray-700 hover:border-gray-500'"
          @dragover.prevent="jsonDrag = true"
          @dragleave="jsonDrag = false"
          @drop.prevent="handleJsonDrop"
          @click="$refs.jsonInputRef?.click()"
        >
          <input ref="jsonInputRef" type="file" accept=".json" @change="handleJsonFile" class="hidden" />
          <template v-if="jsonFile">
            <p class="text-green-400 text-sm">{{ jsonFile.name }}</p>
            <p class="text-gray-500 text-xs mt-1">{{ (jsonFile.size / 1024).toFixed(1) }} KB</p>
            <button type="button" @click.stop="clearJson" class="mt-2 text-xs text-red-400 hover:text-red-300">{{ t('upload.remove') }}</button>
          </template>
          <template v-else>
            <p class="text-gray-400 text-sm">{{ t('upload.jsonHint') }}</p>
          </template>
        </div>
      </div>

      <!-- Detected Models -->
      <div v-if="detectedModels.length > 0">
        <label class="block text-sm text-gray-400 mb-2">{{ t('upload.detectedModels') }} ({{ detectedModels.length }})</label>
        <div class="space-y-2">
          <div v-for="(m, i) in detectedModels" :key="i" class="p-3 rounded-lg bg-gray-900 border border-gray-800">
            <div class="flex items-center gap-2 mb-2">
              <span class="px-2 py-0.5 text-xs rounded-full bg-purple-600/20 text-purple-400 border border-purple-600/30">{{ m.modelType }}</span>
              <span class="text-sm text-white truncate flex-1" :title="m.modelName">{{ m.modelName }}</span>
              <span class="text-xs text-gray-500">Node #{{ m.nodeID }}</span>
            </div>
            <!-- Search input -->
            <div class="relative">
              <input
                v-model="m.searchQuery"
                @keyup.enter="searchModel(i)"
                type="text"
                class="w-full pl-3 pr-16 py-2 text-xs rounded-lg bg-gray-800 border border-gray-700 text-white placeholder-gray-500 focus:outline-none focus:border-purple-600 transition-colors"
                :placeholder="t('upload.searchPlaceholder').replace('{type}', m.modelType)"
              />
              <button type="button" @click="searchModel(i)" class="absolute right-1 top-1/2 -translate-y-1/2 px-2 py-1 text-xs rounded bg-purple-600 text-white hover:bg-purple-500 transition-colors">{{ t('upload.search') }}</button>
            </div>
            <!-- Search results -->
            <div v-if="m.searchResults && m.searchResults.length > 0" class="mt-2 space-y-1 max-h-40 overflow-y-auto">
              <div
                v-for="result in m.searchResults"
                :key="result.id"
                @click="selectModel(i, result)"
                class="flex items-center gap-2 p-2 rounded cursor-pointer hover:bg-gray-800 transition-colors text-xs"
                :class="m.selectedModel?.id === result.id ? 'bg-purple-600/20 border border-purple-600/30' : 'bg-gray-800/50'"
              >
                <img v-if="result.modelVersions?.[0]?.images?.[0]?.url" :src="imageProxy.proxyUrl(result.modelVersions[0].images[0].url)" loading="lazy" class="w-8 h-8 rounded object-cover flex-shrink-0" />
                <div class="min-w-0 flex-1">
                  <p class="text-white truncate">{{ result.name }}</p>
                  <p class="text-gray-500">{{ result.type }} · {{ formatSize(result.modelVersions?.[0]?.files?.[0]?.sizeKB) }} · ↓{{ formatNum(result.stats?.downloadCount || 0) }}</p>
                </div>
                <span v-if="m.selectedModel?.id === result.id" class="text-green-400">✓</span>
              </div>
            </div>
            <div v-if="m.searching" class="mt-2 text-xs text-gray-500">{{ t('upload.searching') }}</div>
          </div>
        </div>
      </div>

      <!-- Title -->
      <div>
        <label class="block text-sm text-gray-400 mb-1">{{ t('upload.titleLabel') }}</label>
        <input v-model="title" type="text" required maxlength="256" class="w-full px-4 py-3 rounded-xl bg-gray-900 border border-gray-800 text-white placeholder-gray-500 focus:outline-none focus:border-purple-600 transition-colors" :placeholder="t('upload.titlePlaceholder')" />
      </div>

      <!-- Description -->
      <div>
        <label class="block text-sm text-gray-400 mb-1">{{ t('upload.descLabel') }}</label>
        <textarea v-model="description" rows="3" maxlength="5000" class="w-full px-4 py-3 rounded-xl bg-gray-900 border border-gray-800 text-white placeholder-gray-500 focus:outline-none focus:border-purple-600 transition-colors resize-none" :placeholder="t('upload.descPlaceholder')"></textarea>
      </div>

      <!-- Category + Tags -->
      <div class="grid grid-cols-2 gap-4">
        <div>
          <label class="block text-sm text-gray-400 mb-1">{{ t('upload.categoryLabel') }}</label>
          <input v-model="category" type="text" maxlength="64" class="w-full px-4 py-3 rounded-xl bg-gray-900 border border-gray-800 text-white placeholder-gray-500 focus:outline-none focus:border-purple-600 transition-colors" :placeholder="t('upload.categoryPlaceholder')" />
        </div>
        <div>
          <label class="block text-sm text-gray-400 mb-1">{{ t('upload.tagsLabel') }}</label>
          <input v-model="tags" type="text" class="w-full px-4 py-3 rounded-xl bg-gray-900 border border-gray-800 text-white placeholder-gray-500 focus:outline-none focus:border-purple-600 transition-colors" :placeholder="t('upload.tagsPlaceholder')" />
        </div>
      </div>

      <!-- Cover Image -->
      <div>
        <label class="block text-sm text-gray-400 mb-1">{{ t('upload.coverLabel') }}</label>
        <div
          class="border-2 border-dashed rounded-xl p-8 text-center transition-colors cursor-pointer"
          :class="imgDrag ? 'border-purple-500 bg-purple-600/5' : coverFile ? 'border-green-700 bg-green-900/10' : 'border-gray-700 hover:border-gray-500'"
          @dragover.prevent="imgDrag = true"
          @dragleave="imgDrag = false"
          @drop.prevent="handleImgDrop"
          @click="$refs.imgInputRef?.click()"
        >
          <input ref="imgInputRef" type="file" accept=".jpg,.jpeg,.png,.webp" @change="handleImgFile" class="hidden" />
          <template v-if="coverPreview">
            <img :src="coverPreview" class="max-h-32 mx-auto rounded-lg mb-2" />
            <p class="text-green-400 text-sm">{{ coverFile?.name }}</p>
            <button type="button" @click.stop="clearCover" class="mt-2 text-xs text-red-400 hover:text-red-300">{{ t('upload.remove') }}</button>
          </template>
          <template v-else>
            <p class="text-gray-400 text-sm">{{ t('upload.coverHint') }}</p>
            <p class="text-gray-600 text-xs mt-1">{{ t('upload.coverFormats') }}</p>
          </template>
        </div>
      </div>

      <div class="flex items-center gap-3">
        <input v-model="isPublic" type="checkbox" id="public" class="w-4 h-4 rounded accent-purple-600" />
        <label for="public" class="text-sm text-gray-400">{{ t('upload.publicLabel') }}</label>
      </div>

      <p v-if="error" class="text-red-400 text-sm">{{ error }}</p>
      <p v-if="success" class="text-green-400 text-sm">{{ success }}</p>

      <button type="submit" :disabled="uploading || !jsonFile || !title"
        class="w-full py-3 rounded-xl bg-purple-600 text-white hover:bg-purple-500 disabled:opacity-50 transition-colors flex items-center justify-center gap-2">
        <span v-if="uploading" class="inline-block w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></span>
        {{ uploading ? t('upload.uploading') : t('upload.submit') }}
      </button>
    </form>
  </div>
</template>

<script setup lang="ts">
const { t } = useLocale()
const api = useAPI()
const imageProxy = useImageProxy()
const router = useRouter()

const jsonFile = ref<File | null>(null)
const jsonContent = ref('')
const jsonDrag = ref(false)
const jsonInputRef = ref<HTMLInputElement | null>(null)
const coverFile = ref<File | null>(null)
const coverPreview = ref('')
const imgDrag = ref(false)
const imgInputRef = ref<HTMLInputElement | null>(null)

const title = ref('')
const description = ref('')
const category = ref('')
const tags = ref('')
const isPublic = ref(true)
const error = ref('')
const success = ref('')
const uploading = ref(false)

interface DetectedModel {
  nodeID: string
  modelName: string
  modelType: string
  nodeType: string
  searchQuery: string
  searching: boolean
  searchResults: any[]
  selectedModel: any
}
const detectedModels = ref<DetectedModel[]>([])

onMounted(() => {
  if (!useCookie('token').value) navigateTo('/login')
})

function parseJsonModels(json: string): DetectedModel[] {
  try {
    const wf = JSON.parse(json)
    const models: DetectedModel[] = []
    const typeMap: Record<string, string> = {
      CheckpointLoaderSimple: 'Checkpoint', CheckpointLoader: 'Checkpoint',
      unCLIPCheckpointLoader: 'Checkpoint', 'Load Checkpoint': 'Checkpoint',
      LoraLoader: 'LoRA', LoraLoaderModelOnly: 'LoRA', LoRALoader: 'LoRA',
      VAELoader: 'VAE', 'VAE Loader': 'VAE',
      ControlNetLoader: 'ControlNet', DiffControlNetLoader: 'ControlNet',
      ControlNetLoaderAdvanced: 'ControlNet', ControlNetApply: 'ControlNet',
      ControlNetApplyAdvanced: 'ControlNet',
      UpscaleModelLoader: 'Upscaler',
      CLIPLoader: 'TextualInversion', CLIPVisionLoader: 'CLIP', DualCLIPLoader: 'CLIP',
      IPAdapterModelLoader: 'IPAdapter', IPAdapterUnifiedLoader: 'IPAdapter',
      UNETLoader: 'UNET', 'UNET Loader': 'UNET',
      StyleModelLoader: 'Style', GLIGENLoader: 'GLIGEN',
      HypernetworkLoader: 'Hypernetwork',
      PhotoMakerLoader: 'PhotoMaker', InstantIDModelLoader: 'InstantID',
    }
    const guiKeyMap: Record<string, string> = {
      CheckpointLoaderSimple: 'ckpt_name', VAELoader: 'vae_name',
      LoraLoader: 'lora_name', ControlNetLoader: 'control_net_name',
      UpscaleModelLoader: 'model_name', CLIPLoader: 'clip_name',
    }

    for (const [nodeID, node] of Object.entries(wf.nodes || {})) {
      const n = node as any
      const nodeType = n.class_type || n.type
      const modelType = typeMap[nodeType]
      if (!modelType) continue

      let modelName = ''
      const key = guiKeyMap[nodeType] || 'model_name'
      if (n.inputs?.[key]) { modelName = String(n.inputs[key]) }
      else if (n.widgets_values?.length > 0) {
        modelName = String(n.widgets_values[0])
        if (modelName.toLowerCase().endsWith('.safetensors')) modelName = modelName.slice(0, -'.safetensors'.length)
      }
      if (!modelName || modelName === 'none') continue

      models.push({
        nodeID, modelName, modelType, nodeType,
        searchQuery: modelName,
        searching: false,
        searchResults: [],
        selectedModel: null,
      })
    }
    return models
  } catch { return [] }
}

function handleJsonFile(e: Event) {
  const f = (e.target as HTMLInputElement).files?.[0]
  if (!f) return
  jsonFile.value = f
  readJson(f)
}

function handleJsonDrop(e: DragEvent) {
  jsonDrag.value = false
  const f = e.dataTransfer?.files[0]
  if (f && f.name.endsWith('.json')) { jsonFile.value = f; readJson(f) }
}

function readJson(file: File) {
  const reader = new FileReader()
  reader.onload = () => {
    jsonContent.value = reader.result as string
    detectedModels.value = parseJsonModels(reader.result as string)
  }
  reader.readAsText(file)
}

function clearJson() { jsonFile.value = null; jsonContent.value = ''; detectedModels.value = [] }

function handleImgFile(e: Event) {
  const f = (e.target as HTMLInputElement).files?.[0]
  if (!f) return
  coverFile.value = f
  const reader = new FileReader()
  reader.onload = () => { coverPreview.value = reader.result as string }
  reader.readAsDataURL(f)
}

function handleImgDrop(e: DragEvent) {
  imgDrag.value = false
  const f = e.dataTransfer?.files[0]
  if (f && /\.(jpg|jpeg|png|webp)$/i.test(f.name)) {
    coverFile.value = f
    const reader = new FileReader()
    reader.onload = () => { coverPreview.value = reader.result as string }
    reader.readAsDataURL(f)
  }
}

function clearCover() { coverFile.value = null; coverPreview.value = '' }

async function searchModel(idx: number) {
  const m = detectedModels.value[idx]
  if (!m) return
  m.searching = true
  try {
    const res = await api.searchModels({ query: m.searchQuery, limit: '20', type: m.modelType })
    if (res.code === 0) m.searchResults = res.data.items || []
  } catch { m.searchResults = [] }
  finally { m.searching = false }
}

function selectModel(idx: number, model: any) {
  const m = detectedModels.value[idx]
  m.selectedModel = m.selectedModel?.id === model.id ? null : model
}

function formatSize(kb: number) {
  if (!kb) return '?'
  if (kb >= 1048576) return (kb / 1048576).toFixed(1) + ' GB'
  if (kb >= 1024) return (kb / 1024).toFixed(1) + ' MB'
  return kb.toFixed(0) + ' KB'
}

function formatNum(n: number) {
  if (n >= 1000000) return (n / 1000000).toFixed(1) + 'M'
  if (n >= 1000) return (n / 1000).toFixed(1) + 'K'
  return String(n)
}

async function handleSubmit() {
  error.value = ''
  success.value = ''
  uploading.value = true
  try {
    let coverURL = ''
    if (coverFile.value) {
      const form = new FormData()
      form.append('file', coverFile.value)
      const uploadRes = await api.upload('/upload', form)
      if (uploadRes.code !== 0) throw new Error(uploadRes.message || t('errors.imageUploadFailed'))
      coverURL = uploadRes.data.url
    }

    const res = await api.createWorkflow({
      title: title.value,
      description: description.value,
      workflow_json: jsonContent.value,
      cover_url: coverURL,
      category: category.value,
      tags: tags.value,
      is_public: isPublic.value,
      model_refs: detectedModels.value
        .filter(m => m.selectedModel)
        .map(m => ({
          model_name: m.modelName,
          model_type: m.modelType,
          node_id: m.nodeID,
          civitai_model_id: m.selectedModel.id,
          civitai_version_id: m.selectedModel.modelVersions?.[0]?.id || 0,
          download_url: `https://civitai.com/models/${m.selectedModel.id}`,
          preview_url: m.selectedModel.modelVersions?.[0]?.images?.[0]?.url || '',
        })),
    })

    if (res.code === 0) {
      success.value = t('upload.uploaded')
      setTimeout(() => navigateTo(`/workflows/${res.data.id}`), 1500)
    } else {
      error.value = res.message || t('errors.uploadFailed')
    }
  } catch (e: any) { error.value = e.message || t('errors.networkError') }
  finally { uploading.value = false }
}
</script>
