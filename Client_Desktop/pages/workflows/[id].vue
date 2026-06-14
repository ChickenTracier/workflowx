<template>
  <div>
    <!-- Loading -->
    <div v-if="loading" class="text-center py-20">
      <div class="inline-block w-8 h-8 border-2 border-purple-600 border-t-transparent rounded-full animate-spin"></div>
    </div>

    <!-- Error -->
    <div v-else-if="error" class="text-center py-20">
      <p class="text-red-400">{{ error }}</p>
      <NuxtLink to="/" class="mt-4 inline-block text-sm text-purple-400 hover:text-purple-300">Back</NuxtLink>
    </div>

    <!-- Content -->
    <template v-else-if="workflow">
      <NuxtLink to="/" class="inline-flex items-center gap-1 text-sm text-gray-400 hover:text-white mb-6 transition-colors">
        ← Back to Explore
      </NuxtLink>

      <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <!-- Left: Cover + Info -->
        <div class="lg:col-span-2 space-y-6">
          <!-- Cover -->
          <div v-if="workflow.cover_url" class="aspect-video bg-gray-900 rounded-xl overflow-hidden border border-gray-800">
            <img :src="workflow.cover_url" :alt="workflow.title" class="w-full h-full object-cover" />
          </div>

          <!-- Workflow JSON File -->
          <div v-if="workflow.workflow_json" class="p-4 rounded-xl bg-gray-900 border border-gray-800">
            <div class="flex items-center justify-between mb-3">
              <h3 class="text-sm font-semibold text-gray-300">Workflow JSON</h3>
              <button
                @click="downloadJson"
                class="px-3 py-1.5 text-xs rounded-lg bg-purple-600 text-white hover:bg-purple-500 transition-colors"
              >
                Download
              </button>
            </div>
            <div class="flex items-center gap-2 text-xs text-gray-400">
              <span class="px-2 py-0.5 rounded bg-gray-800">.json</span>
              <span>{{ (workflow.workflow_json.length / 1024).toFixed(1) }} KB</span>
            </div>
          </div>

          <!-- Model Refs -->
          <div v-if="workflow.model_refs && workflow.model_refs.length > 0" class="p-4 rounded-xl bg-gray-900 border border-gray-800">
            <h3 class="text-sm font-semibold text-gray-300 mb-3">Models ({{ workflow.model_refs.length }})</h3>
            <div class="grid gap-2">
              <div
                v-for="ref in workflow.model_refs"
                :key="ref.id"
                class="flex items-center justify-between p-3 rounded-lg bg-gray-800"
              >
                <div class="min-w-0 flex-1">
                  <p class="text-sm text-white truncate">{{ ref.model_name }}</p>
                  <p class="text-xs text-gray-500 mt-0.5">
                    <span class="px-1.5 py-0.5 rounded bg-purple-600/20 text-purple-400 text-xs mr-1">{{ ref.model_type }}</span>
                    Node: {{ ref.node_id }}
                  </p>
                </div>
                <a
                  v-if="ref.civitai_model_id"
                  :href="`/models/${ref.civitai_model_id}`"
                  class="flex-shrink-0 ml-3 px-3 py-1.5 text-xs rounded-lg bg-purple-600/20 text-purple-400 border border-purple-600/30 hover:bg-purple-600/40 transition-colors"
                >
                  View
                </a>
                <a
                  v-else-if="ref.download_url"
                  :href="ref.download_url"
                  target="_blank"
                  class="flex-shrink-0 ml-3 px-3 py-1.5 text-xs rounded-lg border border-gray-700 text-gray-400 hover:text-white hover:border-gray-500 transition-colors"
                >
                  Search
                </a>
              </div>
            </div>
          </div>
        </div>

        <!-- Right: Meta -->
        <div class="space-y-6">
          <div>
            <span v-if="workflow.category" class="px-2 py-0.5 text-xs rounded-full bg-purple-600/20 text-purple-400 border border-purple-600/30">
              {{ workflow.category }}
            </span>
            <h1 class="text-2xl font-bold text-white mt-2">{{ workflow.title }}</h1>
          </div>

          <p class="text-gray-400 text-sm leading-relaxed prose prose-invert max-w-none" v-html="workflow.description || 'No description'"></p>

          <!-- Author -->
          <div v-if="workflow.user" class="flex items-center gap-3 p-3 rounded-lg bg-gray-900 border border-gray-800">
            <div class="w-10 h-10 rounded-full bg-purple-600 flex items-center justify-center text-white font-bold text-sm">
              {{ workflow.user.username?.charAt(0).toUpperCase() }}
            </div>
            <div>
              <p class="text-sm text-white">{{ workflow.user.username }}</p>
              <p class="text-xs text-gray-500">{{ workflow.created_at?.slice(0, 10) }}</p>
            </div>
          </div>

          <!-- Stats -->
          <div class="flex gap-4 p-3 rounded-lg bg-gray-900 border border-gray-800">
            <div class="text-center">
              <p class="text-lg font-bold text-white">{{ workflow.like_count || 0 }}</p>
              <p class="text-xs text-gray-500">Likes</p>
            </div>
            <div class="text-center">
              <p class="text-lg font-bold text-white">{{ workflow.star_count || 0 }}</p>
              <p class="text-xs text-gray-500">Stars</p>
            </div>
            <div class="text-center">
              <p class="text-lg font-bold text-white">{{ workflow.view_count || 0 }}</p>
              <p class="text-xs text-gray-500">Views</p>
            </div>
            <div class="text-center">
              <p class="text-lg font-bold text-white">{{ workflow.comment_count || 0 }}</p>
              <p class="text-xs text-gray-500">Comments</p>
            </div>
          </div>

          <!-- Tags -->
          <div v-if="workflow.tags" class="flex flex-wrap gap-1">
            <span
              v-for="(tag, i) in workflow.tags.split(',').filter(Boolean)"
              :key="i"
              class="px-2 py-0.5 text-xs rounded-full bg-gray-800 text-gray-400"
            >
              {{ tag.trim() }}
            </span>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
const route = useRoute()
const api = useAPI()

const workflow = ref<any>(null)
const loading = ref(true)
const error = ref('')

function downloadJson() {
  if (!workflow.value?.workflow_json) return
  const blob = new Blob([workflow.value.workflow_json], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `workflow-${workflow.value.id || 'download'}.json`
  a.click()
  URL.revokeObjectURL(url)
}

onMounted(async () => {
  try {
    const id = Number(route.params.id)
    const res = await api.getWorkflow(id)
    if (res.code === 0) {
      workflow.value = res.data
    } else {
      error.value = res.message || 'Workflow not found'
    }
  } catch (e: any) {
    error.value = e.message || 'Failed to load'
  } finally {
    loading.value = false
  }
})
</script>
