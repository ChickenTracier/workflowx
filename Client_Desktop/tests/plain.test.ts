import assert from 'node:assert/strict'
import { test } from 'node:test'
import { reactive } from 'vue'
import { toPlain } from '../utils/plain.ts'

test('toPlain removes nested Vue proxies before structured cloning', () => {
  const payload = reactive({
    workflow: reactive({ nodes: [{ id: 1, widgets_values: ['model.safetensors'] }] }),
  })
  const message = toPlain({ type: 'workflow-preview/request', action: 'loadWorkflow', payload })
  assert.doesNotThrow(() => structuredClone(message))
  assert.deepEqual(message.payload.workflow.nodes, [{ id: 1, widgets_values: ['model.safetensors'] }])
})
