<template>
  <div
    :class="zoomed
      ? 'fixed inset-0 z-[10001] flex items-center justify-center p-2 sm:p-6'
      : 'relative h-full w-full bg-default'"
  >
    <!-- Backdrop -->
    <div
      v-if="zoomed"
      class="absolute inset-0 bg-black/60 backdrop-blur-sm"
      @click="zoomed = false"
    />

    <!-- Content box -->
    <div
      :class="zoomed
        ? 'relative h-full w-full max-w-[96rem] overflow-hidden rounded-2xl border border-default bg-default shadow-2xl'
        : 'absolute inset-0 h-full w-full overflow-hidden'"
    >
      <UButton
        @click="$emit('close')"
        icon="i-lucide-x"
        color="neutral"
        variant="solid"
        size="xs"
        square
        :class="[connected ? 'top-10' : 'top-2', 'absolute left-2 z-10 opacity-85 shadow-lg']"
        :title="t('workflows.closePreview')"
        :aria-label="t('workflows.closePreview')"
      />

      <div :class="[connected ? 'top-10' : 'top-2', 'absolute right-2 left-11 z-10 flex flex-wrap items-center justify-end gap-2 sm:left-auto']">
        <template v-if="!connected">
          <select v-model="connectionMode" class="h-8 rounded-md border border-default bg-default px-2 text-xs text-default shadow-lg outline-none focus:border-primary focus:ring-2 focus:ring-primary/20">
            <option value="direct">{{ t('workflows.directMode') }}</option>
            <option value="proxy">{{ t('workflows.proxyMode') }}</option>
          </select>
          <input v-model="backendUrl" type="text" :placeholder="connectionMode === 'direct' ? t('workflows.localPlaceholder') : t('workflows.remotePlaceholder')" class="h-8 min-w-28 flex-1 rounded-md border border-default bg-default px-2 text-xs text-highlighted shadow-lg outline-none placeholder:text-dimmed focus:border-primary focus:ring-2 focus:ring-primary/20 sm:w-44 sm:flex-none" @keyup.enter="connect" />
          <UButton @click="connect" :disabled="!backendUrl.trim()" :loading="connecting" :label="t('workflows.connect')" size="xs" class="shadow-lg" />
        </template>
        <template v-else>
          <span class="size-2 shrink-0 rounded-full bg-success ring-4 ring-success/15" />
          <span class="hidden max-w-40 truncate rounded-md bg-default/90 px-2 py-1 text-xs text-muted shadow sm:inline">{{ backendUrl }}</span>
          <UBadge color="neutral" variant="solid" class="hidden sm:inline-flex">{{ connectionMode === 'direct' ? t('workflows.directMode') : t('workflows.proxyMode') }}</UBadge>
          <UButton
            v-if="connectionMode === 'direct'"
            @click="missingModels.length ? downloadMissingModels() : checkModels()"
            :label="missingModels.length ? t('workflows.downloadMissingModels').replace('{count}', String(missingModels.length)) : t('workflows.checkModels')"
            icon="i-lucide-package-search"
            :loading="checkingModels || queueingModels"
            :disabled="!bridgeReady || (missingModels.length > 0 && !comfy.downloaderAvailable.value)"
            size="xs"
            class="shadow-lg"
          />
          <UButton @click="disconnect" :label="t('workflows.disconnect')" color="neutral" variant="solid" size="xs" class="shadow-lg" />
        </template>
        <UButton
          @click="zoomed = !zoomed"
          :icon="zoomed ? 'i-lucide-minimize-2' : 'i-lucide-maximize-2'"
          color="neutral"
          variant="solid"
          size="xs"
          square
          class="shadow-lg"
          :title="zoomed ? t('workflows.minimize') : t('workflows.enlarge')"
          :aria-label="zoomed ? t('workflows.minimize') : t('workflows.enlarge')"
        />
      </div>

      <div v-if="connError" class="absolute top-24 right-2 z-10 max-w-xs rounded-lg bg-error px-3 py-2 text-xs text-white shadow-lg sm:top-12">{{ t('workflows.connectFailed') }}</div>

      <iframe ref="previewFrame" v-if="previewUrl" :key="previewKey" :src="previewUrl" :title="t('workflows.previewGraph')" class="h-full w-full border-0"></iframe>
    </div>

    <!-- Direct Warning Popup -->
    <div
      v-if="showDirectPopup"
      class="fixed inset-0 z-[10002] flex items-center justify-center bg-black/60 p-4 backdrop-blur-sm"
      @click.self="showDirectPopup = false"
    >
      <UCard class="w-full max-w-sm shadow-2xl">
        <div class="mb-4 flex items-start justify-between gap-4">
          <span class="grid size-10 place-items-center rounded-full bg-warning/10 text-warning">
            <UIcon name="i-lucide-triangle-alert" class="size-5" />
          </span>
          <UButton @click="showDirectPopup = false" icon="i-lucide-x" color="neutral" variant="ghost" size="xs" square :aria-label="t('workflows.cancel')" />
        </div>
        <p class="mb-6 text-sm leading-relaxed text-default">{{ popupMessage }}</p>
        <div class="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
          <UButton @click="showDirectPopup = false" :label="t('workflows.cancel')" color="neutral" variant="soft" class="justify-center" />
          <UButton @click="confirmConnect" :label="t('workflows.ok')" class="justify-center" />
        </div>
      </UCard>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useLocale } from '~/composables/useLocale'
