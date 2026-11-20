<template>
  <section class="flex h-full min-h-0 flex-col overflow-hidden rounded-xl border border-default bg-default">
    <div class="flex flex-wrap items-center gap-2 border-b border-default p-2">
      <template v-if="!comfy.connected.value">
        <select v-model="comfy.connectionMode.value" :aria-label="t('workflows.connect')" class="h-8 rounded-md border border-default bg-default px-2 text-xs">
          <option value="direct">{{ t('workflows.directMode') }}</option>
          <option value="proxy">{{ t('workflows.proxyMode') }}</option>
        </select>
        <input v-model="comfy.backendUrl.value" :aria-label="t('playground.backend')" :placeholder="t('workflows.localPlaceholder')" class="h-8 min-w-32 flex-1 rounded-md border border-default bg-default px-2 text-sm" @keyup.enter="connect" />
        <UButton :label="t('workflows.connect')" :loading="comfy.connecting.value" :disabled="!comfy.backendUrl.value.trim()" size="xs" @click="connect" />
      </template>
      <template v-else>
        <UBadge color="success" variant="subtle">{{ t('downloads.connected') }}</UBadge>
        <span class="min-w-0 flex-1 truncate text-xs text-muted">{{ comfy.backendUrl.value }}</span>
        <UButton :label="t('workflows.disconnect')" color="neutral" variant="soft" size="xs" @click="comfy.disconnect" />
      </template>
      <UBadge color="neutral" variant="soft">{{ ready ? t('playground.ready') : t('playground.loading') }}</UBadge>
    </div>
    <p v-if="problem" role="alert" class="border-b border-error/30 bg-error/10 px-3 py-2 text-xs text-error">{{ problem }}</p>
    <iframe ref="frame" :src="frameURL" :key="frameKey" :title="t('playground.canvas')" class="min-h-0 flex-1 border-0" />
  </section>
</template>

<script setup lang="ts">
import type { GraphSnapshot, GraphOperation, NodeDefinition, PromptNode } from '~/types/playground'
import { randomId } from '~/utils/ids'
import { toPlain } from '~/utils/plain'

const props = defineProps<{ workflow: Record<string, unknown> | null; draftId: string }>()
const emit = defineEmits<{ snapshot: [GraphSnapshot, string]; ready: []; execution: [string, unknown] }>()
const { t } = useLocale()
const config = useRuntimeConfig()
const comfy = useComfyConnection()
const frame = ref<HTMLIFrameElement | null>(null)
const ready = ref(false)
const usable = ref(false)
const problem = ref('')
const frameKey = ref(0)
const frameBackend = ref('')
const frameMode = ref('direct')
const blank = { last_node_id: 0, last_link_id: 0, nodes: [], links: [], groups: [], version: 0.4 }
let savingTimer: ReturnType<typeof setTimeout> | undefined
let initializing = false
const pending = new Map<string, { resolve: (value: unknown) => void; reject: (error: Error) => void; timer: ReturnType<typeof setTimeout> }>()
const frameURL = computed(() => `${config.public.apiBase}/preview/workflow?mode=playground`
  + (frameBackend.value ? `&backend=${encodeURIComponent(frameBackend.value)}` : '')
  + (frameBackend.value && frameMode.value === 'direct' ? '&__direct=1' : ''))

function request(action: string, payload?: Record<string, unknown>): Promise<unknown> {
  const target = frame.value?.contentWindow
  if (!target || !ready.value) return Promise.reject(new Error(t('playground.notReady')))
  const requestId = randomId()
  return new Promise((resolve, reject) => {
    const timer = setTimeout(() => { pending.delete(requestId); reject(new Error(t('playground.requestTimeout'))) }, 30000)
    pending.set(requestId, { resolve, reject, timer })
    target.postMessage(toPlain({ type: 'workflow-preview/request', requestId, action, ...(payload ? { payload } : {}) }), new URL(frameURL.value, location.href).origin)
  })
}

function asSnapshot(value: unknown): GraphSnapshot {
  if (!value || typeof value !== 'object' || !('workflow' in value) || !('prompt' in value) || !('revision' in value) || typeof value.revision !== 'string') throw new Error(t('playground.invalidSnapshot'))
  return value as GraphSnapshot
}

