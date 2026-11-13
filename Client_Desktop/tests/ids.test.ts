import assert from 'node:assert/strict'
import { test } from 'node:test'
import { randomId } from '../utils/ids.ts'

test('randomId works without crypto.randomUUID', () => {
  const original = globalThis.crypto
  Object.defineProperty(globalThis, 'crypto', {
    configurable: true,
    value: { getRandomValues: original.getRandomValues.bind(original) },
  })
  try {
    const first = randomId()
    const second = randomId()
    assert.match(first, /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/)
    assert.notEqual(first, second)
  } finally {
    Object.defineProperty(globalThis, 'crypto', { configurable: true, value: original })
  }
})

test('randomId has a last-resort fallback without Web Crypto', () => {
  const original = globalThis.crypto
  Object.defineProperty(globalThis, 'crypto', { configurable: true, value: undefined })
  try {
    assert.ok(randomId().length > 0)
  } finally {
    Object.defineProperty(globalThis, 'crypto', { configurable: true, value: original })
  }
})
