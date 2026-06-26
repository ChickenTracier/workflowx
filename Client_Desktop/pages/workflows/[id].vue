<template>
  <div>
    <!-- Loading -->
    <div v-if="loading" class="text-center py-20">
      <div class="inline-block w-8 h-8 border-2 border-purple-600 border-t-transparent rounded-full animate-spin"></div>
    </div>

    <!-- Error -->
    <div v-else-if="error" class="text-center py-20">
      <NuxtLink to="/" class="mt-4 inline-block text-sm text-purple-400 hover:text-purple-300">{{ t('workflows.back') }}</NuxtLink>
    </div>

    <!-- Content -->
    <template v-else-if="workflow">
      <NuxtLink to="/workflows" class="inline-flex items-center gap-1 text-sm text-gray-400 hover:text-white mb-6 transition-colors">
         ← {{ t('workflows.back') }}
      </NuxtLink>

      <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <!-- Left: Cover + Info -->
        <div class="lg:col-span-2 space-y-6">
          <!-- Cover -->
          <div v-if="workflow.cover_url" class="aspect-video bg-gray-900 rounded-xl overflow-hidden border border-gray-800 relative group">
            <!-- Normal mode: cover image + hover overlay -->
            <template v-if="!showPreview">
              <img :src="coverUrl" :alt="workflow.title" class="w-full h-full object-cover" />
              <div class="absolute inset-0 opacity-0 group-hover:opacity-100 transition-opacity duration-200 flex items-center justify-center bg-black/30">
                <button
                  v-if="workflow.workflow_json"
                  @click="showPreview = true"
                  class="px-4 py-2 rounded-lg bg-purple-600/90 text-white text-sm font-medium hover:bg-purple-500 transition-colors flex items-center gap-2"
                >
                  <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 8V4m0 0h4M4 4l5 5m11-1V4m0 0h-4m4 0l-5 5M4 16v4m0 0h4m-4 0l5-5m11 5l-5-5m5 5v-4m0 4h-4"/></svg>
                  {{ t('workflows.previewGraph') }}
                </button>
              </div>
            </template>

            <!-- Preview mode -->
            <WorkflowPreview
              v-if="showPreview"
              :workflow-json="workflow.workflow_json"
              @close="showPreview = false"
            />
          </div>

          <!-- Workflow JSON File -->
          <div v-if="workflow.workflow_json" class="p-4 rounded-xl bg-gray-900 border border-gray-800">
            <div class="flex items-center justify-between mb-3">
              <h3 class="text-sm font-semibold text-gray-300">{{ t('workflows.json') }}</h3>
              <button
                @click="downloadJson"
                class="px-3 py-1.5 text-xs rounded-lg bg-purple-600 text-white hover:bg-purple-500 transition-colors"
              >
                {{ t('workflows.download') }}
              </button>
            </div>
            <div class="flex items-center gap-2 text-xs text-gray-400">
              <span class="px-2 py-0.5 rounded bg-gray-800">.json</span>
              <span>{{ (workflow.workflow_json.length / 1024).toFixed(1) }} KB</span>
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
            <button
              v-if="user && workflow.user?.id === user.id"
              @click="deleteWorkflow"
              :disabled="deleting"
              class="mt-3 px-3 py-1.5 text-xs rounded-lg border border-red-800 text-red-400 hover:bg-red-600/20 hover:text-red-300 transition-colors disabled:opacity-50"
            >
              {{ deleting ? t('workflows.deleting') : t('workflows.remove') }}
            </button>
          </div>

          <p class="text-gray-400 text-sm leading-relaxed prose prose-invert max-w-none" v-html="workflow.description || t('models.noDesc')"></p>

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
          <div class="flex gap-2 p-3 rounded-lg bg-gray-900 border border-gray-800 flex-wrap">
            <button
              @click="toggleLike"
              :disabled="likeLoading"
              class="flex items-center gap-1 px-3 py-1.5 text-xs rounded-lg transition-colors"
              :class="workflow.is_liked ? 'bg-pink-600/20 text-pink-400 border border-pink-600/30' : 'bg-gray-800 text-gray-400 hover:text-white border border-gray-700'"
            >
              <span>{{ workflow.is_liked ? '❤' : '🤍' }}</span>
              <span class="font-bold">{{ workflow.like_count || 0 }}</span>
              <span class="hidden sm:inline">{{ t('workflows.likes') }}</span>
            </button>
            <button
              @click="toggleStar"
              :disabled="starLoading"
              class="flex items-center gap-1 px-3 py-1.5 text-xs rounded-lg transition-colors"
              :class="workflow.is_starred ? 'bg-amber-600/20 text-amber-400 border border-amber-600/30' : 'bg-gray-800 text-gray-400 hover:text-white border border-gray-700'"
            >
              <span>{{ workflow.is_starred ? '★' : '☆' }}</span>
              <span class="font-bold">{{ workflow.star_count || 0 }}</span>
              <span class="hidden sm:inline">{{ t('workflows.favorites') }}</span>
            </button>
            <div class="flex items-center gap-1 px-3 py-1.5 text-xs text-gray-400">
              <span>👁</span>
              <span class="font-bold">{{ workflow.view_count || 0 }}</span>
              <span class="hidden sm:inline">{{ t('workflows.views') }}</span>
            </div>
            <div class="flex items-center gap-1 px-3 py-1.5 text-xs text-gray-400">
              <span>💬</span>
              <span class="font-bold">{{ workflow.comment_count || 0 }}</span>
              <span class="hidden sm:inline">{{ t('workflows.comments') }}</span>
            </div>
          </div>

          <!-- Model Refs -->
          <div v-if="workflow.model_refs && workflow.model_refs.length > 0" class="p-4 rounded-xl bg-gray-900 border border-gray-800">
            <h3 class="text-sm font-semibold text-gray-300 mb-3">{{ t('workflows.models') }} ({{ workflow.model_refs.length }})</h3>
            <div class="grid gap-2">
              <div
                v-for="ref in workflow.model_refs"
                :key="ref.id"
                class="flex items-center justify-between p-3 rounded-lg bg-gray-800"
              >
                <NuxtLink
                  v-if="ref.civitai_model_id"
                  :to="`/models/${ref.civitai_model_id}`"
                  class="flex items-center gap-3 min-w-0 flex-1 hover:opacity-80 transition-opacity"
                >
                  <img
                    v-if="ref.preview_url"
                    :src="imageProxy.proxyUrl(ref.preview_url)"
                    class="w-10 h-10 rounded-lg object-cover flex-shrink-0 bg-gray-700"
                  />
                  <div class="min-w-0">
                    <p class="text-sm text-white truncate">{{ ref.model_name }}</p>
                    <p class="text-xs text-gray-500 mt-0.5">
                      <span class="px-1.5 py-0.5 rounded bg-purple-600/20 text-purple-400 text-xs mr-1">{{ ref.model_type }}</span>
                      {{ t('workflows.node') }}: {{ ref.node_id }}
                    </p>
                  </div>
                </NuxtLink>
                <div v-else class="flex items-center gap-3 min-w-0 flex-1">
                  <div class="w-10 h-10 rounded-lg bg-gray-700 flex items-center justify-center text-gray-500 text-xs flex-shrink-0">M</div>
                  <div class="min-w-0">
                    <p class="text-sm text-white truncate">{{ ref.model_name }}</p>
                    <p class="text-xs text-gray-500 mt-0.5">
                      <span class="px-1.5 py-0.5 rounded bg-purple-600/20 text-purple-400 text-xs mr-1">{{ ref.model_type }}</span>
                      {{ t('workflows.node') }}: {{ ref.node_id }}
                    </p>
                  </div>
                </div>
              </div>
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

      <!-- Comments -->
      <div class="mt-10 border-t border-gray-800 pt-8">
        <h3 class="text-sm font-semibold text-gray-300 mb-4">{{ t('workflows.comments') }} ({{ totalComments }})</h3>

        <!-- New Comment -->
        <div v-if="token" class="mb-6">
          <textarea
            v-model="newComment"
            rows="2"
            :placeholder="t('workflows.writeComment')"
            class="w-full px-3 py-2 text-sm rounded-lg bg-gray-900 border border-gray-700 text-white placeholder-gray-500 focus:outline-none focus:border-purple-600 resize-none"
          ></textarea>
          <button
            @click="submitComment"
            :disabled="!newComment.trim() || commentSubmitting"
            class="mt-2 px-4 py-1.5 text-xs rounded-lg bg-purple-600 text-white hover:bg-purple-500 disabled:opacity-50 transition-colors"
          >
            {{ commentSubmitting ? '...' : t('workflows.post') }}
          </button>
        </div>
        <NuxtLink v-else :to="`/login?redirect=/workflows/${workflow?.id}`" class="inline-block mb-6 text-sm text-purple-400 hover:text-purple-300">
          {{ t('workflows.loginToComment') }}
        </NuxtLink>

        <!-- Comment List -->
        <div v-if="comments.length > 0" class="space-y-3">
          <div v-for="c in comments" :key="c.id" class="p-3 rounded-lg bg-gray-900 border border-gray-800">
            <div class="flex items-center gap-2 mb-2">
              <div class="w-6 h-6 rounded-full bg-purple-600 flex items-center justify-center text-white font-bold text-xs">
                {{ c.user?.username?.charAt(0).toUpperCase() }}
              </div>
              <span class="text-sm text-white">{{ c.user?.username }}</span>
              <span class="text-xs text-gray-500">{{ c.created_at?.slice(0, 10) }}</span>
              <button
                v-if="token && user && c.user?.id === user.id"
                @click="deleteComment(c.id)"
                class="ml-auto text-xs text-gray-500 hover:text-red-400"
              >{{ t('workflows.delete') }}</button>
            </div>
            <p class="text-sm text-gray-300">{{ c.content }}</p>
          </div>
        </div>
        <div v-else-if="!loadingComments" class="text-sm text-gray-500">{{ t('workflows.noComments') }}</div>

        <div v-if="comments.length < totalComments" class="mt-4 text-center">
          <button @click="loadMoreComments" class="text-sm text-purple-400 hover:text-purple-300">{{ t('workflows.loadMore') }}</button>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
