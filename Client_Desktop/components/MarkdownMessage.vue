<template>
  <div v-if="html" class="chat-markdown" v-html="html" />
  <p v-else class="whitespace-pre-wrap break-words">{{ content }}</p>
</template>

<script setup lang="ts">
import { marked } from 'marked'
import { onMounted, ref, watch } from 'vue'

const props = defineProps<{ content: string }>()
const html = ref('')
let sanitizer: ((value: string) => string) | undefined

function render() {
  if (!props.content) {
    html.value = ''
    return
  }
  const rendered = marked.parse(props.content, { gfm: true, breaks: true })
  html.value = sanitizer ? sanitizer(String(rendered)) : ''
}

onMounted(async () => {
  const { default: DOMPurify } = await import('dompurify')
  sanitizer = value => DOMPurify.sanitize(value)
  render()
})

watch(() => props.content, render)
</script>

<style scoped>
.chat-markdown {
  overflow-wrap: anywhere;
  line-height: 1.5;
}
.chat-markdown :deep(p) {
  margin: 0.35rem 0;
}
.chat-markdown :deep(ul),
.chat-markdown :deep(ol) {
  margin: 0.35rem 0;
  padding-left: 1.25rem;
}
.chat-markdown :deep(ul) {
  list-style: disc;
}
.chat-markdown :deep(ol) {
  list-style: decimal;
}
.chat-markdown :deep(pre) {
  overflow: auto;
  margin: 0.5rem 0;
  border-radius: 0.375rem;
  background: color-mix(in srgb, currentColor 8%, transparent);
  padding: 0.5rem;
  font-size: 0.75rem;
}
.chat-markdown :deep(code) {
  font-size: 0.85em;
}
.chat-markdown :deep(a) {
  color: var(--ui-primary);
  text-decoration: underline;
}
</style>
