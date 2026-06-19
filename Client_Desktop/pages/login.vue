<template>
  <div class="max-w-md mx-auto mt-20">
    <h1 class="text-2xl font-bold text-center mb-8">{{ t('auth.login') }}</h1>

    <form @submit.prevent="handleLogin" class="space-y-4">
      <div>
        <label class="block text-sm text-gray-400 mb-1">{{ t('auth.username') }}</label>
        <input
          v-model="username"
          type="text"
          required
          class="w-full px-4 py-3 rounded-xl bg-gray-900 border border-gray-800 text-white placeholder-gray-500 focus:outline-none focus:border-purple-600 transition-colors"
          :placeholder="t('auth.username')"
        />
      </div>

      <div>
        <label class="block text-sm text-gray-400 mb-1">{{ t('auth.password') }}</label>
        <input
          v-model="password"
          type="password"
          required
          class="w-full px-4 py-3 rounded-xl bg-gray-900 border border-gray-800 text-white placeholder-gray-500 focus:outline-none focus:border-purple-600 transition-colors"
          :placeholder="t('auth.password')"
        />
      </div>

      <p v-if="error" class="text-red-400 text-sm">{{ error }}</p>

      <button
        type="submit"
        :disabled="loading"
        class="w-full py-3 rounded-xl bg-purple-600 text-white hover:bg-purple-500 disabled:opacity-50 transition-colors"
      >
        {{ loading ? t('auth.login') + '...' : t('auth.login') }}
      </button>
    </form>

    <p class="text-center mt-6 text-sm text-gray-500">
      {{ t('auth.noAccount') }}
      <NuxtLink to="/register" class="text-purple-400 hover:text-purple-300">{{ t('auth.register') }}</NuxtLink>
    </p>
  </div>
</template>

<script setup lang="ts">
const { t } = useLocale()
const route = useRoute()
const api = useAPI()
const username = ref('')
const password = ref('')
const error = ref('')
const loading = ref(false)

async function handleLogin() {
  error.value = ''
  loading.value = true

  try {
    const res = await api.login(username.value, password.value)
    if (res.code === 0) {
      const tokenCookie = useCookie('token', { maxAge: 86400 })
      tokenCookie.value = res.data.access_token
      const redirect = route.query.redirect as string
      navigateTo(redirect || '/')
    } else {
      error.value = res.message || t('errors.loginFailed')
    }
  } catch (e: any) {
    error.value = e.message || t('errors.networkError')
  } finally {
    loading.value = false
  }
}
</script>
