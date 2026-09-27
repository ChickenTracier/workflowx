export type ComfyDownloadStatus = 'queued' | 'downloading' | 'waiting_for_url' | 'verifying' | 'installing' | 'cancelling' | 'failed' | 'completed' | 'cancelled'

export interface ComfyDownloadBinding {
  nodeId: string | number
  widgetName: string
  directory?: string
}

export interface ComfyDownloadSource {
  model_id: number
  version_id: number
  file_id: number
}

export interface ComfyDownloadTask extends Partial<ComfyDownloadSource> {
  id: string
  filename: string
  folder_key?: string
  bytes: number
  total: number
  speed: number
  status: ComfyDownloadStatus
  error?: string
  context_id?: string
  bindings?: ComfyDownloadBinding[]
}

export interface EnqueueModelDownload extends ComfyDownloadSource {
  model_type?: string
  filename?: string
  folder_key?: string
  context_id?: string
  bindings?: ComfyDownloadBinding[]
}

const folders: Record<string, string> = {
  Checkpoint: 'checkpoints',
  TextualInversion: 'embeddings',
  Hypernetwork: 'hypernetworks',
  LORA: 'loras',
  LoCon: 'loras',
  DoRA: 'loras',
  Controlnet: 'controlnet',
  Upscaler: 'upscale_models',
  MotionModule: 'animatediff_models',
  VAE: 'vae',
}

let subscriptionsReady = false
const refreshing = new Set<string>()
const completedHandlers = new Set<(task: ComfyDownloadTask) => void>()

