<template>
  <UCard v-if="loading" class="mt-6">
    <div class="flex items-center gap-3 text-sm text-muted">
      <UIcon name="i-lucide-sparkles" class="size-5 animate-pulse text-primary" />
      <span>{{ t('models.aiSummaryLoading') }}</span>
    </div>
  </UCard>

  <UCard v-else-if="error || empty" class="mt-6">
    <div v-if="originalDescription" class="description-content text-sm leading-relaxed text-default" v-html="renderedOriginal" />
    <p v-else class="text-sm text-muted">{{ t('models.noDesc') }}</p>
  </UCard>

  <UCard v-else class="mt-6">
    <template #header>
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex items-center gap-2">
          <span class="grid size-8 place-items-center rounded-lg bg-primary/10 text-primary">
            <UIcon name="i-lucide-sparkles" class="size-4" />
          </span>
          <h2 class="font-semibold text-highlighted">{{ t('models.aiSummary') }}</h2>
        </div>
        <UBadge v-if="summary?.status === 'processing'" color="warning" variant="soft">
          {{ t('models.aiSummaryProcessing') }}
        </UBadge>
        <UBadge v-else color="neutral" variant="soft">{{ t('models.aiGenerated') }}</UBadge>
      </div>
    </template>

    <div v-if="!showOriginal">
      <div class="ai-summary-content text-sm leading-relaxed text-default" v-html="renderedSummary" />
      <UButton
        v-if="originalDescription"
        @click="showOriginal = true"
        :label="t('models.showOriginal')"
        icon="i-lucide-file-text"
        color="neutral"
        variant="soft"
        size="sm"
        class="mt-5"
      />
    </div>

    <div v-else>
      <div class="description-content text-sm leading-relaxed text-default" v-html="renderedOriginal" />
      <UButton
        @click="showOriginal = false"
        :label="t('models.showAISummary')"
        icon="i-lucide-sparkles"
        color="neutral"
        variant="soft"
        size="sm"
        class="mt-5"
      />
    </div>
  </UCard>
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
.description-content,
.ai-summary-content {
  overflow-wrap: anywhere;
}

.description-content :deep(a),
.ai-summary-content :deep(a) {
  color: var(--ui-primary);
  text-decoration: underline;
  text-underline-offset: 0.2em;
}

.description-content :deep(pre),
.ai-summary-content :deep(pre) {
  background: var(--ui-bg-muted);
  border: 1px solid var(--ui-border);
  border-radius: 0.5rem;
  padding: 1rem;
  overflow-x: auto;
  white-space: pre-wrap;
  word-wrap: break-word;
  font-size: 0.8125rem;
  line-height: 1.6;
  margin: 0.75rem 0;
}

.description-content :deep(code),
.ai-summary-content :deep(code) {
  background: var(--ui-bg-muted);
  border: 1px solid var(--ui-border);
  border-radius: 0.25rem;
  padding: 0.125rem 0.375rem;
  font-size: 0.8125rem;
  color: var(--ui-primary);
}

.description-content :deep(pre code),
.ai-summary-content :deep(pre code) {
  background: none;
  border: none;
  padding: 0;
  color: var(--ui-text);
}

.description-content :deep(h1),
.ai-summary-content :deep(h1) {
  font-size: 1.5rem;
  font-weight: 700;
  color: var(--ui-text-highlighted);
  margin: 1.25rem 0 0.5rem;
}

.description-content :deep(h2),
.ai-summary-content :deep(h2) {
  font-size: 1.25rem;
  font-weight: 600;
  color: var(--ui-text-highlighted);
  margin: 1rem 0 0.5rem;
}

.description-content :deep(h3),
.ai-summary-content :deep(h3) {
  font-size: 1.1rem;
  font-weight: 600;
  color: var(--ui-text-highlighted);
  margin: 0.75rem 0 0.5rem;
}

.description-content :deep(strong),
.ai-summary-content :deep(strong) {
  font-weight: 700;
  color: var(--ui-text-highlighted);
}

.description-content :deep(em),
.ai-summary-content :deep(em) {
  font-style: italic;
  color: var(--ui-text-muted);
}

.description-content :deep(ul),
.description-content :deep(ol),
.ai-summary-content :deep(ul),
.ai-summary-content :deep(ol) {
  padding-left: 1.5rem;
  margin: 0.5rem 0;
}

.description-content :deep(ul),
.ai-summary-content :deep(ul) { list-style: disc; }

.description-content :deep(ol),
.ai-summary-content :deep(ol) { list-style: decimal; }

.description-content :deep(img),
.ai-summary-content :deep(img) {
  max-width: 100%;
  height: auto;
  border-radius: 0.5rem;
}

.description-content :deep(p),
.description-content :deep(div),
.ai-summary-content :deep(p),
.ai-summary-content :deep(div) { overflow-wrap: anywhere; }

.description-content :deep(li),
.ai-summary-content :deep(li) {
  margin: 0.25rem 0;
}
</style>
