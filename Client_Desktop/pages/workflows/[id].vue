<template>
  <div class="pb-8">
    <!-- Loading -->
    <div v-if="loading" class="grid min-h-[50vh] place-items-center">
      <UIcon name="i-lucide-loader-circle" class="size-8 animate-spin text-primary" />
    </div>

    <!-- Error -->
    <div v-else-if="error" class="grid min-h-[50vh] place-items-center">
      <UButton to="/" :label="t('workflows.back')" icon="i-lucide-arrow-left" color="neutral" variant="soft" />
    </div>

    <!-- Content -->
    <template v-else-if="workflow">
      <UButton to="/workflows" :label="t('workflows.back')" icon="i-lucide-arrow-left" color="neutral" variant="ghost" class="mb-5 -ml-2" />

      <div class="grid grid-cols-1 gap-6 lg:grid-cols-[minmax(0,2fr)_minmax(18rem,1fr)] lg:gap-8">
        <!-- Left: Cover + Info -->
        <div class="min-w-0 space-y-4 sm:space-y-6">
          <!-- Cover -->
          <div v-if="workflow.cover_url" class="group relative aspect-video overflow-hidden rounded-2xl border border-default bg-muted shadow-sm">
            <!-- Normal mode: cover image + hover overlay -->
            <template v-if="!showPreview">
              <img :src="coverUrl" :alt="workflow.title" class="h-full w-full object-cover" />
              <UButton
                v-if="workflow.workflow_json"
                @click="showPreview = true"
                :label="t('workflows.previewGraph')"
                icon="i-lucide-maximize-2"
                class="absolute top-3 left-3 shadow-lg sm:opacity-0 sm:transition-opacity sm:group-hover:opacity-100 sm:group-focus-within:opacity-100"
              />
            </template>

            <!-- Preview mode -->
            <WorkflowPreview
              v-if="showPreview"
              :workflow-json="workflow.workflow_json"
              :workflow-id="workflow.id"
              :model-refs="workflow.model_refs"
              @close="showPreview = false"
            />
          </div>

          <!-- Workflow JSON File -->
          <UCard v-if="workflow.workflow_json">
            <div class="flex items-center justify-between gap-4">
              <div class="min-w-0">
                <h2 class="font-semibold text-highlighted">{{ t('workflows.json') }}</h2>
                <div class="mt-2 flex items-center gap-2 text-xs text-muted">
                  <UBadge color="neutral" variant="soft">.json</UBadge>
                  <span>{{ (workflow.workflow_json.length / 1024).toFixed(1) }} KB</span>
                </div>
              </div>
              <UButton
                @click="downloadJson"
                :label="t('workflows.download')"
                icon="i-lucide-download"
                size="sm"
                class="shrink-0"
              />
            </div>
          </UCard>
        </div>

        <!-- Right: Meta -->
        <aside class="space-y-5 lg:sticky lg:top-24 lg:self-start">
          <UCard>
            <UBadge v-if="workflow.category" color="primary" variant="subtle">{{ workflow.category }}</UBadge>
            <h1 class="mt-3 break-words text-2xl font-semibold tracking-tight text-highlighted sm:text-3xl">{{ workflow.title }}</h1>
            <UButton
              v-if="user && workflow.user?.id === user.id"
              @click="deleteWorkflow"
              :disabled="deleting"
              :loading="deleting"
              :label="deleting ? t('workflows.deleting') : t('workflows.remove')"
              icon="i-lucide-trash-2"
              color="error"
              variant="soft"
              size="sm"
              class="mt-4"
            />

            <p class="mt-5 whitespace-pre-wrap border-t border-default pt-5 text-sm leading-relaxed text-muted">
              {{ workflow.description || t('models.noDesc') }}
            </p>

            <!-- Author -->
            <div v-if="workflow.user" class="mt-5 flex items-center gap-3 border-t border-default pt-5">
              <UAvatar :text="workflow.user.username?.charAt(0).toUpperCase()" :alt="workflow.user.username" size="md" />
              <div class="min-w-0">
                <p class="truncate text-sm font-medium text-highlighted">{{ workflow.user.username }}</p>
                <p class="text-xs text-muted">{{ workflow.created_at?.slice(0, 10) }}</p>
              </div>
            </div>
          </UCard>

          <!-- Stats -->
          <UCard>
            <div class="grid grid-cols-2 gap-2">
              <UButton
                @click="toggleLike"
                :disabled="likeLoading"
                :loading="likeLoading"
                :color="workflow.is_liked ? 'error' : 'neutral'"
                :variant="workflow.is_liked ? 'soft' : 'outline'"
                icon="i-lucide-heart"
                class="justify-start"
              >
                <span class="font-bold">{{ workflow.like_count || 0 }}</span>
                <span>{{ t('workflows.likes') }}</span>
              </UButton>
              <UButton
                @click="toggleStar"
                :disabled="starLoading"
                :loading="starLoading"
                :color="workflow.is_starred ? 'warning' : 'neutral'"
                :variant="workflow.is_starred ? 'soft' : 'outline'"
                icon="i-lucide-star"
                class="justify-start"
              >
                <span class="font-bold">{{ workflow.star_count || 0 }}</span>
                <span>{{ t('workflows.favorites') }}</span>
              </UButton>
              <div class="flex items-center gap-2 rounded-md px-3 py-2 text-sm text-muted">
                <UIcon name="i-lucide-eye" class="size-4" />
                <span class="font-bold">{{ workflow.view_count || 0 }}</span>
                <span>{{ t('workflows.views') }}</span>
              </div>
              <div class="flex items-center gap-2 rounded-md px-3 py-2 text-sm text-muted">
                <UIcon name="i-lucide-message-circle" class="size-4" />
                <span class="font-bold">{{ workflow.comment_count || 0 }}</span>
                <span>{{ t('workflows.comments') }}</span>
              </div>
            </div>
          </UCard>

          <!-- Model Refs -->
          <UCard v-if="workflow.model_refs && workflow.model_refs.length > 0">
            <template #header>
              <div class="flex items-center justify-between gap-3">
                <h2 class="font-semibold text-highlighted">{{ t('workflows.models') }}</h2>
                <UBadge color="neutral" variant="soft">{{ workflow.model_refs.length }}</UBadge>
              </div>
            </template>
            <div class="grid gap-2">
              <div
                v-for="ref in workflow.model_refs"
                :key="ref.id"
                class="flex items-center justify-between rounded-xl bg-elevated p-3 ring ring-default"
              >
                <NuxtLink
                  v-if="ref.civitai_model_id"
                  :to="`/models/${ref.civitai_model_id}`"
                  class="flex min-w-0 flex-1 items-center gap-3 transition-opacity hover:opacity-75"
                >
                  <img
                    v-if="ref.preview_url"
                    :src="imageProxy.proxyUrl(ref.preview_url)"
                    :alt="ref.model_name"
                    class="size-10 shrink-0 rounded-lg bg-muted object-cover"
                  />
                  <div class="min-w-0">
                    <p class="truncate text-sm font-medium text-highlighted">{{ ref.model_name }}</p>
                    <p class="mt-1 text-xs text-muted">
                      <span class="mr-1 text-primary">{{ ref.model_type }}</span>
                      {{ t('workflows.node') }}: {{ ref.node_id }}
                    </p>
                  </div>
                </NuxtLink>
                <div v-else class="flex min-w-0 flex-1 items-center gap-3">
                  <UAvatar text="M" size="md" />
                  <div class="min-w-0">
                    <p class="truncate text-sm font-medium text-highlighted">{{ ref.model_name }}</p>
                    <p class="mt-1 text-xs text-muted">
                      <span class="mr-1 text-primary">{{ ref.model_type }}</span>
                      {{ t('workflows.node') }}: {{ ref.node_id }}
                    </p>
                  </div>
                </div>
              </div>
            </div>
          </UCard>

          <!-- Tags -->
          <div v-if="workflow.tags" class="flex flex-wrap gap-1.5">
            <UBadge
              v-for="(tag, i) in workflow.tags.split(',').filter(Boolean)"
              :key="i"
              color="neutral"
              variant="soft"
            >
              {{ tag.trim() }}
            </UBadge>
          </div>
        </aside>
      </div>

      <!-- Comments -->
      <UCard class="mt-8 sm:mt-10">
        <template #header>
          <div class="flex items-center justify-between gap-3">
            <h2 class="font-semibold text-highlighted">{{ t('workflows.comments') }}</h2>
            <UBadge color="neutral" variant="soft">{{ totalComments }}</UBadge>
          </div>
        </template>

        <!-- New Comment -->
        <div v-if="token" class="mb-6">
          <UTextarea
            v-model="newComment"
            :rows="2"
            :placeholder="t('workflows.writeComment')"
            class="w-full"
          />
          <UButton
            @click="submitComment"
            :disabled="!newComment.trim() || commentSubmitting"
            :loading="commentSubmitting"
            :label="t('workflows.post')"
            icon="i-lucide-send"
            size="sm"
            class="mt-2"
          />
        </div>
        <UButton
          v-else
          :to="`/login?redirect=/workflows/${workflow?.id}`"
          :label="t('workflows.loginToComment')"
          icon="i-lucide-log-in"
          color="neutral"
          variant="soft"
          class="mb-6"
        />

        <!-- Comment List -->
        <div v-if="comments.length > 0" class="divide-y divide-default">
          <article v-for="c in comments" :key="c.id" class="py-4 first:pt-0 last:pb-0">
            <div class="mb-2 flex min-w-0 items-center gap-2">
              <UAvatar :text="c.user?.username?.charAt(0).toUpperCase()" :alt="c.user?.username" size="xs" />
              <span class="truncate text-sm font-medium text-highlighted">{{ c.user?.username }}</span>
              <span class="shrink-0 text-xs text-muted">{{ c.created_at?.slice(0, 10) }}</span>
              <UButton
                v-if="token && user && c.user?.id === user.id"
                @click="deleteComment(c.id)"
                :label="t('workflows.delete')"
                color="error"
                variant="ghost"
                size="xs"
                class="ml-auto shrink-0"
              />
            </div>
            <p class="whitespace-pre-wrap break-words text-sm text-default">{{ c.content }}</p>
          </article>
        </div>
        <div v-else-if="!loadingComments" class="py-6 text-center text-sm text-muted">{{ t('workflows.noComments') }}</div>

        <div v-if="comments.length < totalComments" class="mt-4 text-center">
          <UButton @click="loadMoreComments" :label="t('workflows.loadMore')" color="neutral" variant="soft" />
        </div>
      </UCard>
    </template>
  </div>
</template>

<script setup lang="ts">
import { useLocale } from '~/composables/useLocale'

const { t } = useLocale()
const route = useRoute()
const config = useRuntimeConfig()
const api = useAPI()
const imageProxy = useImageProxy()
const token = useCookie('token')
const toast = useAppToast()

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
