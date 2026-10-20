import assert from 'node:assert/strict'
import { test } from 'node:test'
import { consumeSSE } from '../utils/consumeSSE.ts'
import { draftStorageKey, readDrafts, writeDrafts } from '../utils/playgroundStorage.ts'

test('drafts retain graph metadata and remain isolated by identity', () => {
  const data = new Map<string, string>()
  const storage = { getItem: (key: string) => data.get(key) ?? null, setItem: (key: string, value: string) => { data.set(key, value) } }
  const draft = { id: 'draft', title: 'Example', workflow: { nodes: [{ id: 4, widgets_values: ['model.safetensors'] }], groups: [{ title: 'group' }], definitions: { subgraphs: [] } }, messages: [{ role: 'user' as const, content: 'hello' }], conversation_id: 'conversation', updated_at: 'now' }
  writeDrafts(storage, 'user:1', [draft])
  assert.deepEqual(readDrafts(storage, 'user:1'), [draft])
  assert.deepEqual(readDrafts(storage, 'user:2'), [])
  const invalid = '[{"id":"unknown-format"}]'
  storage.setItem(draftStorageKey('user:3'), invalid)
  assert.throws(() => readDrafts(storage, 'user:3'))
  assert.equal(storage.getItem(draftStorageKey('user:3')), invalid)
})

test('SSE handles chunked Unicode, split CRLF, errors, and incomplete responses', async () => {
  const text = 'event: proposal\r\ndata: {"message":"你好"}\r\n\r\nevent: done\r\ndata: {"done":true}\r\n\r\n'
  const bytes = new TextEncoder().encode(text)
  const response = new Response(new ReadableStream({ start(controller) { for (const byte of bytes) controller.enqueue(new Uint8Array([byte])); controller.close() } }), { headers: { 'Content-Type': 'text/event-stream' } })
  const events: string[] = []
  await consumeSSE(response, (event, data) => { events.push(event); if (event === 'proposal') assert.equal(data.message, '你好') })
  assert.deepEqual(events, ['proposal', 'done'])
  await assert.rejects(consumeSSE(new Response('event: text\ndata: {"text":"partial"}\n\n', { headers: { 'Content-Type': 'text/event-stream' } }), () => {}), /unexpectedly/)
  await assert.rejects(consumeSSE(new Response('event: error\ndata: {"message":"failure"}\n\n', { headers: { 'Content-Type': 'text/event-stream' } }), (_event, data) => { throw new Error(String(data.message)) }), /failure/)
})
