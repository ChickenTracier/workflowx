<template>
  <main class="mx-auto w-full max-w-5xl px-4 py-8 sm:py-12">
    <header class="mx-auto mb-8 max-w-2xl text-center">
      <div class="mx-auto mb-4 grid size-12 place-items-center rounded-2xl bg-primary/10 text-primary ring-1 ring-primary/20">
        <UIcon name="i-lucide-cloud-upload" class="size-6" />
      </div>
      <h1 class="text-3xl font-semibold tracking-tight text-highlighted sm:text-4xl">{{ t('upload.title') }}</h1>
      <p class="mt-3 text-sm leading-6 text-muted sm:text-base">{{ t('upload.subtitle') }}</p>
    </header>

    <form class="space-y-6" @submit.prevent="handleSubmit">
      <UCard :ui="{ header: 'p-5 sm:px-6', body: 'p-5 sm:p-6' }">
        <template #header>
          <div class="flex items-center gap-3">
            <span class="grid size-9 place-items-center rounded-xl bg-primary/10 text-primary"><UIcon name="i-lucide-workflow" class="size-4" /></span>
            <div>
              <h2 class="font-semibold text-highlighted">{{ t('upload.jsonLabel') }}</h2>
              <p class="text-xs text-muted">{{ t('upload.jsonHint') }}</p>
            </div>
          </div>
        </template>

        <div
          class="group rounded-2xl border-2 border-dashed p-6 text-center transition sm:p-10"
          :class="jsonDrag ? 'border-primary bg-primary/5' : jsonFile ? 'border-success/60 bg-success/5' : 'cursor-pointer border-default hover:border-primary/60 hover:bg-elevated/60'"
          role="button"
          tabindex="0"
          @dragover.prevent="jsonDrag = true"
          @dragleave="jsonDrag = false"
          @drop.prevent="handleJsonDrop"
          @click="jsonInputRef?.click()"
          @keydown.enter.prevent="jsonInputRef?.click()"
          @keydown.space.prevent="jsonInputRef?.click()"
        >
          <input ref="jsonInputRef" type="file" accept=".json" class="sr-only" @change="handleJsonFile" />
          <template v-if="jsonFile">
            <span class="mx-auto mb-3 grid size-11 place-items-center rounded-full bg-success/10 text-success"><UIcon name="i-lucide-file-check-2" class="size-5" /></span>
            <p class="truncate text-sm font-medium text-highlighted">{{ jsonFile.name }}</p>
            <p class="mt-1 text-xs text-muted">{{ (jsonFile.size / 1024).toFixed(1) }} KB</p>
            <UButton type="button" :label="t('upload.remove')" icon="i-lucide-trash-2" color="error" variant="ghost" size="xs" class="mt-3" @click.stop="clearJson" />
          </template>
          <template v-else>
            <span class="mx-auto mb-3 grid size-11 place-items-center rounded-full bg-elevated text-muted transition group-hover:text-primary"><UIcon name="i-lucide-file-json-2" class="size-5" /></span>
            <p class="text-sm font-medium text-toned">{{ t('upload.jsonHint') }}</p>
          </template>
        </div>

        <div v-if="detectedModels.length > 0" class="mt-6">
          <USeparator class="mb-6" />
          <div class="mb-3 flex items-center justify-between gap-3">
            <h3 class="text-sm font-semibold text-highlighted">{{ t('upload.detectedModels') }}</h3>
            <UBadge :label="String(detectedModels.length)" color="neutral" variant="subtle" />
          </div>
          <div class="space-y-3">
            <div v-for="(m, i) in detectedModels" :key="i" class="rounded-xl border border-default bg-elevated/40 p-4">
              <div class="mb-3 flex min-w-0 items-center gap-2">
                <UBadge :label="m.modelType" variant="subtle" />
                <span class="min-w-0 flex-1 truncate text-sm font-medium text-highlighted" :title="m.modelName">{{ m.modelName }}</span>
                <span class="shrink-0 text-xs text-muted">{{ t('workflows.node') }} #{{ m.nodeID }}</span>
              </div>
              <UInput v-model="m.searchQuery" type="text" size="lg" icon="i-lucide-search" class="w-full" :placeholder="t('upload.searchPlaceholder').replace('{type}', m.modelType)" @keyup.enter="searchModel(i)">
                <template #trailing>
                  <UButton type="button" :label="t('upload.search')" size="xs" :loading="m.searching" @click="searchModel(i)" />
                </template>
              </UInput>
              <div v-if="m.searchResults && m.searchResults.length > 0" class="mt-3 max-h-52 space-y-1 overflow-y-auto pr-1">
                <button
                  v-for="result in m.searchResults"
                  :key="result.id"
                  type="button"
                  class="flex w-full items-center gap-3 rounded-lg border p-2 text-left text-xs transition"
                  :class="m.selectedModel?.id === result.id ? 'border-primary/40 bg-primary/10' : 'border-transparent hover:bg-elevated'"
                  @click="selectModel(i, result)"
                >
                  <img v-if="result.modelVersions?.[0]?.images?.[0]?.url" :src="imageProxy.proxyUrl(result.modelVersions[0].images[0].url)" loading="lazy" class="size-10 shrink-0 rounded-lg object-cover" />
                  <span v-else class="grid size-10 shrink-0 place-items-center rounded-lg bg-muted"><UIcon name="i-lucide-box" class="size-4 text-dimmed" /></span>
                  <span class="min-w-0 flex-1">
                    <span class="block truncate font-medium text-highlighted">{{ result.name }}</span>
                    <span class="mt-0.5 block truncate text-muted">{{ result.type }} · {{ formatSize(result.modelVersions?.[0]?.files?.[0]?.sizeKB) }} · ↓{{ formatNum(result.stats?.downloadCount || 0) }}</span>
                  </span>
                  <UIcon v-if="m.selectedModel?.id === result.id" name="i-lucide-circle-check" class="size-5 shrink-0 text-success" />
                </button>
              </div>
              <p v-if="m.searching" class="mt-3 flex items-center gap-2 text-xs text-muted"><UIcon name="i-lucide-loader-circle" class="size-3.5 animate-spin" />{{ t('upload.searching') }}</p>
              <div v-if="m.selectedModel" class="mt-3 grid gap-3 sm:grid-cols-2">
                <label class="text-xs font-medium text-muted">
                  {{ t('upload.versionLabel') }}
                  <select :value="m.selectedVersion?.id || ''" required class="mt-1 h-9 w-full rounded-md border border-default bg-default px-2 text-sm text-highlighted" @change="selectVersion(i, ($event.target as HTMLSelectElement).value)">
                    <option value="" disabled>{{ t('upload.selectVersion') }}</option>
                    <option v-for="version in m.selectedModel.modelVersions || []" :key="version.id" :value="version.id">{{ version.name }}</option>
                  </select>
                </label>
                <label class="text-xs font-medium text-muted">
                  {{ t('upload.fileLabel') }}
                  <select :value="m.selectedFile?.id || ''" :disabled="!m.selectedVersion" required class="mt-1 h-9 w-full rounded-md border border-default bg-default px-2 text-sm text-highlighted disabled:opacity-50" @change="selectFile(i, ($event.target as HTMLSelectElement).value)">
                    <option value="" disabled>{{ t('upload.selectFile') }}</option>
                    <option v-for="file in m.selectedVersion?.files || []" :key="file.id" :value="file.id">{{ file.name }} · {{ formatSize(file.sizeKB) }}</option>
                  </select>
                </label>
              </div>
            </div>
          </div>
        </div>
      </UCard>

      <UCard :ui="{ header: 'p-5 sm:px-6', body: 'p-5 sm:p-6' }">
        <template #header>
          <div class="flex items-center gap-3">
            <span class="grid size-9 place-items-center rounded-xl bg-primary/10 text-primary"><UIcon name="i-lucide-file-pen-line" class="size-4" /></span>
            <h2 class="font-semibold text-highlighted">{{ t('upload.titleLabel') }}</h2>
          </div>
        </template>
        <div class="space-y-5">
          <UFormField :label="t('upload.titleLabel')" required>
            <UInput v-model="title" type="text" required maxlength="256" size="lg" class="w-full" :placeholder="t('upload.titlePlaceholder')" />
          </UFormField>
          <UFormField :label="t('upload.descLabel')">
            <UTextarea v-model="description" :rows="4" maxlength="5000" autoresize class="w-full" :placeholder="t('upload.descPlaceholder')" />
          </UFormField>
          <div class="grid gap-5 sm:grid-cols-2">
            <UFormField :label="t('upload.categoryLabel')">
              <UInput v-model="category" type="text" maxlength="64" size="lg" class="w-full" :placeholder="t('upload.categoryPlaceholder')" />
            </UFormField>
            <UFormField :label="t('upload.tagsLabel')">
              <UInput v-model="tags" type="text" size="lg" icon="i-lucide-tags" class="w-full" :placeholder="t('upload.tagsPlaceholder')" />
            </UFormField>
          </div>
        </div>
      </UCard>

      <UCard :ui="{ header: 'p-5 sm:px-6', body: 'p-5 sm:p-6' }">
        <template #header>
          <div class="flex items-center gap-3">
            <span class="grid size-9 place-items-center rounded-xl bg-primary/10 text-primary"><UIcon name="i-lucide-image" class="size-4" /></span>
            <h2 class="font-semibold text-highlighted">{{ t('upload.coverLabel') }}</h2>
          </div>
        </template>
        <div
          class="group rounded-2xl border-2 border-dashed p-6 text-center transition sm:p-8"
          :class="imgDrag ? 'border-primary bg-primary/5' : coverFile ? 'border-success/60 bg-success/5' : 'cursor-pointer border-default hover:border-primary/60 hover:bg-elevated/60'"
          role="button"
          tabindex="0"
          @dragover.prevent="imgDrag = true"
          @dragleave="imgDrag = false"
          @drop.prevent="handleImgDrop"
          @click="imgInputRef?.click()"
          @keydown.enter.prevent="imgInputRef?.click()"
          @keydown.space.prevent="imgInputRef?.click()"
        >
          <input ref="imgInputRef" type="file" accept=".jpg,.jpeg,.png,.webp" class="sr-only" @change="handleImgFile" />
          <template v-if="coverPreview">
            <img :src="coverPreview" :alt="coverFile?.name" class="mx-auto mb-3 max-h-56 rounded-xl object-contain shadow-sm" />
            <p class="truncate text-sm font-medium text-highlighted">{{ coverFile?.name }}</p>
            <UButton type="button" :label="t('upload.remove')" icon="i-lucide-trash-2" color="error" variant="ghost" size="xs" class="mt-3" @click.stop="clearCover" />
          </template>
          <template v-else>
            <span class="mx-auto mb-3 grid size-11 place-items-center rounded-full bg-elevated text-muted transition group-hover:text-primary"><UIcon name="i-lucide-image-up" class="size-5" /></span>
            <p class="text-sm font-medium text-toned">{{ t('upload.coverHint') }}</p>
            <p class="mt-1 text-xs text-muted">{{ t('upload.coverFormats') }}</p>
          </template>
        </div>
      </UCard>

      <UCard variant="subtle" :ui="{ body: 'p-5 sm:p-6' }">
        <div class="flex flex-col gap-5 sm:flex-row sm:items-center sm:justify-between">
          <UCheckbox v-model="isPublic" :label="t('upload.publicLabel')" size="lg" />
          <UButton type="submit" :label="uploading ? t('upload.uploading') : t('upload.submit')" icon="i-lucide-cloud-upload" size="xl" :loading="uploading" :disabled="uploading || !jsonFile || !title" class="w-full justify-center sm:w-auto sm:min-w-48" />
        </div>
      </UCard>
    </form>
  </main>
