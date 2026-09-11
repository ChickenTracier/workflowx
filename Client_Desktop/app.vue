<template>
  <div class="min-h-screen bg-gray-950 text-white">
    <NavBar />
    <main class="max-w-7xl mx-auto px-4 py-8">
      <NuxtPage />
    </main>
    <ToastContainer />
  </div>
</template>

<script setup lang="ts">
import { useLocale } from '~/composables/useLocale'

const { initLocale } = useLocale()
onMounted(initLocale)
useHead({
  title: 'WorkflowX - ComfyUI Workflow Sharing',
})
</script>
