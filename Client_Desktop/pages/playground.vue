<template>
  <section class="flex h-[calc(100dvh-5rem)] min-h-96 flex-col gap-3">
    <div class="flex flex-wrap items-center gap-2">
      <h1 class="mr-2 text-lg font-semibold">{{ t('playground.title') }}</h1>
      <select :value="current?.id" :aria-label="t('playground.drafts')" class="h-9 max-w-48 rounded-md border border-default bg-default px-2 text-sm" @change="switchDraft(($event.target as HTMLSelectElement).value)">
        <option v-for="draft in drafts" :key="draft.id" :value="draft.id">{{ draft.title }}</option>
      </select>
      <input v-if="current" v-model="current.title" :aria-label="t('playground.draftTitle')" class="h-9 min-w-24 flex-1 rounded-md border border-default bg-default px-2 text-sm sm:max-w-48" @change="persist" />
      <UButton :label="t('playground.new')" icon="i-lucide-plus" color="neutral" variant="soft" @click="newDraft" />
      <UButton :label="t('playground.import')" icon="i-lucide-folder-open" color="neutral" variant="soft" @click="fileInput?.click()" />
      <UButton :label="t('playground.export')" :disabled="!editorReady" icon="i-lucide-download" color="neutral" variant="soft" @click="exportGraph(false)" />
      <UButton :label="t('playground.exportAPI')" :disabled="!editorReady" color="neutral" variant="ghost" @click="exportGraph(true)" />
      <UButton :label="t('playground.publish')" :disabled="!editorReady" color="neutral" variant="soft" @click="publish" />
      <UButton :label="t('playground.delete')" :disabled="!current" icon="i-lucide-trash-2" color="error" variant="ghost" @click="deleteDraft" />
      <UButton :label="'ComfyGPT'" icon="i-lucide-sparkles" color="neutral" variant="soft" @click="showChat = !showChat" />
      <span class="ml-auto text-xs" :class="saveProblem ? 'text-error' : 'text-muted'">{{ saveProblem || t('playground.saved') }}</span>
      <input ref="fileInput" type="file" accept=".json" class="sr-only" @change="importGraph" />
    </div>
    <ClientOnly>
      <div v-if="current" class="flex min-h-0 flex-1 gap-3">
        <ComfyPlayground ref="editor" class="min-w-0 flex-1" :draft-id="current.id" :workflow="current.workflow" @snapshot="saveSnapshot" @execution="onExecution" />
        <aside v-if="showChat" class="flex w-80 max-w-[45vw] shrink-0 flex-col overflow-hidden rounded-xl border border-default bg-default sm:w-96">
          <div class="flex items-center gap-2 border-b border-default p-3">
            <UIcon name="i-lucide-sparkles" class="size-4 text-primary" /><span class="font-semibold">ComfyGPT</span>
            <select v-if="token && conversations.length" :value="current.conversation_id" :aria-label="t('playground.history')" class="h-7 min-w-0 flex-1 rounded-md border border-default bg-default px-1 text-xs" @change="openConversation(($event.target as HTMLSelectElement).value)">
              <option value="">{{ t('playground.newConversation') }}</option>
              <option v-for="conversation in conversations" :key="conversation.id" :value="conversation.id">{{ conversation.title || conversation.id }}</option>
            </select>
            <UButton :label="t('playground.resetChat')" :disabled="chatBusy" size="xs" color="neutral" variant="ghost" @click="resetChat" />
          </div>
          <div ref="chatScroll" class="min-h-0 flex-1 space-y-3 overflow-y-auto p-3" aria-live="polite">
            <p v-if="!current.messages.length" class="text-sm text-muted">{{ t('playground.chatHint') }}</p>
            <div v-for="(message, index) in current.messages" :key="index" class="rounded-lg p-3 text-sm" :class="message.role === 'user' ? 'bg-primary/10' : 'bg-elevated'">
              <p class="mb-1 text-xs font-medium text-muted">{{ message.role === 'user' ? t('playground.you') : 'ComfyGPT' }}</p>
              <MarkdownMessage :content="message.content" />
              <details v-if="message.thinking" class="mt-2 text-xs text-muted">
                <summary class="cursor-pointer">{{ t('playground.thinking') }}</summary>
                <MarkdownMessage class="mt-1" :content="message.thinking" />
              </details>
              <details v-if="historyTools(message).length" class="mt-2 text-xs text-muted">
                <summary class="cursor-pointer">{{ t('playground.tools') }}</summary>
                <ToolCallCard v-for="(tool, toolIndex) in historyTools(message)" :key="toolIndex" :tool="tool" />
              </details>
            </div>
            <p v-if="chatBusy" class="text-xs text-muted">{{ t(`playground.phase.${phase}`) }}</p>
            <details v-if="thinkingText && chatBusy" open class="rounded-lg border border-default bg-elevated p-3 text-xs text-muted">
              <summary class="cursor-pointer">{{ t('playground.thinking') }}</summary>
              <MarkdownMessage class="mt-2 max-h-56 overflow-auto" :content="thinkingText" />
            </details>
            <div v-if="toolTrace.length && chatBusy" class="space-y-1 text-xs text-muted">
              <ToolCallCard v-for="(tool, index) in toolTrace" :key="index" :tool="tool" :status="tool.status" />
            </div>
            <pre v-if="streamText && chatBusy" class="max-h-40 overflow-auto whitespace-pre-wrap break-words text-xs text-muted">{{ streamText }}</pre>
            <div v-if="proposal" class="rounded-lg border border-primary/30 bg-primary/5 p-3">
              <p v-for="(diagnostic, index) in proposal.diagnostics || []" :key="index" class="mb-2 text-xs text-warning">{{ diagnostic.node_id }} {{ diagnostic.widget_name }}: {{ diagnostic.message }}</p>
              <UButton v-if="proposal.workflow || proposal.operations?.length" :label="historicalProposal && proposal.workflow ? t('playground.loadWorkflow') : t('playground.apply')" :loading="applying" :disabled="!editorReady || chatBusy" icon="i-lucide-check" @click="applyProposal" />
            </div>
            <div v-if="missingModels.length" class="rounded-lg border border-error/30 bg-error/10 p-3 text-xs text-error">
              <p class="mb-1 font-medium">{{ t('playground.missingModels') }}</p>
              <p v-for="(missing, index) in missingModels" :key="index">
                {{ missing.type }} · {{ missing.name }}
                <a v-if="missing.download_url" :href="missing.download_url" target="_blank" rel="noreferrer" class="underline">{{ t('playground.download') }}</a>
                <span v-if="missing.file_name" class="block text-muted">{{ missing.file_name }}</span>
              </p>
              <UButton
                class="mt-2"
                :label="t('workflows.downloadMissingModels').replace('{count}', String(missingModels.length))"
                :loading="downloadingModels"
                :disabled="!comfy.connected.value || !comfy.downloaderAvailable.value || applying || chatBusy"
                icon="i-lucide-download"
                size="xs"
                @click="downloadMissingModels"
              />
            </div>
            <p v-if="chatProblem" role="alert" class="text-sm text-error">{{ chatProblem }}</p>
          </div>
          <form class="space-y-2 border-t border-default p-3" @submit.prevent="sendChat">
            <select v-model="action" :aria-label="t('playground.action')" class="h-8 w-full rounded-md border border-default bg-default px-2 text-sm" :disabled="chatBusy">
              <option v-for="mode in ['generate', 'edit', 'explain', 'diagnose']" :key="mode" :value="mode">{{ t(`playground.actions.${mode}`) }}</option>
            </select>
            <textarea v-model="message" :aria-label="t('playground.message')" :placeholder="t('playground.messagePlaceholder')" rows="3" maxlength="12000" class="w-full resize-none rounded-md border border-default bg-default p-2 text-sm" :disabled="chatBusy" />
            <div class="flex items-center justify-between">
              <span class="text-xs text-muted">{{ executionState }}</span>
              <UButton v-if="chatBusy" :label="t('playground.stop')" color="error" variant="soft" @click="abortChat?.abort()" />
              <UButton v-else type="submit" :label="t('playground.send')" :disabled="!message.trim() || !editorReady" icon="i-lucide-send" />
            </div>
          </form>
        </aside>
      </div>
    </ClientOnly>
  </section>