const { t } = useLocale()
const route = useRoute()
const config = useRuntimeConfig()
const api = useAPI()
const imageProxy = useImageProxy()
const token = useCookie('token')
const toast = useToast()

const workflow = ref<any>(null)
const user = ref<any>(null)
const loading = ref(true)
const error = ref('')
const showPreview = ref(false)

const coverUrl = computed(() => {
  const u = workflow.value?.cover_url
  if (!u) return ''
  if (u.startsWith('http')) return u
  const serverBase = config.public.apiBase.replace(/\/api\/v1$/, '')
  return serverBase + '/' + u.replace(/^\//, '')
})

const likeLoading = ref(false)
const starLoading = ref(false)
const deleting = ref(false)

const comments = ref<any[]>([])
const totalComments = ref(0)
const commentPage = ref(1)
const newComment = ref('')
const commentSubmitting = ref(false)
const loadingComments = ref(false)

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

async function toggleLike() {
  if (!token.value) { navigateTo(`/login?redirect=/workflows/${workflow.value.id}`); return }
  likeLoading.value = true
  try {
    if (workflow.value.is_liked) {
      await api.unlikeWorkflow(workflow.value.id)
      workflow.value.is_liked = false
      workflow.value.like_count--
    } else {
      await api.likeWorkflow(workflow.value.id)
      workflow.value.is_liked = true
      workflow.value.like_count++
    }
  } catch { /* ignore */ }
  finally { likeLoading.value = false }
}

async function toggleStar() {
  if (!token.value) { navigateTo(`/login?redirect=/workflows/${workflow.value.id}`); return }
  starLoading.value = true
  try {
    if (workflow.value.is_starred) {
      await api.unstarWorkflow(workflow.value.id)
      workflow.value.is_starred = false
      workflow.value.star_count--
    } else {
      await api.starWorkflow(workflow.value.id)
      workflow.value.is_starred = true
      workflow.value.star_count++
    }
  } catch { /* ignore */ }
  finally { starLoading.value = false }
}

async function deleteWorkflow() {
  if (!confirm(t('workflows.deleteConfirm'))) return
  deleting.value = true
  try {
    const res = await api.deleteWorkflow(workflow.value.id)
    if (res.code === 0) {
      navigateTo('/workflows')
    }
  } catch { /* ignore */ }
  finally { deleting.value = false }
}

async function fetchComments(reset = false) {
  if (reset) { commentPage.value = 1; comments.value = [] }
  loadingComments.value = true
  try {
    const res = await api.getComments(workflow.value.id, commentPage.value)
    if (res.code === 0) {
      if (reset) {
        comments.value = res.data.list || []
      } else {
        comments.value.push(...(res.data.list || []))
      }
      totalComments.value = res.data.total || 0
    }
  } catch { toast.error(t('errors.loadFailed')) }
  finally { loadingComments.value = false }
}

async function submitComment() {
  if (!newComment.value.trim()) return
  commentSubmitting.value = true
  try {
    const res = await api.createComment(workflow.value.id, newComment.value.trim())
    if (res.code === 0) {
      newComment.value = ''
      commentPage.value = 1
      await fetchComments(true)
      workflow.value.comment_count++
    }
  } catch { toast.error(t('errors.loadFailed')) }
  finally { commentSubmitting.value = false }
}

async function deleteComment(commentId: number) {
  try {
    await api.deleteComment(workflow.value.id, commentId)
    comments.value = comments.value.filter(c => c.id !== commentId)
    totalComments.value--
    workflow.value.comment_count--
  } catch { toast.error(t('errors.loadFailed')) }
}

function loadMoreComments() {
  commentPage.value++
  fetchComments()
}

async function fetchUser() {
  if (!token.value) return
  try {
    const res = await api.me()
    if (res.code === 0) user.value = res.data
  } catch { /* ignore */ }
}

onMounted(async () => {
  try {
    const id = Number(route.params.id)
    const res = await api.getWorkflow(id)
    if (res.code === 0) {
      workflow.value = res.data
    } else {
      error.value = 'error'
      toast.error(res.message || t('errors.notFound'), res.code)
    }
  } catch (e: any) {
    error.value = 'error'
    toast.error(e.message || t('errors.loadFailed'))
  } finally {
    loading.value = false
  }
  await fetchUser()
  if (workflow.value) {
    await fetchComments(true)
  }
})
</script>
