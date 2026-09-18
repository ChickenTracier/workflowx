<template>
  <div class="relative isolate min-h-[calc(100svh-4rem)] overflow-hidden bg-default">
    <div class="pointer-events-none absolute inset-0 -z-10 bg-[radial-gradient(circle_at_88%_16%,var(--ui-primary)_0,transparent_24%),radial-gradient(circle_at_8%_88%,var(--ui-primary)_0,transparent_20%)] opacity-[0.08]" />

    <main class="mx-auto grid min-h-[calc(100svh-4rem)] max-w-6xl items-center gap-8 px-4 py-10 sm:px-6 lg:grid-cols-[0.95fr_1.05fr] lg:px-8">
      <section class="mx-auto w-full max-w-md lg:order-2">
        <div class="mb-7 flex items-center gap-3 lg:hidden">
          <span class="grid size-10 place-items-center rounded-xl bg-primary text-white shadow-lg shadow-primary/20"><UIcon name="i-lucide-workflow" class="size-5" /></span>
          <span class="text-lg font-semibold tracking-tight">Workflow<span class="text-primary">X</span></span>
        </div>

        <UCard class="rounded-[1.75rem] shadow-xl shadow-black/5 ring-1 ring-default" :ui="{ body: 'p-6 sm:p-8' }">
          <div class="mb-8">
            <div class="mb-4 grid size-12 place-items-center rounded-2xl bg-primary/10 text-primary">
              <UIcon name="i-lucide-user-plus" class="size-6" />
            </div>
            <h1 class="text-3xl font-semibold tracking-tight text-highlighted">{{ t('auth.register') }}</h1>
          </div>

          <form ref="formRef" class="space-y-5" @submit.prevent="handleRegister">
            <UFormField :label="t('auth.username')" required>
              <UInput v-model="username" type="text" required minlength="3" maxlength="64" size="xl" icon="i-lucide-user" class="w-full" :placeholder="t('auth.username')" />
            </UFormField>

            <UFormField :label="t('auth.email')" required>
              <UInput v-model="email" type="email" required size="xl" icon="i-lucide-mail" class="w-full" :placeholder="t('auth.email')" />
            </UFormField>

            <UFormField :label="t('auth.password')" required>
              <UInput v-model="password" type="password" required minlength="6" size="xl" icon="i-lucide-lock-keyhole" class="w-full" :placeholder="t('auth.password')" />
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
              {{ loading ? t('auth.register') + '...' : t('auth.register') }}
            </UButton>
          </form>

          <p class="mt-7 text-center text-sm text-muted">
            {{ t('auth.hasAccount') }}
            <NuxtLink to="/login" class="font-medium text-primary hover:underline">{{ t('auth.login') }}</NuxtLink>
          </p>
        </UCard>
      </section>

      <section class="relative hidden min-h-[38rem] overflow-hidden rounded-[2rem] border border-default bg-elevated p-10 lg:flex lg:flex-col lg:justify-between">
        <div class="absolute -left-24 bottom-10 size-72 rounded-full bg-primary/15 blur-3xl" />
        <div class="relative flex items-center gap-3">
          <span class="grid size-11 place-items-center rounded-2xl bg-primary text-white shadow-xl shadow-primary/20">
            <UIcon name="i-lucide-workflow" class="size-6" />
          </span>
          <span class="text-xl font-semibold tracking-tight">Workflow<span class="text-primary">X</span></span>
        </div>

        <div class="relative mx-auto w-full max-w-sm">
          <div class="absolute -left-8 top-14 grid size-16 place-items-center rounded-2xl border border-default bg-default shadow-lg">
            <UIcon name="i-lucide-box" class="size-7 text-primary" />
          </div>
          <div class="absolute -right-6 bottom-12 grid size-16 place-items-center rounded-2xl border border-default bg-default shadow-lg">
            <UIcon name="i-lucide-share-2" class="size-7 text-primary" />
          </div>
          <div class="mx-auto w-64 rounded-[2rem] border border-primary/20 bg-default p-4 shadow-2xl shadow-primary/10">
            <div class="aspect-[4/3] rounded-2xl bg-gradient-to-br from-primary/10 via-primary/25 to-primary/5 p-5">
              <div class="grid h-full place-items-center rounded-xl border border-primary/20 bg-default/60 backdrop-blur">
                <UIcon name="i-lucide-git-branch" class="size-12 text-primary" />
              </div>
            </div>
            <div class="mt-5 space-y-3 px-1 pb-2">
              <div class="h-2 w-3/4 rounded-full bg-primary/30" />
              <div class="h-2 w-1/2 rounded-full bg-muted" />
            </div>
          </div>
        </div>

        <div class="relative flex items-center gap-2 text-sm text-muted">
          <UIcon name="i-lucide-shield-check" class="size-4 text-primary" />
          <span>{{ t('auth.altchaValidation') }}</span>
        </div>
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
const api = useAPI()
const toast = useAppToast()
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
