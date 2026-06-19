<template>
  <div class="max-w-md mx-auto mt-20">
    <h1 class="text-2xl font-bold text-center mb-8">{{ t('auth.register') }}</h1>

    <form @submit.prevent="handleRegister" class="space-y-4">
      <div>
        <label class="block text-sm text-gray-400 mb-1">{{ t('auth.username') }}</label>
        <input
          v-model="username"
          type="text"
          required
          minlength="3"
          maxlength="64"
          class="w-full px-4 py-3 rounded-xl bg-gray-900 border border-gray-800 text-white placeholder-gray-500 focus:outline-none focus:border-purple-600 transition-colors"
          :placeholder="t('auth.username')"
        />
      </div>

      <div>
        <label class="block text-sm text-gray-400 mb-1">{{ t('auth.email') }}</label>
        <input
          v-model="email"
          type="email"
          required
          class="w-full px-4 py-3 rounded-xl bg-gray-900 border border-gray-800 text-white placeholder-gray-500 focus:outline-none focus:border-purple-600 transition-colors"
          :placeholder="t('auth.email')"
        />
      </div>

      <div>
        <label class="block text-sm text-gray-400 mb-1">{{ t('auth.password') }}</label>
        <input
          v-model="password"
          type="password"
          required
          minlength="6"
          class="w-full px-4 py-3 rounded-xl bg-gray-900 border border-gray-800 text-white placeholder-gray-500 focus:outline-none focus:border-purple-600 transition-colors"
          :placeholder="t('auth.password')"
        />
      </div>

      <p v-if="error" class="text-red-400 text-sm">{{ error }}</p>

      <button
        type="submit"
        :disabled="loading"
        class="w-full py-3 rounded-xl bg-purple-600 text-white hover:bg-purple-500 disabled:opacity-50 transition-colors flex items-center justify-center gap-2"
      >
        <span v-if="loading" class="inline-block w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></span>
        {{ loading ? t('auth.register') + '...' : t('auth.register') }}
      </button>
    </form>

    <p class="text-center mt-6 text-sm text-gray-500">
      {{ t('auth.hasAccount') }}
      <NuxtLink to="/login" class="text-purple-400 hover:text-purple-300">{{ t('auth.login') }}</NuxtLink>
    </p>
  </div>
</template>

<script setup lang="ts">
const { t } = useLocale()
const api = useAPI()
const username = ref('')
const email = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function handleRegister() {
  error.value = ''
  loading.value = true

  try {
    const res = await api.register(username.value, email.value, password.value)
    if (res.code === 0) {
      navigateTo(`/verify?code=${btoa(email.value)}`)
    } else {
      error.value = res.message || t('errors.registerFailed')
    }
  } catch (e: any) {
    error.value = e.message || t('errors.networkError')
  } finally {
    loading.value = false
  }
}
</script>
