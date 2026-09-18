<template>
  <div class="relative isolate min-h-[calc(100svh-4rem)] overflow-hidden bg-default">
    <div class="pointer-events-none absolute inset-0 -z-10 opacity-[0.09]">
      <div class="absolute left-1/2 top-1/2 size-[34rem] -translate-x-1/2 -translate-y-1/2 rounded-full border-[5rem] border-primary/30 blur-2xl" />
    </div>

    <main class="mx-auto flex min-h-[calc(100svh-4rem)] max-w-6xl items-center justify-center px-4 py-10 sm:px-6 lg:px-8">
      <section class="w-full max-w-lg">
        <div class="mb-6 flex justify-center">
          <NuxtLink to="/" class="flex items-center gap-3" aria-label="WorkflowX">
            <span class="grid size-11 place-items-center rounded-2xl bg-primary text-white shadow-xl shadow-primary/20">
              <UIcon name="i-lucide-workflow" class="size-6" />
            </span>
            <span class="text-xl font-semibold tracking-tight">Workflow<span class="text-primary">X</span></span>
          </NuxtLink>
        </div>

        <UCard class="rounded-[2rem] shadow-2xl shadow-black/5 ring-1 ring-default" :ui="{ body: 'p-6 sm:p-10' }">
          <div class="mx-auto mb-6 grid size-16 place-items-center rounded-3xl bg-primary/10 text-primary ring-8 ring-primary/5">
            <UIcon name="i-lucide-mail-check" class="size-8" />
          </div>
          <div class="mb-8 text-center">
            <h1 class="text-3xl font-semibold tracking-tight text-highlighted">{{ t('auth.verifyTitle') }}</h1>
            <p class="mt-3 text-sm leading-6 text-muted">{{ t('auth.verifyDesc') }}</p>
          </div>

          <UAlert v-if="email" color="primary" variant="soft" icon="i-lucide-send" :title="maskedEmail" class="mb-6" />

          <form class="space-y-5" @submit.prevent="handleVerify">
            <UFormField v-if="!email" :label="t('auth.email')" required>
              <UInput v-model="emailInput" type="email" required size="xl" icon="i-lucide-mail" class="w-full" :placeholder="t('auth.email')" />
            </UFormField>

            <UFormField :label="t('auth.verifyCode')" required>
              <UInput
                v-model="code"
                type="text"
                required
                maxlength="6"
                placeholder="000000"
                size="xl"
                class="w-full"
                :ui="{ base: 'text-center text-2xl font-semibold tracking-[0.45em] tabular-nums' }"
              />
            </UFormField>

            <UButton type="submit" size="xl" :disabled="verifying || code.length < 6" :loading="verifying" class="w-full justify-center">
              {{ verifying ? t('auth.verifying') : t('auth.verify') }}
            </UButton>
          </form>

          <div class="mt-7 space-y-3 border-t border-default pt-6 text-center">
            <p class="text-sm text-muted">
              {{ t('auth.noCode') }}
              <UButton color="primary" variant="link" class="p-0 font-medium" @click="handleResend">{{ t('auth.resend') }}</UButton>
            </p>
            <p class="text-xs text-dimmed">{{ t('auth.wrongEmail') }}</p>
          </div>
        </UCard>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { useLocale } from '~/composables/useLocale'

const { t } = useLocale()
const route = useRoute()
const api = useAPI()
const toast = useAppToast()

const code = ref('')
const error = ref('')
const verifying = ref(false)
const emailInput = ref('')

const email = computed(() => {
  const param = (route.query.code as string) || ''
  try {
    return param ? atob(param) : ''
  } catch {
    return ''
  }
})

const maskedEmail = computed(() => {
  const e = email.value || emailInput.value
  if (!e) return t('auth.email')
  const at = e.indexOf('@')
  if (at <= 1) return e
  return e[0] + '***' + e.slice(at - 1)
})

async function handleVerify() {
  if (code.value.length < 6) return
  error.value = ''
  verifying.value = true

  const targetEmail = email.value || emailInput.value
  try {
    const res = await api.verifyEmail(targetEmail, code.value)
    if (res.code === 0) {
      toast.success(t('auth.verifySuccess'))
      navigateTo('/login')
    } else {
      toast.error(res.message || t('errors.verifyFailed'), res.code)
    }
  } catch (e: any) {
    toast.error(e.message || t('errors.networkError'))
  } finally {
    verifying.value = false
  }
}

async function handleResend() {
  const targetEmail = email.value || emailInput.value
  try {
    await api.resendCode(targetEmail, 'register')
  } catch {
    toast.error(t('errors.resendFailed'))
  }
}
</script>
