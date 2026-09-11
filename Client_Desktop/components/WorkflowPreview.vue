<template>
  <div
    :class="zoomed
      ? 'fixed inset-0 z-[10001] flex items-center justify-center'
      : 'w-full h-full relative'"
    :style="zoomed ? '' : 'background:#202020'"
  >
    <!-- Backdrop -->
    <div
      v-if="zoomed"
      class="absolute inset-0 bg-black/50 backdrop-blur-sm"
      @click="zoomed = false"
    />

    <!-- Content box -->
    <div
      :class="zoomed
        ? 'relative bg-gray-900 border border-gray-700 rounded-xl overflow-hidden shadow-2xl'
        : 'w-full h-full absolute inset-0'"
      :style="zoomed ? 'width:90vw;height:90vh' : ''"
    >
      <button
        @click="$emit('close')"
        :class="[connected ? 'top-10' : 'top-2', 'absolute left-2 z-10 w-7 h-7 flex items-center justify-center rounded-full bg-black/50 text-white/70 hover:bg-white/20 hover:text-white text-sm transition-colors']"
        :title="t('workflows.closePreview')"
      >×</button>

      <div :class="[connected ? 'top-10' : 'top-2', 'absolute right-2 z-10 flex items-center gap-2']">
        <template v-if="!connected">
          <select v-model="connectionMode" class="w-20 px-1 py-1 text-xs rounded bg-gray-800 border border-gray-600 text-gray-300 focus:outline-none focus:border-purple-500">
            <option value="direct">{{ t('workflows.directMode') }}</option>
            <option value="proxy">{{ t('workflows.proxyMode') }}</option>
          </select>
          <input v-model="backendUrl" type="text" :placeholder="connectionMode === 'direct' ? t('workflows.localPlaceholder') : t('workflows.remotePlaceholder')" class="w-44 px-2 py-1 text-xs rounded bg-gray-800 border border-gray-600 text-white placeholder-gray-500 focus:outline-none focus:border-purple-500" @keyup.enter="connect" />
          <button @click="connect" :disabled="!backendUrl.trim()" class="px-3 py-1 text-xs rounded bg-purple-600 text-white hover:bg-purple-500 disabled:opacity-50 transition-colors whitespace-nowrap">{{ connecting ? '...' : t('workflows.connect') }}</button>
        </template>
        <template v-else>
          <span class="w-2 h-2 rounded-full bg-green-400 flex-shrink-0" />
          <span class="text-xs text-gray-400 max-w-[160px] truncate hidden sm:inline">{{ backendUrl }}</span>
          <span class="text-xs text-gray-500 bg-gray-800 px-1 py-0.5 rounded hidden sm:inline">{{ connectionMode === 'direct' ? t('workflows.directMode') : t('workflows.proxyMode') }}</span>
          <button @click="disconnect" class="px-2 py-1 text-xs rounded bg-gray-700 text-gray-300 hover:bg-gray-600 transition-colors whitespace-nowrap">{{ t('workflows.disconnect') }}</button>
        </template>
        <button
          @click="zoomed = !zoomed"
          class="w-7 h-7 flex items-center justify-center rounded-full bg-black/50 text-white/70 hover:bg-white/20 hover:text-white text-sm transition-colors"
          :title="zoomed ? t('workflows.minimize') : t('workflows.enlarge')"
        >⛶</button>
      </div>

      <div v-if="connError" class="absolute top-12 right-2 z-10 px-3 py-1.5 text-xs rounded bg-red-600/90 text-white max-w-xs">{{ t('workflows.connectFailed') }}</div>

      <iframe v-if="previewUrl" :key="previewKey" :src="previewUrl" class="w-full h-full border-none"></iframe>
    </div>

    <!-- Direct Warning Popup -->
    <div
      v-if="showDirectPopup"
      class="fixed inset-0 z-[10002] flex items-center justify-center bg-black/40 backdrop-blur-sm"
      @click.self="showDirectPopup = false"
    >
      <div class="bg-gray-900 border border-gray-700 rounded-xl p-6 max-w-sm mx-4 shadow-2xl">
        <div class="flex items-start justify-between mb-4">
          <span class="text-amber-400 text-lg">⚠</span>
          <button @click="showDirectPopup = false" class="text-gray-500 hover:text-white text-lg leading-none">×</button>
        </div>
        <p class="text-sm text-gray-300 mb-6">{{ popupMessage }}</p>
        <div class="flex justify-end gap-3">
          <button @click="showDirectPopup = false" class="px-4 py-2 text-xs rounded-lg bg-gray-700 text-gray-300 hover:bg-gray-600 transition-colors">{{ t('workflows.cancel') }}</button>
          <button @click="confirmConnect" class="px-4 py-2 text-xs rounded-lg bg-purple-600 text-white hover:bg-purple-500 transition-colors">{{ t('workflows.ok') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useLocale } from '~/composables/useLocale'

const { t } = useLocale()

const props = defineProps<{ workflowJson: string }>()
defineEmits<{ close: [] }>()

const zoomed = ref(false)
const backendUrl = ref('')
const connectionMode = ref<'proxy' | 'direct'>('direct')
const connected = ref(false)
const connecting = ref(false)
const connError = ref(false)
const previewKey = ref(0)
const showDirectPopup = ref(false)
const popupKind = ref<'proxyWarning' | 'directWarning' | ''>('')
const popupMessage = computed(() => popupKind.value ? t(`workflows.${popupKind.value}`) : '')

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
  let url = `${config.public.apiBase}/preview/workflow?data=${encodeURIComponent(b64)}`
  if (connected.value && backendUrl.value.trim()) {
    url += '&backend=' + encodeURIComponent(backendUrl.value.trim())
    if (connectionMode.value === 'direct') {
      url += '&__direct=1'
    }
  }
  return url
})

onMounted(() => {
  const saved = localStorage.getItem('preview_backend_url')
  if (saved) backendUrl.value = saved
})

function connect() {
  const url = backendUrl.value.trim()
  if (!url) return

  if (connectionMode.value === 'proxy') {
    popupKind.value = 'proxyWarning'
    showDirectPopup.value = true
    return
  }

  if (
    connectionMode.value === 'direct'
    && typeof window !== 'undefined'
    && window.location.protocol === 'https:'
  ) {
    try {
      const u = new URL(url)
      if (u.hostname !== 'localhost' && u.hostname !== '127.0.0.1' && u.hostname !== '[::1]') {
        popupKind.value = 'directWarning'
        showDirectPopup.value = true
        return
      }
    } catch {}
  }
  doConnect()
}

function confirmConnect() {
  showDirectPopup.value = false
  doConnect()
}

function doConnect() {
  connecting.value = true
  connError.value = false
  try {
    localStorage.setItem('preview_backend_url', backendUrl.value.trim())
    connected.value = true
    previewKey.value++
  } catch {
    connError.value = true
  } finally {
    connecting.value = false
  }
}

function disconnect() {
  connected.value = false
  connError.value = false
  previewKey.value++
}
</script>