</template>

<script setup lang="ts">
import type { ConversationDetail, ConversationSummary, GraphSnapshot, GPTProposal, MissingModel, PlaygroundDraft } from '~/types/playground'
import type { ComfyDownloadTask } from '~/composables/useComfyDownloads'
import { draftStorageKey, readDrafts, writeDrafts } from '~/utils/playgroundStorage'
import { randomId } from '~/utils/ids'
import { messageText, parseProposal, parseTools } from '~/utils/chat'
import { civitaiVersionId, matchingBindings, modelBaseName, pickModelFile } from '~/utils/models'
import type { ModelBinding } from '~/utils/models'
import { consumeSSE } from '~/utils/consumeSSE'

const { t } = useLocale()
const api = useAPI()
const config = useRuntimeConfig()
const toast = useAppToast()
const token = useCookie('token')
const comfy = useComfyConnection()
const downloads = useComfyDownloads()
const drafts = ref<PlaygroundDraft[]>([])
const currentId = ref('')
const current = computed(() => drafts.value.find(draft => draft.id === currentId.value))
const editor = ref<InstanceType<typeof import('~/components/ComfyPlayground.vue').default> | null>(null)
const editorReady = computed(() => Boolean(editor.value?.ready))
const fileInput = ref<HTMLInputElement | null>(null)
const chatScroll = ref<HTMLElement | null>(null)
const showChat = ref(true)
const message = ref('')
const action = ref('generate')
const chatBusy = ref(false)
const applying = ref(false)
const phase = ref('retrieving')
const streamText = ref('')
const chatProblem = ref('')
const saveProblem = ref('')
const proposal = ref<GPTProposal | null>(null)
const missingModels = ref<MissingModel[]>([])
const workflowApplied = ref(false)
const historicalProposal = ref(false)
const thinkingText = ref('')
const toolTrace = ref<{ name: string; status: string; arguments?: string; result?: unknown }[]>([])
const missingBindings = ref<ModelBinding[]>([])
const downloadingModels = ref(false)
const conversations = ref<ConversationSummary[]>([])
const executionState = ref('')
let executionError: unknown = null
let identity = 'guest'
let storageBlocked = false
let abortChat: AbortController | undefined
let stopCompleted: (() => void) | undefined

