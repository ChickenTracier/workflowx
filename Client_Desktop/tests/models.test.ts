import assert from 'node:assert/strict'
import { test } from 'node:test'
import { civitaiVersionId, matchingBindings, modelBaseName, pickModelFile } from '../utils/models.ts'

test('civitai version ids are read from download links', () => {
  assert.equal(civitaiVersionId('https://civitai.com/api/download/models/123456?type=Model'), 123456)
  assert.equal(civitaiVersionId('https://civitai.com/models/789'), 0)
  assert.equal(civitaiVersionId(undefined), 0)
})

test('model files match by basename across path separators', () => {
  assert.equal(modelBaseName('Checkpoints\\Sub\\Model.safetensors'), 'model.safetensors')
  const bindings = [
    { nodeId: '1', widgetName: 'ckpt_name', name: 'Sub\\Model.safetensors' },
    { nodeId: '2', widgetName: 'ckpt_name', name: 'other.safetensors' },
  ]
  assert.deepEqual(matchingBindings(bindings, { name: 'Model.safetensors' }), [bindings[0]])
  assert.deepEqual(matchingBindings(bindings, { name: 'Unknown', file_name: 'other.safetensors' }), [bindings[1]])
})

test('an exact filename wins over the primary file', () => {
  const files = [
    { id: 1, name: 'primary.safetensors', primary: true },
    { id: 2, name: 'wanted.safetensors', primary: false },
  ]
  assert.equal(pickModelFile(files, ['wanted.safetensors'])?.id, 2)
  assert.equal(pickModelFile(files, ['missing.safetensors'])?.id, 1)
  assert.equal(pickModelFile([], []), undefined)
})
