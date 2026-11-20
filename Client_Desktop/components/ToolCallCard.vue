<template>
  <div class="mt-2 rounded-md border border-default bg-default/40 p-2 text-xs">
    <div class="flex items-center gap-2">
      <span class="font-medium text-default">{{ tool.name }}</span>
      <span v-if="status" class="text-muted">{{ status === 'running' ? '…' : '✓' }}</span>
    </div>
    <p v-if="summary" class="mt-1 text-muted">{{ summary }}</p>
    <div v-if="fields.length" class="mt-1 grid gap-1 text-muted">
      <p v-for="field in fields" :key="field.key">
        <span class="text-default">{{ field.key }}:</span> {{ field.value }}
      </p>
    </div>
    <details v-if="tool.arguments || tool.result !== undefined" class="mt-2 text-muted">
      <summary class="cursor-pointer">Raw</summary>
      <pre v-if="tool.arguments" class="mt-1 max-h-32 overflow-auto whitespace-pre-wrap break-words">{{ tool.arguments }}</pre>
      <pre v-if="tool.result !== undefined" class="mt-1 max-h-32 overflow-auto whitespace-pre-wrap break-words">{{ resultText }}</pre>
    </details>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ tool: { name: string; arguments?: string; result?: unknown }; status?: string }>()

function parse(value: unknown): unknown {
  if (typeof value !== 'string') return value
  try {
    return JSON.parse(value)
  } catch {
    return value
  }
}

const args = computed(() => {
  const value = parse(props.tool.arguments)
  return value && typeof value === 'object' && !Array.isArray(value) ? value as Record<string, unknown> : {}
})
const result = computed(() => parse(props.tool.result))
const resultText = computed(() => typeof result.value === 'string' ? result.value : JSON.stringify(result.value, null, 2))

const fields = computed(() => {
  const keys: string[] = []
  if (props.tool.name === 'search_models') keys.push('query', 'type', 'base_model', 'installed_only')
  else if (props.tool.name === 'get_model' || props.tool.name === 'resolve_model_file') keys.push('model_id')
  else if (props.tool.name === 'list_installed_models') keys.push('type', 'query')
  return keys
    .filter(key => args.value[key] !== undefined && args.value[key] !== '')
    .map(key => ({ key, value: String(args.value[key]) }))
})

const summary = computed(() => {
  const value = result.value as any
  if (!value || typeof value !== 'object') return ''
  if (props.tool.name === 'search_models' || props.tool.name === 'list_installed_models') {
    const models = Array.isArray(value.models) ? value.models : []
    const names = models.slice(0, 4).map((item: any) => item.name || item.installed_name).filter(Boolean)
    return `${models.length} model${models.length === 1 ? '' : 's'}${names.length ? `: ${names.join(', ')}` : ''}`
  }
  if (props.tool.name === 'get_model' || props.tool.name === 'resolve_model_file') {
    const model = value.model || value
    return [model.name, model.type, model.base_model, model.installed_name].filter(Boolean).join(' · ')
  }
  return ''
})
</script>
