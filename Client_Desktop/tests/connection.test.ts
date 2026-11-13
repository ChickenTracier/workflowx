import assert from 'node:assert/strict'
import { test } from 'node:test'

test('old socket callbacks cannot clear a newer connection', async () => {
  const sockets: MockWebSocket[] = []
  class MockWebSocket {
    onclose: (() => void) | null = null
    onerror: (() => void) | null = null
    onmessage: ((event: { data: string }) => void) | null = null
    onopen: (() => void) | null = null
    url: URL
    constructor(url: URL) {
      this.url = url
      sockets.push(this)
    }
    close() {}
  }
  const values = new Map<string, { value: unknown }>()
  const globals = globalThis as Record<string, unknown>
  Object.assign(globals, {
    WebSocket: MockWebSocket,
    useState: (key: string, init: () => unknown) => {
      if (!values.has(key)) values.set(key, { value: init() })
      return values.get(key)
    },
    onMounted: () => {},
    $fetch: async () => ({}),
    localStorage: { getItem: () => null, setItem: () => {}, removeItem: () => {} },
  })
  const { useComfyConnection } = await import('../composables/useComfyConnection.ts')
  const comfy = useComfyConnection()
  comfy.backendUrl.value = 'http://backend'
  assert.equal(await comfy.connectDirect(), true)
  const first = sockets[0]!
  assert.equal(await comfy.connectDirect(), true)
  const second = sockets[1]!
  const firstClose = first.onclose
  assert.equal(firstClose, null)
  assert.equal(first.onerror, null)
  ;(firstClose as unknown as (() => void) | null)?.()
  assert.equal(comfy.connected.value, true)
  comfy.disconnect()
  const secondClose = second.onclose
  assert.equal(secondClose, null)
  ;(secondClose as unknown as (() => void) | null)?.()
  assert.equal(comfy.connected.value, false)
})
