<template>
  <div
    :class="zoomed
      ? 'fixed inset-0 z-[10001] flex items-center justify-center p-2 sm:p-6'
      : 'relative h-full w-full bg-default'"
  >
    <!-- Backdrop -->
    <div
      v-if="zoomed"
      class="absolute inset-0 bg-black/60 backdrop-blur-sm"
      @click="zoomed = false"
    />

    <!-- Content box -->
    <div
      :class="zoomed
        ? 'relative h-full w-full max-w-[96rem] overflow-hidden rounded-2xl border border-default bg-default shadow-2xl'
        : 'absolute inset-0 h-full w-full overflow-hidden'"
    >
      <UButton
        @click="$emit('close')"
        icon="i-lucide-x"
        color="neutral"
        variant="solid"
        size="xs"
        square
        :class="[connected ? 'top-10' : 'top-2', 'absolute left-2 z-10 opacity-85 shadow-lg']"
        :title="t('workflows.closePreview')"
        :aria-label="t('workflows.closePreview')"
      />

      <div :class="[connected ? 'top-10' : 'top-2', 'absolute right-2 left-11 z-10 flex flex-wrap items-center justify-end gap-2 sm:left-auto']">
        <template v-if="!connected">
          <select v-model="connectionMode" class="h-8 rounded-md border border-default bg-default px-2 text-xs text-default shadow-lg outline-none focus:border-primary focus:ring-2 focus:ring-primary/20">
            <option value="direct">{{ t('workflows.directMode') }}</option>
            <option value="proxy">{{ t('workflows.proxyMode') }}</option>
          </select>
          <input v-model="backendUrl" type="text" :placeholder="connectionMode === 'direct' ? t('workflows.localPlaceholder') : t('workflows.remotePlaceholder')" class="h-8 min-w-28 flex-1 rounded-md border border-default bg-default px-2 text-xs text-highlighted shadow-lg outline-none placeholder:text-dimmed focus:border-primary focus:ring-2 focus:ring-primary/20 sm:w-44 sm:flex-none" @keyup.enter="connect" />
          <UButton @click="connect" :disabled="!backendUrl.trim()" :loading="connecting" :label="t('workflows.connect')" size="xs" class="shadow-lg" />
        </template>
        <template v-else>
          <span class="size-2 shrink-0 rounded-full bg-success ring-4 ring-success/15" />
          <span class="hidden max-w-40 truncate rounded-md bg-default/90 px-2 py-1 text-xs text-muted shadow sm:inline">{{ backendUrl }}</span>
          <UBadge color="neutral" variant="solid" class="hidden sm:inline-flex">{{ connectionMode === 'direct' ? t('workflows.directMode') : t('workflows.proxyMode') }}</UBadge>
          <UButton @click="disconnect" :label="t('workflows.disconnect')" color="neutral" variant="solid" size="xs" class="shadow-lg" />
        </template>
        <UButton
          @click="zoomed = !zoomed"
          :icon="zoomed ? 'i-lucide-minimize-2' : 'i-lucide-maximize-2'"
          color="neutral"
          variant="solid"
          size="xs"
          square
          class="shadow-lg"
          :title="zoomed ? t('workflows.minimize') : t('workflows.enlarge')"
          :aria-label="zoomed ? t('workflows.minimize') : t('workflows.enlarge')"
        />
      </div>

      <div v-if="connError" class="absolute top-24 right-2 z-10 max-w-xs rounded-lg bg-error px-3 py-2 text-xs text-white shadow-lg sm:top-12">{{ t('workflows.connectFailed') }}</div>

      <iframe v-if="previewUrl" :key="previewKey" :src="previewUrl" :title="t('workflows.previewGraph')" class="h-full w-full border-0"></iframe>
    </div>

    <!-- Direct Warning Popup -->
    <div
      v-if="showDirectPopup"
      class="fixed inset-0 z-[10002] flex items-center justify-center bg-black/60 p-4 backdrop-blur-sm"
      @click.self="showDirectPopup = false"
    >
      <UCard class="w-full max-w-sm shadow-2xl">
        <div class="mb-4 flex items-start justify-between gap-4">
          <span class="grid size-10 place-items-center rounded-full bg-warning/10 text-warning">
            <UIcon name="i-lucide-triangle-alert" class="size-5" />
          </span>
          <UButton @click="showDirectPopup = false" icon="i-lucide-x" color="neutral" variant="ghost" size="xs" square :aria-label="t('workflows.cancel')" />
        </div>
        <p class="mb-6 text-sm leading-relaxed text-default">{{ popupMessage }}</p>
        <div class="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
          <UButton @click="showDirectPopup = false" :label="t('workflows.cancel')" color="neutral" variant="soft" class="justify-center" />
          <UButton @click="confirmConnect" :label="t('workflows.ok')" class="justify-center" />
        </div>
      </UCard>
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
    binary += String.fromCharCode(bytes[i]!)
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