</template>

<script setup lang="ts">
import { useLocale } from '~/composables/useLocale'

const { t } = useLocale()
const api = useAPI()
const imageProxy = useImageProxy()
const toast = useAppToast()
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
  selectedVersion: any
  selectedFile: any
}
const detectedModels = ref<DetectedModel[]>([])

onMounted(() => {
  if (!useCookie('token').value) { navigateTo('/login?redirect=/upload'); return }
  const saved = sessionStorage.getItem('WorkflowX.Playground.publish')
  if (saved) {
    try {
      const draft = JSON.parse(saved)
      const json = JSON.stringify(draft.workflow)
      jsonContent.value = json
      jsonFile.value = new File([json], 'playground.json', { type: 'application/json' })
      detectedModels.value = parseJsonModels(json)
      title.value = draft.title || ''
      sessionStorage.removeItem('WorkflowX.Playground.publish')
    } catch { toast.error(t('playground.invalidWorkflow')) }
  }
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
      }
      if (!modelName || modelName === 'none') continue

      models.push({
        nodeID: String(n.id ?? nodeID), modelName, modelType, nodeType,
        searchQuery: modelName.replace(/\.[^.]+$/, ''),
        searching: false,
        searchResults: [],
        selectedModel: null,
        selectedVersion: null,
        selectedFile: null,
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

async function selectModel(idx: number, model: any) {
  const m = detectedModels.value[idx]
  if (!m) return
  if (m.selectedModel?.id === model.id) {
    m.selectedModel = null
    m.selectedVersion = null
    m.selectedFile = null
    return
  }
  try {
    const response = await api.getModel(Number(model.id))
    m.selectedModel = response.code === 0 ? response.data : model
  } catch {
    m.selectedModel = model
  }
  m.selectedVersion = null
  m.selectedFile = null
}

function selectVersion(idx: number, id: string) {
  const m = detectedModels.value[idx]
  if (!m) return
  m.selectedVersion = m.selectedModel?.modelVersions?.find((version: any) => String(version.id) === id) || null
  m.selectedFile = null
}

function selectFile(idx: number, id: string) {
  const m = detectedModels.value[idx]
  if (!m) return
  m.selectedFile = m.selectedVersion?.files?.find((file: any) => String(file.id) === id) || null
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
        .filter(m => m.selectedModel && m.selectedVersion && m.selectedFile)
        .map(m => ({
          model_name: m.modelName,
          model_type: m.modelType,
          node_id: m.nodeID,
          civitai_model_id: m.selectedModel.id,
          civitai_version_id: m.selectedVersion.id,
          civitai_file_id: m.selectedFile.id,
          file_name: m.selectedFile.name,
          workflow_model_path: m.modelName,
          sha256: m.selectedFile.hashes?.SHA256 || '',
          expected_size_bytes: Math.round(Number(m.selectedFile.sizeKB) * 1024),
          download_url: `https://civitai.com/models/${m.selectedModel.id}`,
          preview_url: m.selectedVersion.images?.[0]?.url || '',
        })),
    })

    if (res.code === 0) {
      toast.success(t('upload.uploaded'))
      setTimeout(() => navigateTo(`/workflows/${res.data.id}`), 1500)
    } else {
      toast.error(res.message || t('errors.uploadFailed'), res.code)
    }
  } catch (e: any) { toast.error(e.message || t('errors.networkError')) }
  finally { uploading.value = false }
}
</script>
