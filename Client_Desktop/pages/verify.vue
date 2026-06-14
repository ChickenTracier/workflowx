<template>
  <div class="max-w-md mx-auto mt-20">
    <h1 class="text-2xl font-bold text-center mb-2">Verify Email</h1>
    <p class="text-sm text-gray-400 text-center mb-8">
      A 6-digit code was sent to <span class="text-white">{{ maskedEmail }}</span>
    </p>

    <form @submit.prevent="handleVerify" class="space-y-4">
      <div v-if="!email">
        <label class="block text-sm text-gray-400 mb-1">Email</label>
        <input
          v-model="emailInput"
          type="email"
          required
          class="w-full px-4 py-3 rounded-xl bg-gray-900 border border-gray-800 text-white placeholder-gray-500 focus:outline-none focus:border-purple-600 transition-colors"
          placeholder="Enter your email"
        />
      </div>

      <div>
        <label class="block text-sm text-gray-400 mb-1">Verification Code</label>
        <input
          v-model="code"
          type="text"
          required
          maxlength="6"
          placeholder="000000"
          class="w-full px-4 py-3 rounded-xl bg-gray-900 border border-gray-800 text-white placeholder-gray-500 focus:outline-none focus:border-purple-600 transition-colors text-center text-2xl tracking-[0.5em]"
        />
      </div>

      <p v-if="error" class="text-red-400 text-sm">{{ error }}</p>

      <button
        type="submit"
        :disabled="verifying || code.length < 6"
        class="w-full py-3 rounded-xl bg-purple-600 text-white hover:bg-purple-500 disabled:opacity-50 transition-colors flex items-center justify-center gap-2"
      >
        <span v-if="verifying" class="inline-block w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></span>
        {{ verifying ? 'Verifying...' : 'Verify' }}
      </button>
    </form>

    <div class="mt-6 text-center space-y-3">
      <p class="text-sm text-gray-500">
        Didn't receive the code?
        <button @click="handleResend" class="text-purple-400 hover:text-purple-300">Resend</button>
      </p>
      <p class="text-xs text-gray-600">
        Wrong email? <NuxtLink to="/register" class="text-purple-400 hover:text-purple-300">Register again</NuxtLink>
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
const route = useRoute()
const api = useAPI()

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
  if (!e) return 'your email'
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
      navigateTo('/login')
    } else {
      error.value = res.message || 'Verification failed'
    }
  } catch (e: any) {
    error.value = e.message || 'Network error'
  } finally {
    verifying.value = false
  }
}

async function handleResend() {
  const targetEmail = email.value || emailInput.value
  try {
    await api.resendCode(targetEmail, 'register')
  } catch {
    error.value = 'Failed to resend code'
  }
}
</script>
