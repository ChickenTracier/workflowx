export type ComfyConnectionMode = 'direct' | 'proxy'

type ComfyEventHandler = (data: unknown) => void

let socket: WebSocket | null = null
let reconnectTimer: ReturnType<typeof setTimeout> | undefined
const eventHandlers = new Set<ComfyEventHandler>()
const connectedHandlers = new Set<() => void>()

function pluginUrl(backend: string, path: string) {
  return `${backend.replace(/\/$/, '')}/workflowx/v1${path}`
}

export function useComfyConnection() {
  const backendUrl = useState('comfy-backend-url', () => '')
  const connectionMode = useState<ComfyConnectionMode>('comfy-connection-mode', () => 'direct')
  const connected = useState('comfy-connected', () => false)
  const connecting = useState('comfy-connecting', () => false)
  const connectionError = useState('comfy-connection-error', () => '')
  const downloaderAvailable = useState('comfy-downloader-available', () => false)
  const directIntent = useState('comfy-direct-intent', () => false)
  const clientId = useState('comfy-client-id', () => '')
  const initialized = useState('comfy-connection-initialized', () => false)

  function scheduleReconnect() {
    if (!directIntent.value || reconnectTimer) return
    reconnectTimer = setTimeout(() => {
      reconnectTimer = undefined
      connectDirect(true)
    }, 3000)
  }

  function openSocket() {
    if (socket) {
      socket.onclose = null
      socket.close()
    }
    const url = new URL(backendUrl.value)
    url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
    url.pathname = `${url.pathname.replace(/\/$/, '')}/ws`
    url.search = new URLSearchParams({ clientId: clientId.value }).toString()
    socket = new WebSocket(url)
    socket.onopen = () => connectedHandlers.forEach(handler => handler())
    socket.onmessage = ({ data }) => {
      try {
        const event = JSON.parse(data)
        if (event?.type === 'workflowx.download') eventHandlers.forEach(handler => handler(event.data))
      } catch { /* Ignore non-JSON ComfyUI messages. */ }
    }
    socket.onclose = () => {
      socket = null
      if (connectionMode.value === 'direct') connected.value = false
      scheduleReconnect()
    }
    socket.onerror = () => socket?.close()
  }

  async function connectDirect(reconnecting = false) {
    const backend = backendUrl.value.trim().replace(/\/$/, '')
    if (!backend || connecting.value) return false
    connecting.value = true
    connectionError.value = ''
    try {
      await $fetch(`${backend}/system_stats`, { timeout: 5000 })
      try {
        const health = await $fetch<{ aria2?: { available?: boolean } }>(pluginUrl(backend, '/health'), { timeout: 3000 })
        downloaderAvailable.value = health.aria2?.available === true
      } catch {
        downloaderAvailable.value = false
      }
      backendUrl.value = backend
      connectionMode.value = 'direct'
      connected.value = true
      directIntent.value = true
      localStorage.setItem('preview_backend_url', backend)
      localStorage.setItem('comfy_direct_connected', '1')
      openSocket()
      return true
    } catch (error: any) {
      connected.value = false
      downloaderAvailable.value = false
      connectionError.value = error?.message || 'Connection failed'
      if (reconnecting) scheduleReconnect()
      return false
    } finally {
      connecting.value = false
    }
  }

  function connectProxy() {
    const backend = backendUrl.value.trim().replace(/\/$/, '')
    if (!backend) return false
    socket?.close()
    socket = null
    backendUrl.value = backend
    connectionMode.value = 'proxy'
    connected.value = true
    connectionError.value = ''
    downloaderAvailable.value = false
    directIntent.value = false
    localStorage.setItem('preview_backend_url', backend)
    localStorage.removeItem('comfy_direct_connected')
    return true
  }

  function disconnect() {
    directIntent.value = false
    connected.value = false
    connectionError.value = ''
    downloaderAvailable.value = false
    localStorage.removeItem('comfy_direct_connected')
    clearTimeout(reconnectTimer)
    reconnectTimer = undefined
    socket?.close()
    socket = null
  }

  function init() {
    if (!import.meta.client || initialized.value) return
    initialized.value = true
    backendUrl.value = localStorage.getItem('preview_backend_url') || backendUrl.value
    directIntent.value = localStorage.getItem('comfy_direct_connected') === '1'
    clientId.value = localStorage.getItem('comfy_client_id') || crypto.randomUUID?.() || `${Date.now()}-${Math.random()}`
    localStorage.setItem('comfy_client_id', clientId.value)
    if (directIntent.value && backendUrl.value) connectDirect(true)
  }

  function onDownloadEvent(handler: ComfyEventHandler) {
    eventHandlers.add(handler)
    return () => eventHandlers.delete(handler)
  }

  function onDirectConnected(handler: () => void) {
    connectedHandlers.add(handler)
    return () => connectedHandlers.delete(handler)
  }

  onMounted(init)

  return {
    backendUrl,
    connectionMode,
    connected,
    connecting,
    connectionError,
    downloaderAvailable,
    directIntent,
    clientId,
    connectDirect,
    connectProxy,
    disconnect,
    init,
    onDownloadEvent,
    onDirectConnected,
    pluginUrl: (path: string) => pluginUrl(backendUrl.value, path),
  }
}