export function useComfyDownloads() {
  const tasks = useState<ComfyDownloadTask[]>('comfy-download-tasks', () => [])
  const initialized = useState('comfy-downloads-initialized', () => false)
  const connection = useComfyConnection()
  const api = useAPI()

  const visibleTasks = computed(() => tasks.value.filter(task => !['completed', 'cancelled'].includes(task.status)))
  const activeCount = computed(() => visibleTasks.value.filter(task => task.status !== 'failed').length)

  function normalize(raw: any, previous?: ComfyDownloadTask): ComfyDownloadTask | null {
    const id = raw?.id ?? raw?.task_id
    if (id == null) return null
    return {
      ...previous,
      model_id: raw.model_id ?? previous?.model_id,
      version_id: raw.version_id ?? previous?.version_id,
      file_id: raw.file_id ?? previous?.file_id,
      id: String(id),
      filename: raw.install_name ?? raw.original_name ?? raw.filename ?? raw.file_name ?? previous?.filename ?? String(id),
      folder_key: raw.folder_key ?? previous?.folder_key,
      bytes: Number(raw.completed_bytes ?? raw.bytes ?? raw.downloaded_bytes ?? previous?.bytes ?? 0),
      total: Number(raw.size_bytes ?? raw.total ?? raw.total_bytes ?? previous?.total ?? 0),
      speed: Number(raw.speed ?? raw.speed_bytes ?? previous?.speed ?? 0),
      status: raw.status ?? previous?.status ?? 'queued',
      error: raw.error ?? raw.message ?? previous?.error,
      context_id: raw.context_id ?? previous?.context_id,
      bindings: raw.bindings ?? previous?.bindings,
    }
  }

  function persist() {
    localStorage.setItem('comfy_download_tasks', JSON.stringify(tasks.value))
  }

  function merge(raw: any) {
    const id = String(raw?.id ?? raw?.task_id ?? '')
    const existing = tasks.value.find(task => task.id === id)
    const task = normalize(raw, existing)
    if (!task) return
    if (task.status === 'completed') completedHandlers.forEach(handler => handler(task))
    if (['completed', 'cancelled'].includes(task.status)) {
      tasks.value = tasks.value.filter(item => item.id !== task.id)
    } else if (existing) {
      tasks.value = tasks.value.map(item => item.id === task.id ? task : item)
    } else {
      tasks.value = [task, ...tasks.value]
    }
    persist()
    if (task.status === 'waiting_for_url' && task.model_id && task.version_id && task.file_id && !refreshing.has(task.id)) {
      refreshing.add(task.id)
      refreshUrl(task)
        .catch(error => merge({ ...task, status: 'failed', error: error?.message || 'URL refresh failed' }))
        .finally(() => refreshing.delete(task.id))
    }
  }

  async function reconcile() {
    if (!connection.connected.value || connection.connectionMode.value !== 'direct') return
    const response: any = await $fetch(connection.pluginUrl('/downloads'), { params: { client_id: connection.clientId.value } })
    const remote = response?.data?.tasks ?? response?.data ?? response?.tasks ?? response ?? []
    if (!Array.isArray(remote)) return
    const failed = tasks.value.filter(task => task.status === 'failed')
    tasks.value = remote
      .map(raw => normalize(raw, tasks.value.find(task => task.id === String(raw?.id ?? raw?.task_id))))
      .filter(Boolean) as ComfyDownloadTask[]
    tasks.value.push(...failed.filter(task => !tasks.value.some(item => item.id === task.id)))
    persist()
  }

  async function enqueueManifest(input: EnqueueModelDownload) {
    if (!connection.connected.value || connection.connectionMode.value !== 'direct') throw new Error('ComfyUI is not connected')
    if (!connection.downloaderAvailable.value) throw new Error('WorkflowX downloader plugin with aria2c is required')
    const source = { model_id: input.model_id, version_id: input.version_id, file_id: input.file_id }
    const response = await api.getDownloadManifest(source)
    if (response.code !== 0) throw new Error(response.message)
    const manifest = response.data || {}
    const body = {
      url: manifest.download_url,
      model_id: input.model_id,
      version_id: input.version_id,
      file_id: input.file_id,
      original_name: manifest.original_name,
      install_name: manifest.install_name,
      folder_key: input.folder_key || manifest.folder_key || folders[input.model_type || ''] || 'models',
      size_bytes: manifest.size_bytes,
      sha256: manifest.sha256,
      client_id: connection.clientId.value,
    }
    const created: any = await $fetch(connection.pluginUrl('/downloads'), { method: 'POST', body })
    merge({ ...input, filename: input.filename, context_id: input.context_id, bindings: input.bindings, ...(created?.data ?? created) })
    return created?.data ?? created
  }

  async function refreshUrl(task: ComfyDownloadTask) {
    if (!task.model_id || !task.version_id || !task.file_id) throw new Error('Download source is unavailable')
    const response = await api.getDownloadManifest({ model_id: task.model_id, version_id: task.version_id, file_id: task.file_id })
    if (response.code !== 0) throw new Error(response.message)
    const url = response.data?.url ?? response.data?.download_url
    if (!url) throw new Error('Manifest did not include a download URL')
    const updated: any = await $fetch(connection.pluginUrl(`/downloads/${encodeURIComponent(task.id)}/url`), {
      method: 'PUT',
      body: {
        url,
        model_id: task.model_id,
        version_id: task.version_id,
        file_id: task.file_id,
        sha256: response.data.sha256,
      },
    })
    merge(updated?.data ?? updated ?? { ...task, status: 'queued' })
  }

  async function cancel(task: ComfyDownloadTask) {
    await $fetch(connection.pluginUrl(`/downloads/${encodeURIComponent(task.id)}`), { method: 'DELETE' })
    tasks.value = tasks.value.filter(item => item.id !== task.id)
    persist()
  }

  async function dismiss(task: ComfyDownloadTask) {
    if (connection.connected.value && connection.connectionMode.value === 'direct') {
      try { await $fetch(connection.pluginUrl(`/downloads/${encodeURIComponent(task.id)}`), { method: 'DELETE' }) }
      catch {}
    }
    tasks.value = tasks.value.filter(item => item.id !== task.id)
    persist()
  }

  function init() {
    if (!import.meta.client) return
    if (!initialized.value) {
      initialized.value = true
      try {
        const stored = JSON.parse(localStorage.getItem('comfy_download_tasks') || '[]')
        if (Array.isArray(stored)) tasks.value = stored.map(item => normalize(item)).filter(Boolean) as ComfyDownloadTask[]
      } catch { localStorage.removeItem('comfy_download_tasks') }
    }
    if (!subscriptionsReady) {
      subscriptionsReady = true
      connection.onDownloadEvent(merge)
      connection.onDirectConnected(() => reconcile().catch(() => {}))
    }
    if (connection.connected.value) reconcile().catch(() => {})
  }

  onMounted(init)

  function onCompleted(handler: (task: ComfyDownloadTask) => void) {
    completedHandlers.add(handler)
    return () => completedHandlers.delete(handler)
  }

  return { tasks, visibleTasks, activeCount, enqueueManifest, refreshUrl, reconcile, cancel, dismiss, init, onCompleted }
}
