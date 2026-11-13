import assert from 'node:assert/strict'
import { test } from 'node:test'
import { messageText, parseProposal, parseTools } from '../utils/chat.ts'

test('history messages expose the human proposal message instead of raw JSON', () => {
  const raw = JSON.stringify({ message: 'A readable summary', workflow: { '1': { class_type: 'X', inputs: {} } } })
  assert.equal(messageText({ content: raw }), 'A readable summary')
  assert.equal(messageText({ content: '', proposal: raw }), 'A readable summary')
  assert.equal(parseProposal(raw)?.message, 'A readable summary')
})

test('tool history supports both old string arrays and structured calls', () => {
  const call = { id: 'call-1', type: 'function', function: { name: 'search_models', arguments: '{"query":"anime"}' } }
  const oldTools = parseTools(JSON.stringify([JSON.stringify(call)]), JSON.stringify([JSON.stringify({ models: [] })]))
  assert.equal(oldTools[0]?.name, 'search_models')
  assert.deepEqual(oldTools[0]?.result, { models: [] })
  const newTools = parseTools(JSON.stringify([call]), JSON.stringify([{ installed: true }]))
  assert.equal(newTools[0]?.name, 'search_models')
  assert.deepEqual(newTools[0]?.result, { installed: true })
})
