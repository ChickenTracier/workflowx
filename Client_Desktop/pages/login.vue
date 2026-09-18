<template>
  <div class="relative isolate min-h-[calc(100svh-4rem)] overflow-hidden bg-default">
    <div class="pointer-events-none absolute inset-0 -z-10 bg-[radial-gradient(circle_at_12%_18%,var(--ui-primary)_0,transparent_26%),radial-gradient(circle_at_88%_82%,var(--ui-primary)_0,transparent_22%)] opacity-[0.08]" />

    <main class="mx-auto grid min-h-[calc(100svh-4rem)] max-w-6xl items-center gap-8 px-4 py-10 sm:px-6 lg:grid-cols-[1.05fr_0.95fr] lg:px-8">
      <section class="relative hidden min-h-[34rem] overflow-hidden rounded-[2rem] border border-default bg-elevated p-10 lg:flex lg:flex-col lg:justify-between">
        <div class="absolute -right-24 -top-24 size-72 rounded-full bg-primary/15 blur-3xl" />
        <div class="relative flex items-center gap-3">
          <span class="grid size-11 place-items-center rounded-2xl bg-primary text-white shadow-xl shadow-primary/20">
            <UIcon name="i-lucide-workflow" class="size-6" />
          </span>
          <span class="text-xl font-semibold tracking-tight">Workflow<span class="text-primary">X</span></span>
        </div>

        <div class="relative mx-auto grid w-full max-w-sm grid-cols-3 items-center gap-5">
          <div class="space-y-5">
            <div class="h-20 rounded-2xl border border-default bg-default p-3 shadow-sm">
              <div class="mb-3 size-7 rounded-lg bg-primary/15" />
              <div class="h-1.5 w-10 rounded-full bg-primary/30" />
            </div>
            <div class="h-24 rounded-2xl border border-default bg-default p-3 shadow-sm">
              <UIcon name="i-lucide-image" class="size-7 text-primary" />
            </div>
          </div>
          <div class="relative col-span-2 rounded-3xl border border-primary/20 bg-default p-5 shadow-2xl shadow-primary/10">
            <div class="mb-7 flex items-center justify-between">
              <div class="flex gap-1.5"><span class="size-2 rounded-full bg-primary" /><span class="size-2 rounded-full bg-primary/40" /></div>
              <UIcon name="i-lucide-sparkles" class="size-5 text-primary" />
            </div>
            <div class="space-y-3">
              <div class="h-2 w-3/4 rounded-full bg-primary/25" />
              <div class="h-2 w-full rounded-full bg-muted" />
              <div class="h-2 w-2/3 rounded-full bg-muted" />
            </div>
            <div class="mt-8 grid grid-cols-3 gap-2">
              <div class="h-14 rounded-xl bg-primary/10" />
              <div class="h-14 rounded-xl bg-primary/20" />
              <div class="h-14 rounded-xl bg-primary/10" />
            </div>
          </div>
        </div>

        <div class="relative flex items-center gap-2 text-sm text-muted">
          <UIcon name="i-lucide-shield-check" class="size-4 text-primary" />
          <span>{{ t('auth.altchaValidation') }}</span>
        </div>
      </section>

      <section class="mx-auto w-full max-w-md">
        <div class="mb-7 flex items-center gap-3 lg:hidden">
          <span class="grid size-10 place-items-center rounded-xl bg-primary text-white shadow-lg shadow-primary/20"><UIcon name="i-lucide-workflow" class="size-5" /></span>
          <span class="text-lg font-semibold tracking-tight">Workflow<span class="text-primary">X</span></span>
        </div>

        <UCard class="rounded-[1.75rem] shadow-xl shadow-black/5 ring-1 ring-default" :ui="{ body: 'p-6 sm:p-8' }">
          <div class="mb-8">
            <div class="mb-4 grid size-12 place-items-center rounded-2xl bg-primary/10 text-primary">
              <UIcon name="i-lucide-log-in" class="size-6" />
            </div>
            <h1 class="text-3xl font-semibold tracking-tight text-highlighted">{{ t('auth.login') }}</h1>
          </div>

          <form ref="formRef" class="space-y-5" @submit.prevent="handleLogin">
            <UFormField :label="t('auth.username')" required>
              <UInput v-model="username" type="text" required size="xl" icon="i-lucide-user" class="w-full" :placeholder="t('auth.username')" />
            </UFormField>

            <UFormField :label="t('auth.password')" required>
              <UInput v-model="password" type="password" required size="xl" icon="i-lucide-lock-keyhole" class="w-full" :placeholder="t('auth.password')" />
            </UFormField>

            <div v-if="altchaEnabled" class="overflow-hidden rounded-xl border border-default bg-muted/30 p-1 [color-scheme:light] dark:[color-scheme:dark]">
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

            <UButton type="submit" size="xl" :disabled="loading" :loading="loading" class="w-full justify-center">
              {{ loading ? t('auth.login') + '...' : t('auth.login') }}
            </UButton>
          </form>

          <p class="mt-7 text-center text-sm text-muted">
            {{ t('auth.noAccount') }}
            <NuxtLink to="/register" class="font-medium text-primary hover:underline">{{ t('auth.register') }}</NuxtLink>
          </p>
        </UCard>
      </section>
    </main>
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
const route = useRoute()
const api = useAPI()
const toast = useAppToast()
const config = useRuntimeConfig()
const username = ref('')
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
  altchaRef.value?.configure({ theme: 'business' })
  altchaRef.value?.setAttribute('challenge', altchaChallengeUrl.value)
}

async function handleLogin() {
  loading.value = true
  try {
    let altchaPayload = ''
    if (altchaEnabled.value && formRef.value) {
      const input = formRef.value.querySelector<HTMLInputElement>('input[name="altcha"]')
      altchaPayload = input?.value || ''
    }
    const res = await api.login(username.value, password.value, altchaPayload)
    if (res.code === 0) {
      const tokenCookie = useCookie('token', { maxAge: 86400 })
      tokenCookie.value = res.data.access_token
      const redirect = route.query.redirect as string
      navigateTo(redirect || '/')
    } else {
      toast.error(res.message || t('errors.loginFailed'), res.code)
    }
  } catch (e: any) {
    toast.error(e.message || t('errors.networkError'))
  } finally {
    loading.value = false
  }
}

onMounted(initAltcha)
</script>
