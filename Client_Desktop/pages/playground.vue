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
            <UIcon name="i-lucide-sparkles" class="size-4 text-primary" /><span class="flex-1 font-semibold">ComfyGPT</span>
            <UButton :label="t('playground.resetChat')" :disabled="chatBusy" size="xs" color="neutral" variant="ghost" @click="resetChat" />
          </div>
          <div ref="chatScroll" class="min-h-0 flex-1 space-y-3 overflow-y-auto p-3" aria-live="polite">
            <p v-if="!current.messages.length" class="text-sm text-muted">{{ t('playground.chatHint') }}</p>
            <div v-for="(message, index) in current.messages" :key="index" class="rounded-lg p-3 text-sm" :class="message.role === 'user' ? 'bg-primary/10' : 'bg-elevated'">
              <p class="mb-1 text-xs font-medium text-muted">{{ message.role === 'user' ? t('playground.you') : 'ComfyGPT' }}</p>
              <p class="whitespace-pre-wrap break-words">{{ message.content }}</p>
            </div>
            <p v-if="chatBusy" class="text-xs text-muted">{{ t(`playground.phase.${phase}`) }}</p>
            <pre v-if="streamText && chatBusy" class="max-h-40 overflow-auto whitespace-pre-wrap break-words text-xs text-muted">{{ streamText }}</pre>
            <div v-if="proposal" class="rounded-lg border border-primary/30 bg-primary/5 p-3">
              <p v-for="(diagnostic, index) in proposal.diagnostics || []" :key="index" class="mb-2 text-xs text-warning">{{ diagnostic.node_id }} {{ diagnostic.widget_name }}: {{ diagnostic.message }}</p>
              <UButton v-if="proposal.workflow || proposal.operations?.length" :label="t('playground.apply')" :loading="applying" :disabled="!editorReady || chatBusy" icon="i-lucide-check" @click="applyProposal" />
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
import type { GraphSnapshot, GPTProposal, PlaygroundDraft } from '~/types/playground'
import { draftStorageKey, readDrafts, writeDrafts } from '~/utils/playgroundStorage'
import { randomId } from '~/utils/ids'
import { consumeSSE } from '~/utils/consumeSSE'

const { t } = useLocale()
const api = useAPI()
const config = useRuntimeConfig()
const toast = useAppToast()
const token = useCookie('token')
const comfy = useComfyConnection()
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
const executionState = ref('')
let executionError: unknown = null
let identity = 'guest'
let storageBlocked = false
let abortChat: AbortController | undefined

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
    await flush(); currentId.value = id; proposal.value = null; executionError = null; chatProblem.value = ''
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
  persist()
}

async function deleteDraft() {
  if (!current.value || chatBusy.value || applying.value || !confirm(t('playground.deleteConfirm'))) return
  drafts.value = drafts.value.filter(draft => draft.id !== currentId.value)
  currentId.value = drafts.value[0]?.id || ''
  proposal.value = null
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

function resetChat() {
  if (!current.value || chatBusy.value) return
  current.value.conversation_id = randomId()
  current.value.messages = []
  proposal.value = null
  chatProblem.value = ''
  persist()
}

async function sendChat() {
  if (!token.value) { await navigateTo('/login?redirect=/playground'); return }
  if (!current.value || !editor.value || chatBusy.value) return
  const draft = current.value
  const text = message.value.trim()
  if (!text) return
  chatBusy.value = true
  chatProblem.value = ''
  streamText.value = ''
  proposal.value = null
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
      else if (event === 'text') streamText.value = String(data.text || '')
      else if (event === 'error') throw new Error(String(data.message || t('errors.loadFailed')))
      else if (event === 'proposal') {
        proposal.value = data as unknown as GPTProposal
        draft.messages.push({ role: 'assistant', content: proposal.value.message })
        persist()
      }
      nextTick(() => { if (chatScroll.value) chatScroll.value.scrollTop = chatScroll.value.scrollHeight })
    })
  } catch (error) {
    chatProblem.value = error instanceof Error && error.name === 'AbortError' ? t('playground.stopped') : error instanceof Error ? error.message : t('errors.networkError')
  } finally { chatBusy.value = false; abortChat = undefined; persist() }
}

async function applyProposal() {
  if (!proposal.value || !editor.value) return
  applying.value = true
  try { await editor.value.apply(proposal.value.base_revision, proposal.value.operations, proposal.value.workflow); proposal.value = null; toast.success(t('playground.applied')) }
  catch (error) { chatProblem.value = error instanceof Error ? error.message : t('errors.loadFailed') }
  finally { applying.value = false }
}

onMounted(async () => {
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
})
onBeforeUnmount(() => { abortChat?.abort(); persist() })
</script>
