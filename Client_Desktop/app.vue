<template>
  <UApp>
    <div class="min-h-screen bg-default text-highlighted">
      <NavBar />
      <main :class="route.path === '/playground' ? 'relative p-2 sm:p-3' : 'relative mx-auto min-h-[calc(100vh-9rem)] max-w-7xl px-4 py-8'">
        <NuxtPage />
      </main>
      <footer v-if="route.path !== '/playground'" class="border-t border-default">
        <div class="mx-auto flex max-w-7xl flex-col gap-4 px-4 py-8 text-sm text-muted sm:flex-row sm:items-center sm:justify-between">
          <span class="font-medium text-default">WorkflowX</span>
          <nav class="flex flex-wrap gap-x-5 gap-y-2" aria-label="Footer navigation">
            <NuxtLink to="/models" class="hover:text-primary">Models</NuxtLink>
            <NuxtLink to="/workflows" class="hover:text-primary">Workflows</NuxtLink>
            <a href="/docs/" class="hover:text-primary">Docs</a>
            <a href="/dev/" class="hover:text-primary">Dev Docs</a>
          </nav>
        </div>
      </footer>
    </div>
  </UApp>
</template>

<script setup lang="ts">
import { useLocale } from '~/composables/useLocale'

const { initLocale } = useLocale()
const route = useRoute()
onMounted(initLocale)
useHead({
  title: 'WorkflowX - ComfyUI Workflow Sharing',
})
</script>
