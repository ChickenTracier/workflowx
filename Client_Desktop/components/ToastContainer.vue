<template>
  <Teleport to="body">
    <div class="fixed top-4 right-4 z-[9999] flex flex-col gap-2 max-w-sm">
      <TransitionGroup name="toast">
        <div
          v-for="t in toastList"
          :key="t.id"
          class="flex items-center gap-3 px-4 py-3 rounded-lg shadow-lg backdrop-blur text-sm cursor-pointer"
          :class="t.type === 'success'
            ? 'bg-green-600/90 text-white border border-green-500'
            : 'bg-red-600/90 text-white border border-red-500'"
          @click="dismiss(t.id)"
        >
          <span v-if="t.type === 'success'" class="text-lg shrink-0">✓</span>
          <span v-else class="text-lg shrink-0">✗</span>
          <span class="flex-1 break-all">{{ t.message }}</span>
          <button class="text-white/60 hover:text-white shrink-0 text-xs ml-1">✕</button>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
const { toasts: toastList, dismiss } = useToast()
</script>

<style scoped>
.toast-enter-active { transition: all 0.3s ease-out; }
.toast-leave-active { transition: all 0.2s ease-in; }
.toast-enter-from { opacity: 0; transform: translateX(40px); }
.toast-leave-to { opacity: 0; transform: translateX(40px); }
</style>
