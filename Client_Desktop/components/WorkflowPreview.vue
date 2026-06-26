<template>
  <div
    :class="zoomed
      ? 'fixed inset-0 z-[10000]'
      : 'w-full h-full relative'"
    style="background:#202020"
  >
    <button
      @click="$emit('close')"
      class="absolute top-2 left-2 z-10 w-7 h-7 flex items-center justify-center rounded-full bg-black/50 text-white/70 hover:bg-white/20 hover:text-white text-sm transition-colors"
      :title="t('workflows.closePreview')"
    >×</button>
    <button
      v-if="zoomed"
      @click="zoomed = false"
      class="absolute top-2 left-10 z-10 w-7 h-7 flex items-center justify-center rounded-full bg-black/50 text-white/70 hover:bg-white/20 hover:text-white text-sm transition-colors"
      title="Minimize"
    >−</button>
    <button
      @click="zoomed = !zoomed"
      class="absolute top-2 right-2 z-10 w-7 h-7 flex items-center justify-center rounded-full bg-black/50 text-white/70 hover:bg-white/20 hover:text-white text-sm transition-colors"
      title="Enlarge"
    >⛶</button>

    <iframe
      v-if="previewUrl"
      :src="previewUrl"
      class="w-full h-full border-none"
    ></iframe>
  </div>
</template>

<script setup lang="ts">
const { t } = useLocale()

const props = defineProps<{ workflowJson: string }>()
defineEmits<{ close: [] }>()

const zoomed = ref(false)

const config = useRuntimeConfig()

function toBase64(str: string): string {
  const encoder = new TextEncoder()
  const bytes = encoder.encode(str)
  let binary = ''
  for (let i = 0; i < bytes.length; i++) {
    binary += String.fromCharCode(bytes[i])
  }
  return btoa(binary)
}

const previewUrl = computed(() => {
  if (!props.workflowJson) return ''
  const b64 = toBase64(props.workflowJson)
  return `${config.public.apiBase}/preview/workflow?data=${encodeURIComponent(b64)}`
})
</script>
