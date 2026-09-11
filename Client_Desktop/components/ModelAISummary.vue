<template>
  <div v-if="loading" class="mt-6 p-6 rounded-xl bg-gray-900 border border-gray-800">
    <p class="text-sm text-gray-500">{{ t('models.aiSummaryLoading') }}</p>
  </div>

  <div v-else-if="error || empty" class="mt-6 p-6 rounded-xl bg-gray-900 border border-gray-800">
    <div v-if="originalDescription" class="description-content" v-html="renderedOriginal" />
    <p v-else class="text-gray-500">{{ t('models.noDesc') }}</p>
  </div>

  <div v-else class="mt-6 rounded-xl bg-gray-900 border border-gray-800">
    <div v-if="!showOriginal" class="p-6">
      <div class="flex items-center justify-between mb-4">
        <h3 class="text-sm font-semibold text-gray-300">{{ t('models.aiSummary') }}</h3>
        <span v-if="summary?.status === 'processing'" class="text-xs text-amber-400">
          {{ t('models.aiSummaryProcessing') }}
        </span>
        <span v-else class="text-xs text-gray-600">{{ t('models.aiGenerated') }}</span>
      </div>
      <div class="ai-summary-content text-sm text-gray-400 leading-relaxed space-y-3" v-html="renderedSummary" />
      <button
        v-if="originalDescription"
        @click="showOriginal = true"
        class="mt-4 text-xs text-purple-400 hover:text-purple-300 transition-colors"
      >
        {{ t('models.showOriginal') }}
      </button>
    </div>

    <div v-else class="p-6">
      <div class="description-content text-sm leading-relaxed" v-html="renderedOriginal" />
      <button
        @click="showOriginal = false"
        class="mt-4 text-xs text-purple-400 hover:text-purple-300 transition-colors"
      >
        {{ t('models.showAISummary') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { marked } from 'marked'
import { useLocale } from '~/composables/useLocale'

const props = defineProps<{
  modelId: number
  originalDescription?: string | null
}>()

const api = useAPI()
const { t, locale } = useLocale()

const loading = ref(true)
const error = ref(false)
const summary = ref<any>(null)
const showOriginal = ref(false)
const sanitize = shallowRef<(html: string) => string>(() => '')
let sanitizerLoaded = false

const empty = computed(() => !summary.value?.summary_text && !summary.value?.summary_text_en)
const renderedOriginal = computed(() => sanitize.value(props.originalDescription || ''))

const renderedSummary = computed(() => {
  const text = fallbackSummaryText()
  if (!text) return ''

  const tokens = marked.lexer(text, { gfm: true })
  for (const token of tokens as any[]) {
    let inline
    if (token.type === 'heading') inline = token
    if (token.type === 'paragraph' && token.tokens?.length === 1 && token.tokens[0].type === 'strong') {
      inline = token.tokens[0]
    }
    if (!inline) continue

    const key = sectionKey(inline.text)
    if (!key) continue
    const label = t(key)
    inline.text = label
    inline.tokens = [{ type: 'text', raw: label, text: label }]
  }

  return sanitize.value(marked.parser(tokens, { gfm: true, breaks: true }))
})

function sectionKey(text: string) {
  const name = text.trim().replace(/[：:]$/, '').toLowerCase()
  if (name === 'ai summary' || name === 'ai 总结') return 'models.aiSummary'
  if (name === 'tag' || name === 'tags' || name === '标签') return 'models.tagHeader'
  if (name === 'related link' || name === 'related links' || name === '相关链接') return 'models.relatedLinksHeader'
  return ''
}

function fallbackSummaryText() {
  if (!summary.value) return ''
  return locale.value === 'en'
    ? (summary.value.summary_text_en || summary.value.summary_text || '')
    : (summary.value.summary_text || summary.value.summary_text_en || '')
}

async function loadSummary() {
  loading.value = true
  error.value = false
  summary.value = null
  showOriginal.value = false
  try {
    if (!sanitizerLoaded) {
      const { default: DOMPurify } = await import('dompurify')
      sanitize.value = html => DOMPurify.sanitize(html)
      sanitizerLoaded = true
    }
    const res = await api.getModelSummary(props.modelId)
    if (res.code === 0 && res.data) {
      summary.value = res.data
    }
  } catch {
    error.value = true
  } finally {
    loading.value = false
  }
}

watch(() => props.modelId, loadSummary, { immediate: true })
</script>

<style scoped>
.description-content :deep(a) {
  color: #818cf8;
  text-decoration: underline;
}
.description-content :deep(a:hover) {
  color: #a5b4fc;
}
.description-content :deep(pre) {
  background: #1e1e2e;
  border: 1px solid #374151;
  border-radius: 0.5rem;
  padding: 1rem;
  overflow-x: auto;
  white-space: pre-wrap;
  word-wrap: break-word;
  font-size: 0.8125rem;
  line-height: 1.6;
  margin: 0.75rem 0;
}
.description-content :deep(code) {
  background: #1e1e2e;
  border: 1px solid #374151;
  border-radius: 0.25rem;
  padding: 0.125rem 0.375rem;
  font-size: 0.8125rem;
  color: #f472b6;
}
.description-content :deep(pre code) {
  background: none;
  border: none;
  padding: 0;
  color: #d4d4d8;
}
.description-content :deep(h1) {
  font-size: 1.5rem;
  font-weight: 700;
  color: #f3f4f6;
  margin: 1.25rem 0 0.5rem;
}
.description-content :deep(h2) {
  font-size: 1.25rem;
  font-weight: 600;
  color: #e5e7eb;
  margin: 1rem 0 0.5rem;
}
.description-content :deep(h3) {
  font-size: 1.1rem;
  font-weight: 600;
  color: #d1d5db;
  margin: 0.75rem 0 0.5rem;
}
.description-content :deep(strong) {
  font-weight: 700;
  color: #e5e7eb;
}
.description-content :deep(em) {
  font-style: italic;
  color: #d1d5db;
}
.description-content :deep(ul),
.description-content :deep(ol) {
  padding-left: 1.5rem;
  margin: 0.5rem 0;
}
.description-content :deep(li) {
  margin: 0.25rem 0;
}
.description-content {
  word-wrap: break-word;
  overflow-wrap: break-word;
}
.description-content :deep(img) {
  max-width: 100%;
  height: auto;
}
.description-content :deep(p),
.description-content :deep(div) {
  word-wrap: break-word;
  overflow-wrap: break-word;
}

.ai-summary-content :deep(a) {
  color: #818cf8;
  text-decoration: underline;
}
.ai-summary-content :deep(a:hover) {
  color: #a5b4fc;
}
.ai-summary-content :deep(pre) {
  background: #1e1e2e;
  border: 1px solid #374151;
  border-radius: 0.5rem;
  padding: 1rem;
  overflow-x: auto;
  white-space: pre-wrap;
  word-wrap: break-word;
  font-size: 0.8125rem;
  line-height: 1.6;
  margin: 0.75rem 0;
}
.ai-summary-content :deep(code) {
  background: #1e1e2e;
  border: 1px solid #374151;
  border-radius: 0.25rem;
  padding: 0.125rem 0.375rem;
  font-size: 0.8125rem;
  color: #f472b6;
}
.ai-summary-content :deep(pre code) {
  background: none;
  border: none;
  padding: 0;
  color: #d4d4d8;
}
.ai-summary-content :deep(h1) {
  font-size: 1.5rem;
  font-weight: 700;
  color: #f3f4f6;
  margin: 1.25rem 0 0.5rem;
}
.ai-summary-content :deep(h2) {
  font-size: 1.25rem;
  font-weight: 600;
  color: #e5e7eb;
  margin: 1rem 0 0.5rem;
}
.ai-summary-content :deep(h3) {
  font-size: 1.1rem;
  font-weight: 600;
  color: #d1d5db;
  margin: 0.75rem 0 0.5rem;
}
.ai-summary-content :deep(strong) {
  font-weight: 700;
  color: #e5e7eb;
}
.ai-summary-content :deep(em) {
  font-style: italic;
  color: #d1d5db;
}
.ai-summary-content :deep(ul),
.ai-summary-content :deep(ol) {
  padding-left: 1.5rem;
  margin: 0.5rem 0;
}
.ai-summary-content :deep(li) {
  margin: 0.25rem 0;
}
</style>