function persist() {
  if (!import.meta.client) return
  if (storageBlocked) return
  try { writeDrafts(localStorage, identity, drafts.value); localStorage.setItem(draftStorageKey(identity) + ':active', currentId.value); saveProblem.value = '' }
  catch { saveProblem.value = t('playground.saveFailed') }
}

function saveSnapshot(snapshot: GraphSnapshot, draftId: string) {
  const draft = drafts.value.find(item => item.id === draftId)
  if (!draft) return
  draft.workflow = snapshot.workflow
  draft.updated_at = new Date().toISOString()
  draft.backend_url = comfy.backendUrl.value
  draft.connection_mode = comfy.connectionMode.value
  persist()
}

async function flush() { if (editor.value?.ready) await editor.value.snapshot() }

async function switchDraft(id: string) {
  if (chatBusy.value || applying.value) { toast.error(t('playground.stopBeforeSwitch')); return }
  try {
    await flush(); currentId.value = id; proposal.value = null; missingModels.value = []; workflowApplied.value = false; historicalProposal.value = false; executionError = null; chatProblem.value = ''; thinkingText.value = ''; toolTrace.value = []; missingBindings.value = []
    if (!comfy.connected.value && current.value?.backend_url) {
      comfy.backendUrl.value = current.value.backend_url
      comfy.connectionMode.value = current.value.connection_mode || 'direct'
    }
    persist()
  }
  catch (error) { toast.error(error instanceof Error ? error.message : t('errors.loadFailed')) }
}

async function newDraft() {
  if (chatBusy.value || applying.value) return
  await flush()
  const draft: PlaygroundDraft = { id: randomId(), title: t('playground.untitled'), workflow: null, messages: [], conversation_id: randomId(), updated_at: new Date().toISOString() }
  drafts.value.push(draft)
  currentId.value = draft.id
  proposal.value = null
  missingModels.value = []
  workflowApplied.value = false
  historicalProposal.value = false
  persist()
}

async function deleteDraft() {
  if (!current.value || chatBusy.value || applying.value || !confirm(t('playground.deleteConfirm'))) return
  drafts.value = drafts.value.filter(draft => draft.id !== currentId.value)
  currentId.value = drafts.value[0]?.id || ''
  proposal.value = null
  missingModels.value = []
  workflowApplied.value = false
  if (!drafts.value.length) await newDraft()
  persist()
}

