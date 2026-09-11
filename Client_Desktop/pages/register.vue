<template>
  <div class="max-w-md mx-auto mt-20">
    <h1 class="text-2xl font-bold text-center mb-8">{{ t('auth.register') }}</h1>

    <form ref="formRef" @submit.prevent="handleRegister" class="space-y-4">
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

      <div v-if="altchaEnabled" style="color-scheme: dark">
        <altcha-widget
          style="	--altcha-border-radius: 6px; --altcha-border-width: 0; --altcha-checkbox-border-width: 1.5px; --altcha-color-base: light-dark(oklch(95.099% 0.00637 255.746), oklch(32.438% 0.02298 264.201)); --altcha-color-base-content: light-dark (oklch(32.438% 0.02298 264.201), oklch(95.099% 0.00637 255.746)
	); --altcha-input-background-color: light-dark(oklch(100% 0.00011 271.152),oklch(25.197% 0.00003 271.152));"
          auto="off"
          display="standard"
          :configuration="altchaConfiguration"
          :language="locale === 'zh' ? 'zh-cn' : 'en'"
          ref="altchaRef"
          type="checkbox"
          workers="4"
        ></altcha-widget>
      </div>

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
import 'altcha'
import 'altcha/i18n/en'
import 'altcha/i18n/zh-cn'
import { useLocale } from '~/composables/useLocale'
import type { WidgetAttributes } from 'altcha/types'
import type { DefineComponent } from 'vue'


declare module 'vue' {
  interface GlobalComponents {
    'altcha-widget': DefineComponent<WidgetAttributes>
  }
}

const { t, locale } = useLocale()
const api = useAPI()
const toast = useToast()
const config = useRuntimeConfig()
const username = ref('')
const email = ref('')
const password = ref('')
const loading = ref(false)
const altchaEnabled = ref(false)
const altchaRef = ref<any>(null)
const formRef = ref<HTMLFormElement | null>(null)

const altchaChallengeUrl = computed(() => `${config.public.apiBase}/auth/altcha-challenge`)
const altchaConfiguration = computed(() => JSON.stringify({
  hideLogo: true,
  validationMessage: t('auth.altchaValidation'),
}))

async function initAltcha() {
  let enabled = false
  try {
    const res = await api.getAltchaEnabled()
    enabled = (res.code === 0 && res.data?.enabled)
  } catch { /* ignore */ }
  if (!enabled) return

  await customElements.whenDefined('altcha-widget')
  altchaEnabled.value = true
  await nextTick()
  altchaRef.value?.setAttribute('challenge', altchaChallengeUrl.value)
}

async function handleRegister() {
  loading.value = true
  try {
    let altchaPayload = ''
    if (altchaEnabled.value && formRef.value) {
      const input = formRef.value.querySelector<HTMLInputElement>('input[name="altcha"]')
      altchaPayload = input?.value || ''
    }
    const res = await api.register(username.value, email.value, password.value, altchaPayload)
    if (res.code === 0) {
      toast.success(t('auth.registerSuccess'))
      navigateTo(`/verify?code=${btoa(email.value)}`)
    } else {
      toast.error(res.message || t('errors.registerFailed'), res.code)
    }
  } catch (e: any) {
    toast.error(e.message || t('errors.networkError'))
  } finally {
    loading.value = false
  }
}

onMounted(initAltcha)
</script>