import { randomId } from '~/utils/ids'

const { t } = useLocale()

interface WorkflowModelRef {
  civitai_model_id: number
  civitai_version_id: number
  civitai_file_id: number
  file_name?: string
  workflow_model_path?: string
  folder_key?: string
  model_name?: string
  node_id?: string
}

interface MissingModel {
  nodeId: string | number
  widgetName: string
  name: string
  directory?: string
  ref: WorkflowModelRef
}

const props = defineProps<{ workflowJson: string; workflowId: number; modelRefs?: WorkflowModelRef[] }>()
defineEmits<{ close: [] }>()

const zoomed = ref(false)
const comfy = useComfyConnection()
const { backendUrl, connectionMode, connected, connecting } = comfy
const connError = computed(() => Boolean(comfy.connectionError.value))
const previewKey = ref(0)
const showDirectPopup = ref(false)
const previewFrame = ref<HTMLIFrameElement | null>(null)
const bridgeReady = ref(false)
const checkingModels = ref(false)
const queueingModels = ref(false)
const missingModels = ref<MissingModel[]>([])
const downloads = useComfyDownloads()
const api = useAPI()
const toast = useAppToast()
const popupKind = ref<'proxyWarning' | 'directWarning' | ''>('')
const popupMessage = computed(() => popupKind.value ? t(`workflows.${popupKind.value}`) : '')

const config = useRuntimeConfig()

function toBase64(str: string): string {
  const encoder = new TextEncoder()
  const bytes = encoder.encode(str)
  let binary = ''
  for (let i = 0; i < bytes.length; i++) {
    binary += String.fromCharCode(bytes[i]!)
  }
  return btoa(binary)
}

const previewUrl = computed(() => {
  if (!props.workflowJson) return ''
  const b64 = toBase64(props.workflowJson)
  let url = `${config.public.apiBase}/preview/workflow?data=${encodeURIComponent(b64)}`
  if (connected.value && backendUrl.value.trim()) {
    url += '&backend=' + encodeURIComponent(backendUrl.value.trim())
    if (connectionMode.value === 'direct') {
      url += '&__direct=1'
    }
  }
  return url
})