async function importGraph(event: Event) {
  if (chatBusy.value || applying.value) return
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file || !current.value) return
  try {
    if (!editor.value?.ready) throw new Error(t('playground.notReady'))
    const workflow: unknown = JSON.parse(await file.text())
    if (!workflow || typeof workflow !== 'object' || Array.isArray(workflow)) throw new Error(t('playground.invalidWorkflow'))
    await editor.value?.load(workflow as Record<string, unknown>)
    current.value.title = file.name.replace(/\.json$/i, '')
    proposal.value = null
    missingModels.value = []
    workflowApplied.value = false
    persist()
  } catch (error) { toast.error(error instanceof Error ? error.message : t('playground.invalidWorkflow')) }
  input.value = ''
}

async function exportGraph(apiFormat: boolean) {
  try {
    const snapshot = await editor.value?.snapshot()
    if (!snapshot) return
    const data = apiFormat ? snapshot.prompt : snapshot.export_workflow || snapshot.workflow
    const url = URL.createObjectURL(new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' }))
    const anchor = document.createElement('a')
    anchor.href = url
    anchor.download = `${current.value?.title || 'workflow'}${apiFormat ? '-api' : ''}.json`
    anchor.click()
    URL.revokeObjectURL(url)
  } catch (error) { toast.error(error instanceof Error ? error.message : t('errors.loadFailed')) }
}

async function publish() {
  try {
    const snapshot = await editor.value?.snapshot()
    if (!snapshot) return
    sessionStorage.setItem('WorkflowX.Playground.publish', JSON.stringify({ title: current.value?.title, workflow: snapshot.export_workflow || snapshot.workflow }))
    await navigateTo('/upload')
  } catch (error) { toast.error(error instanceof Error ? error.message : t('errors.loadFailed')) }
}

function onExecution(event: string, data: unknown) {
  if (event === 'execution_error') { executionError = data; executionState.value = t('playground.executionFailed') }
  else if (event === 'execution_start') { executionError = null; executionState.value = t('playground.running') }
  else if (event === 'execution_success') executionState.value = t('playground.completed')
}

async function syncMissingBindings() {
  if (!editor.value?.ready) return
  try {
    const candidates = await editor.value.missingModels()
    missingBindings.value = candidates
      .filter(candidate => candidate.nodeId != null && candidate.widgetName && candidate.name && candidate.isMissing !== false)
      .map(candidate => ({
        nodeId: candidate.nodeId as string | number,
        widgetName: String(candidate.widgetName),
        name: String(candidate.name),
        directory: typeof candidate.directory === 'string' ? candidate.directory : undefined,
      }))
  } catch { /* ComfyUI is not connected or the graph is not ready */ }
}

function pruneMissingModels() {
  if (!workflowApplied.value) return
  const names = new Set(missingBindings.value.map(binding => modelBaseName(binding.name)))
  missingModels.value = missingModels.value.filter(item =>
    names.has(modelBaseName(item.name)) || names.has(modelBaseName(item.file_name || ''))
  )
}

async function resolveDownloadSource(missing: MissingModel) {
  let version: any
  const versionId = civitaiVersionId(missing.download_url)
  if (versionId) {
    try { version = (await api.getModelVersion(versionId)).data } catch { /* fall back to the model id */ }
  }
  if (!version?.modelId && missing.civitai_model_id) {
    try {
      const model = (await api.getModel(missing.civitai_model_id)).data
      version = Array.isArray(model?.modelVersions) ? model.modelVersions[0] : undefined
    } catch { /* no Civitai source available */ }
  }
  if (!version?.id || !version.modelId) return undefined
  const files = Array.isArray(version.files) ? version.files : []
  const file = pickModelFile(files, [missing.file_name || '', missing.name])
  if (!file?.id || !file.name) return undefined
  return {
    model_id: Number(version.modelId),
    version_id: Number(version.id),
    file_id: Number(file.id),
    filename: file.name,
    model_type: missing.type,
  }
}

async function downloadMissingModels() {
  if (!missingModels.value.length || downloadingModels.value || applying.value) return
  downloadingModels.value = true
  try {
    const wasApplied = workflowApplied.value
    if (!wasApplied && proposal.value) await applyProposal()
    if (!workflowApplied.value) return
    if (wasApplied) await syncMissingBindings()
    pruneMissingModels()
    const models = missingModels.value
    if (!models.length) {
      toast.success(t('workflows.noMissingModels'))
      return
    }
    const artifacts = new Map<string, { source: NonNullable<Awaited<ReturnType<typeof resolveDownloadSource>>>; bindings: ModelBinding[] }>()
    for (const missing of models) {
      const source = await resolveDownloadSource(missing)
      if (!source) continue
      const key = `${source.model_id}:${source.version_id}:${source.file_id}`
      const artifact = artifacts.get(key)
      const bindings = matchingBindings(missingBindings.value, missing)
      if (artifact) artifact.bindings.push(...bindings)
      else artifacts.set(key, { source, bindings })
    }
    for (const { source, bindings } of artifacts.values()) {
      await downloads.enqueueManifest({
        ...source,
        context_id: `playground:${current.value?.id || ''}`,
        bindings,
      })
    }
    if (!artifacts.size) throw new Error(t('playground.downloadUnavailable'))
    toast.success(t('downloads.queued'))
  } catch (error) {
    toast.error(error instanceof Error ? error.message : t('errors.downloadFailed'))
  } finally {
    downloadingModels.value = false
  }
}

async function applyCompletedDownload(task: ComfyDownloadTask) {
  const inContext = task.context_id === `playground:${current.value?.id || ''}`
  const bindings = inContext && task.bindings?.length
    ? task.bindings
    : missingBindings.value.filter(binding => modelBaseName(binding.name) === modelBaseName(task.filename))
  if (!inContext && !bindings.length) return
  for (const binding of bindings) {
    try { await editor.value?.applyInstalledModel({ ...binding, relativeFilename: task.filename }) }
    catch { /* the node may have been removed since the download started */ }
  }
  if (missingModels.value.length) {
    const installed = new Set([modelBaseName(task.filename)])
    for (const binding of missingBindings.value) {
      if (bindings.some(item => String(item.nodeId) === String(binding.nodeId) && item.widgetName === binding.widgetName)) {
        installed.add(modelBaseName(binding.name))
      }
    }
    missingModels.value = missingModels.value.filter(missing => !installed.has(modelBaseName(missing.file_name || missing.name)) && !installed.has(modelBaseName(missing.name)))
  }
  persist()
}

function resetChat() {
  if (!current.value || chatBusy.value) return
  current.value.conversation_id = randomId()
  current.value.messages = []
  proposal.value = null
  missingModels.value = []
  workflowApplied.value = false
  historicalProposal.value = false
  chatProblem.value = ''
  thinkingText.value = ''
  toolTrace.value = []
  persist()
}

async function loadConversations() {
  if (!token.value) return
  try {
    const response = await $fetch<{ data: ConversationSummary[] }>(`${config.public.apiBase}/comfygpt/conversations`, {
      headers: { Authorization: `Bearer ${token.value}` },
    })
    conversations.value = Array.isArray(response.data) ? response.data : []
  } catch { /* history is optional */ }
}

async function openConversation(id: string) {
  if (!id) { resetChat(); return }
  if (!current.value || chatBusy.value) return
  try {
    const response = await $fetch<{ data: ConversationDetail }>(`${config.public.apiBase}/comfygpt/conversations/${encodeURIComponent(id)}`, {
      headers: { Authorization: `Bearer ${token.value}` },
    })
    const detail = response.data
    current.value.conversation_id = detail.id
    if (detail.title) current.value.title = detail.title
    const history = detail.messages.filter(message => message.role === 'user' || message.role === 'assistant')
    current.value.messages = history.map(message => ({
      role: message.role as 'user' | 'assistant',
      content: messageText(message),
      thinking: message.thinking,
      tool_calls: message.tool_calls,
      tool_result: message.tool_result,
      proposal: message.proposal,
    }))
    const lastAssistant = [...history].reverse().find(message => message.role === 'assistant')
    proposal.value = lastAssistant ? (parseProposal(lastAssistant.proposal) || parseProposal(lastAssistant.content)) : null
    missingModels.value = proposal.value?.missing_models || []
    workflowApplied.value = false
    historicalProposal.value = Boolean(proposal.value)
    thinkingText.value = ''
    toolTrace.value = []
    persist()
  } catch (error) {
    chatProblem.value = error instanceof Error ? error.message : t('errors.loadFailed')
  }
}

async function sendChat() {
  if (!token.value) { await navigateTo('/login?redirect=/playground'); return }
  if (!current.value || !editor.value || chatBusy.value) return
  const draft = current.value
  const text = message.value.trim()
  if (!text) return
  chatBusy.value = true
  historicalProposal.value = false
  chatProblem.value = ''
  streamText.value = ''
  thinkingText.value = ''
  toolTrace.value = []
  proposal.value = null
  missingModels.value = []
  workflowApplied.value = false
  abortChat = new AbortController()
  try {
    const snapshot = await editor.value.snapshot()
    const catalog = await editor.value.catalog()
    const history = draft.messages.slice(-8).map(turn => ({ role: turn.role, content: turn.content.slice(0, 4000) }))
    draft.messages.push({ role: 'user', content: text })
    message.value = ''
    persist()
    const response = await fetch(`${config.public.apiBase}/comfygpt/chat`, {
      method: 'POST', signal: abortChat.signal,
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token.value}` },
      body: JSON.stringify({ action: action.value, message: text, draft_id: draft.id, conversation_id: draft.conversation_id, revision: snapshot.revision, prompt: snapshot.prompt, selected: snapshot.selected, catalog, execution_error: snapshot.execution_error ?? executionError, history }),
    })
    await consumeSSE(response, (event, data) => {
      if (event === 'progress') phase.value = String(data.phase || 'generating')
      else if (event === 'thinking') thinkingText.value = String(data.text || '')
      else if (event === 'text') streamText.value = String(data.text || '')
      else if (event === 'tool_call') toolTrace.value.push({ name: String(data.name || 'tool'), status: 'running', arguments: String(data.arguments || '') })
      else if (event === 'tool_result') {
        const tool = toolTrace.value.find(item => item.name === String(data.name || 'tool') && item.status === 'running')
        if (tool) {
          tool.status = 'done'
          tool.result = data.result
        }
      }
      else if (event === 'error') throw new Error(String(data.message || t('errors.loadFailed')))
      else if (event === 'proposal') {
        proposal.value = data as unknown as GPTProposal
        missingModels.value = proposal.value.missing_models || []
        workflowApplied.value = false
        draft.messages.push({
          role: 'assistant',
          content: proposal.value.message,
          thinking: thinkingText.value || undefined,
          tool_calls: toolTrace.value.length ? JSON.stringify(toolTrace.value) : undefined,
          proposal: JSON.stringify(proposal.value),
        })
        persist()
        void loadConversations()
      }
      nextTick(() => { if (chatScroll.value) chatScroll.value.scrollTop = chatScroll.value.scrollHeight })
    })
  } catch (error) {
    chatProblem.value = error instanceof Error && error.name === 'AbortError' ? t('playground.stopped') : error instanceof Error ? error.message : t('errors.networkError')
  } finally { chatBusy.value = false; abortChat = undefined; persist(); void loadConversations() }
}

async function applyProposal() {
  if (!proposal.value || !editor.value) return
  applying.value = true
  try {
    if (historicalProposal.value && proposal.value.workflow && !proposal.value.operations?.length) {
      await editor.value.load(proposal.value.workflow as Record<string, unknown>)
    } else {
      await editor.value.apply(proposal.value.base_revision, proposal.value.operations, proposal.value.workflow)
    }
    proposal.value = null
    historicalProposal.value = false
    workflowApplied.value = true
    toast.success(t('playground.applied'))
    await syncMissingBindings()
    pruneMissingModels()
  } catch (error) { chatProblem.value = error instanceof Error ? error.message : t('errors.loadFailed') }
  finally { applying.value = false }
}

function historyTools(message: { tool_calls?: string; tool_result?: string }) {
  return parseTools(message.tool_calls, message.tool_result)
}



onMounted(async () => {
  stopCompleted = downloads.onCompleted(task => { void applyCompletedDownload(task) })
  if (token.value) {
    try {
      const response = await api.me()
      if (response.code !== 0) throw new Error(t('errors.loadFailed'))
      identity = `user:${response.data.id}`
    } catch { storageBlocked = true; saveProblem.value = t('playground.restoreFailed') }
  }
  if (!storageBlocked) {
    try {
      drafts.value = readDrafts(localStorage, identity)
      const active = localStorage.getItem(draftStorageKey(identity) + ':active')
      currentId.value = drafts.value.some(draft => draft.id === active) ? active! : drafts.value[0]?.id || ''
    }
    catch { storageBlocked = true; saveProblem.value = t('playground.restoreFailed') }
  }
  if (!drafts.value.length) await newDraft()
  await loadConversations()
})
onBeforeUnmount(() => { abortChat?.abort(); stopCompleted?.(); persist() })
</script>
