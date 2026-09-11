<template>
  <div class="max-w-md mx-auto mt-20">
    <h1 class="text-2xl font-bold text-center mb-2">{{ t('auth.verifyTitle') }}</h1>
    <p class="text-sm text-gray-400 text-center mb-8">{{ t('auth.verifyDesc') }}</p>

    <form @submit.prevent="handleVerify" class="space-y-4">
      <div v-if="!email">
        <label class="block text-sm text-gray-400 mb-1">{{ t('auth.email') }}</label>
        <input
          v-model="emailInput"
          type="email"
          required
          class="w-full px-4 py-3 rounded-xl bg-gray-900 border border-gray-800 text-white placeholder-gray-500 focus:outline-none focus:border-purple-600 transition-colors"
          :placeholder="t('auth.email')"
        />
      </div>

      <div>
        <label class="block text-sm text-gray-400 mb-1">{{ t('auth.verifyCode') }}</label>
        <input
          v-model="code"
          type="text"
          required
          maxlength="6"
          placeholder="000000"
          class="w-full px-4 py-3 rounded-xl bg-gray-900 border border-gray-800 text-white placeholder-gray-500 focus:outline-none focus:border-purple-600 transition-colors text-center text-2xl tracking-[0.5em]"
        />
      </div>

      <button
        type="submit"
        :disabled="verifying || code.length < 6"
        class="w-full py-3 rounded-xl bg-purple-600 text-white hover:bg-purple-500 disabled:opacity-50 transition-colors flex items-center justify-center gap-2"
      >
        <span v-if="verifying" class="inline-block w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></span>
        {{ verifying ? t('auth.verifying') : t('auth.verify') }}
      </button>
    </form>

    <div class="mt-6 text-center space-y-3">
      <p class="text-sm text-gray-500">
        {{ t('auth.noCode') }}
        <button @click="handleResend" class="text-purple-400 hover:text-purple-300">{{ t('auth.resend') }}</button>
      </p>
      <p class="text-xs text-gray-600">
        {{ t('auth.wrongEmail') }}
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useLocale } from '~/composables/useLocale'

const { t } = useLocale()
const route = useRoute()
const api = useAPI()
const toast = useToast()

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