function normalizedPath(value: string) {
  return value.replace(/\\/g, '/').replace(/^\.\//, '').toLowerCase()
}

function findModelRef(candidate: Omit<MissingModel, 'ref'>) {
  const name = normalizedPath(candidate.name)
  const refs = (props.modelRefs || []).filter(ref =>
    ref.civitai_model_id > 0 && ref.civitai_version_id > 0
      && (!ref.node_id || String(ref.node_id) === String(candidate.nodeId)))
  const exact = refs.filter(ref => normalizedPath(ref.workflow_model_path || '') === name)
  if (exact.length === 1) return exact[0]
  const basename = name.split('/').pop()
  const legacy = refs.filter(ref => [ref.file_name, ref.model_name]
    .some(value => value && normalizedPath(value).split('/').pop() === basename))
  if (legacy.length === 1) return legacy[0]
  return refs.length === 1 ? refs[0] : undefined
}

async function resolveLegacyFile(model: MissingModel) {
  if (model.ref.civitai_file_id > 0) return model
  const response = await api.getModelVersion(model.ref.civitai_version_id)
  const files = Array.isArray(response.data?.files) ? response.data.files : []
  const basename = normalizedPath(model.name).split('/').pop()
  const exact = files.filter((file: any) => normalizedPath(file.name || '').split('/').pop() === basename)
  let file = exact.length === 1 ? exact[0] : undefined
  if (!file && files.length) {
    const choices = files.map((item: any) => `${item.id}: ${item.name}`).join('\n')
    const selected = window.prompt(`${t('workflows.selectLegacyFile')}\n\n${choices}`)
    file = files.find((item: any) => String(item.id) === selected?.trim())
  }
  return file ? { ...model, ref: { ...model.ref, civitai_file_id: Number(file.id), file_name: file.name } } : undefined
}

function bridgeRequest(action: 'refreshMissingModels' | 'applyInstalledModel', payload?: Record<string, unknown>) {
  return new Promise<any>((resolve, reject) => {
    const target = previewFrame.value?.contentWindow
    if (!target) return reject(new Error('Preview is unavailable'))
    const requestId = randomId()
    const timeout = window.setTimeout(() => {
      window.removeEventListener('message', receive)
      reject(new Error('Preview request timed out'))
    }, 10000)
    function receive(event: MessageEvent) {
      if (event.source !== target || event.origin !== new URL(previewUrl.value, window.location.href).origin
        || event.data?.type !== 'workflow-preview/response' || event.data.requestId !== requestId) return
      window.clearTimeout(timeout)
      window.removeEventListener('message', receive)
      event.data.ok ? resolve(event.data.result) : reject(new Error(event.data.error || 'Preview request failed'))
    }
    window.addEventListener('message', receive)
    target.postMessage({ type: 'workflow-preview/request', requestId, action, ...(payload ? { payload } : {}) }, new URL(previewUrl.value, window.location.href).origin)
  })
}

async function checkModels(silent = false) {
  checkingModels.value = true
  try {
    const result = await bridgeRequest('refreshMissingModels')
    const candidates = Array.isArray(result?.candidates) ? result.candidates : []
    const matched = candidates
      .filter((candidate: any) => candidate?.isMissing !== false && candidate.nodeId != null && candidate.widgetName && candidate.name)
      .map((candidate: any) => ({
        nodeId: candidate.nodeId,
        widgetName: candidate.widgetName,
        name: candidate.name,
        directory: candidate.directory,
        ref: findModelRef(candidate),
      }))
      .filter((candidate: any): candidate is MissingModel => Boolean(candidate.ref))
    missingModels.value = (await Promise.all(matched.map(resolveLegacyFile))).filter(Boolean) as MissingModel[]
    if (!silent) toast.success(missingModels.value.length
      ? t('workflows.missingModelsFound').replace('{count}', String(missingModels.value.length))
      : t('workflows.noMissingModels'))
  } catch (error: any) {
    if (!silent) toast.error(error.message || t('errors.loadFailed'))
  } finally {
    checkingModels.value = false
  }
}

async function downloadMissingModels() {
  queueingModels.value = true
  try {
    const artifacts = new Map<string, MissingModel[]>()
    for (const model of missingModels.value) {
      const key = `${model.ref.civitai_model_id}:${model.ref.civitai_version_id}:${model.ref.civitai_file_id}`
      artifacts.set(key, [...(artifacts.get(key) || []), model])
    }
    await Promise.all([...artifacts.values()].map(models => {
      const first = models[0]!
      return downloads.enqueueManifest({
        model_id: first.ref.civitai_model_id,
        version_id: first.ref.civitai_version_id,
        file_id: first.ref.civitai_file_id,
        filename: first.ref.file_name,
        folder_key: first.directory || first.ref.folder_key,
        context_id: `workflow:${props.workflowId}`,
        bindings: models.map(model => ({ nodeId: model.nodeId, widgetName: model.widgetName, directory: model.directory })),
      })
    }))
    toast.success(t('downloads.queued'))
    missingModels.value = []
  } catch (error: any) {
    toast.error(error.message || t('errors.downloadFailed'))
  } finally {
    queueingModels.value = false
  }
}

function receiveReady(event: MessageEvent) {
  if (event.source === previewFrame.value?.contentWindow
    && event.origin === new URL(previewUrl.value, window.location.href).origin
    && event.data?.type === 'workflow-preview/ready'
    && !bridgeReady.value) {
    bridgeReady.value = true
    if (connected.value) void checkModels(true)
  }
}

let stopCompleted: (() => void) | undefined
onMounted(() => {
  window.addEventListener('message', receiveReady)
  stopCompleted = downloads.onCompleted(task => {
    if (task.context_id !== `workflow:${props.workflowId}`) return
    for (const binding of task.bindings || []) {
      bridgeRequest('applyInstalledModel', {
        ...binding,
        relativeFilename: task.filename,
      }).catch(() => {})
    }
  })
})
onUnmounted(() => {
  window.removeEventListener('message', receiveReady)
  stopCompleted?.()
})

function connect() {
  const url = backendUrl.value.trim()
  if (!url) return

  if (connectionMode.value === 'proxy') {
    popupKind.value = 'proxyWarning'
    showDirectPopup.value = true
    return
  }

  if (
    connectionMode.value === 'direct'
    && typeof window !== 'undefined'
    && window.location.protocol === 'https:'
  ) {
    try {
      const u = new URL(url)
      if (u.hostname !== 'localhost' && u.hostname !== '127.0.0.1' && u.hostname !== '[::1]') {
        popupKind.value = 'directWarning'
        showDirectPopup.value = true
        return
      }
    } catch {}
  }
  doConnect()
}

function confirmConnect() {
  showDirectPopup.value = false
  doConnect()
}

async function doConnect() {
  bridgeReady.value = false
  missingModels.value = []
  const success = connectionMode.value === 'direct'
    ? await comfy.connectDirect()
    : comfy.connectProxy()
  if (success) previewKey.value++
}

function disconnect() {
  comfy.disconnect()
  bridgeReady.value = false
  missingModels.value = []
  previewKey.value++
}
</script>