async function snapshot() {
  const draftId = props.draftId
  const result = asSnapshot(await request('getGraphSnapshot'))
  emit('snapshot', result, result.draft_id || draftId)
  return result
}

async function load(workflow: Record<string, unknown>) {
  const draftId = props.draftId
  clearTimeout(savingTimer)
  initializing = true
  usable.value = false
  try {
    const result = asSnapshot(await request('loadWorkflow', { workflow, draft_id: draftId }))
    emit('snapshot', result, draftId)
    usable.value = true
    return result
  } finally { initializing = false }
}

async function catalog(): Promise<Record<string, NodeDefinition>> {
  const result = await request('getNodeCatalog')
  if (!result || typeof result !== 'object' || Array.isArray(result)) throw new Error(t('playground.invalidCatalog'))
  return result as Record<string, NodeDefinition>
}

async function missingModels(): Promise<Record<string, unknown>[]> {
  const result = await request('refreshMissingModels') as { candidates?: unknown }
  return Array.isArray(result?.candidates) ? result.candidates as Record<string, unknown>[] : []
}

async function applyInstalledModel(payload: { nodeId: string | number; widgetName: string; relativeFilename: string; directory?: string }) {
  await request('applyInstalledModel', payload)
}

async function apply(revision: string, operations?: GraphOperation[], workflow?: Record<string, PromptNode>) {
  const draftId = props.draftId
  const result = asSnapshot(await request(workflow ? 'applyWorkflow' : 'applyGraphOperations', workflow ? { revision, workflow, draft_id: draftId } : { revision, operations, draft_id: draftId }))
  emit('snapshot', result, draftId)
  return result
}

async function receive(event: MessageEvent) {
  if (event.source !== frame.value?.contentWindow || event.origin !== new URL(frameURL.value, location.href).origin) return
  const data = event.data
  if (data?.type === 'workflow-preview/response') {
    const waiter = pending.get(data.requestId)
    if (!waiter) return
    clearTimeout(waiter.timer)
    pending.delete(data.requestId)
    data.ok ? waiter.resolve(data.result) : waiter.reject(new Error(data.error || t('errors.loadFailed')))
  } else if (data?.type === 'workflow-preview/ready' && !ready.value) {
    ready.value = true
    try { await load(props.workflow || blank); problem.value = ''; emit('ready') }
    catch (error) { problem.value = error instanceof Error ? error.message : t('errors.loadFailed') }
  } else if (data?.type === 'workflow-preview/event') {
    if (data.event === 'graphChanged') {
      if (!ready.value || initializing) return
      clearTimeout(savingTimer)
      savingTimer = setTimeout(() => { snapshot().catch(error => { problem.value = error.message }) }, 500)
    } else { emit('execution', data.event, data.data) }
  }
}

async function connect() {
  if (ready.value) {
    try { await snapshot() }
    catch (error) { problem.value = error instanceof Error ? error.message : t('errors.loadFailed') }
  }
  try {
    const connected = comfy.connectionMode.value === 'direct' ? await comfy.connectDirect() : comfy.connectProxy()
    if (connected) problem.value = ''
    else problem.value = comfy.connectionError.value || t('workflows.connectFailed')
  } catch (error) { problem.value = error instanceof Error ? error.message : t('workflows.connectFailed') }
}

watch(() => [comfy.connected.value, comfy.backendUrl.value, comfy.connectionMode.value] as const, async ([connected, backend, mode]) => {
  const desired = connected ? backend : ''
  if (desired === frameBackend.value && mode === frameMode.value) return
  if (ready.value) {
    try { await snapshot() }
    catch (error) { problem.value = error instanceof Error ? error.message : t('errors.loadFailed') }
  }
  ready.value = false
  usable.value = false
  frameBackend.value = desired
  frameMode.value = mode
  frameKey.value++
})
watch(() => props.draftId, () => {
  if (ready.value) load(props.workflow || blank).catch(error => { problem.value = error.message })
})
onBeforeMount(() => { window.addEventListener('message', receive) })
onUnmounted(() => {
  window.removeEventListener('message', receive)
  clearTimeout(savingTimer)
  for (const waiter of pending.values()) { clearTimeout(waiter.timer); waiter.reject(new Error(t('playground.editorClosed'))) }
  pending.clear()
})
defineExpose({ snapshot, load, catalog, apply, missingModels, applyInstalledModel, ready: usable })
</script>
