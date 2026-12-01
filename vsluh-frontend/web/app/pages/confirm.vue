<script setup lang="ts">
import { ApiError } from '~/shared/api/apiInstance'
import { confirmEmail, resendConfirmation } from '~/shared/api/auth'
import { track } from '~/shared/lib/analytics'

const { t, locale } = useI18n()
const route = useRoute()
const localePath = useLocalePath()
const { user, isAuthenticated, sessionRestoring, openAuth, setUser, refreshUser } = useAuth()

useSeoMeta({ title: () => t('verify.metaTitle'), robots: 'noindex, nofollow' })

type ConfirmState = 'pending' | 'done' | 'expired' | 'invalid' | 'error'
const state = ref<ConfirmState>('pending')
const email = ref('')
const resend = ref<'idle' | 'pending' | 'sent' | 'recent' | 'failed'>('idle')

async function run() {
  const token = String(route.query.token ?? '')
  // A JWT is three base64url parts; a broken link never needs a network round trip.
  if (!/^[\w-]+\.[\w-]+\.[\w-]+$/.test(token)) {
    state.value = 'invalid'
    track('verify_link_failed', { status: 0 })
    return
  }
  state.value = 'pending'
  try {
    email.value = (await confirmEmail(token)).email
    state.value = 'done'
    track('verify_link_done')
    if (user.value?.email === email.value) {
      setUser({ ...user.value, emailVerified: true, confirmEmail: false, verifyDeadline: 0 })
      void refreshUser()
    }
  } catch (error) {
    const status = error instanceof ApiError ? error.status : 0
    state.value = status === 410 ? 'expired' : status === 422 ? 'invalid' : 'error'
    track('verify_link_failed', { status })
  }
}

async function sendAgain() {
  if (resend.value === 'pending') return
  resend.value = 'pending'
  try {
    const result = await resendConfirmation(locale.value)
    setUser(result.user)
    resend.value = result.sent ? 'sent' : result.user.emailVerified ? 'idle' : 'failed'
    if (result.user.emailVerified) state.value = 'done'
  } catch (error) {
    resend.value = error instanceof ApiError && error.status === 429 ? 'recent' : 'failed'
  }
}

onMounted(run)
</script>

<template>
  <div class="screen screen--account screen--confirm">
    <section class="thanks-card" :aria-busy="state === 'pending'">
      <span aria-hidden="true" class="thanks-check" :class="{ 'thanks-check--wait': state !== 'done' }" />
      <p class="account-kicker">{{ t('verify.kicker') }}</p>

      <template v-if="state === 'pending'">
        <h1 class="account-title thanks-title">{{ t('verify.pendingTitle') }}</h1>
      </template>

      <template v-else-if="state === 'done'">
        <h1 class="account-title thanks-title">{{ t('verify.doneTitle') }}</h1>
        <p class="thanks-text">{{ t('verify.doneText', { email }) }}</p>
        <NuxtLink :to="localePath('/')" class="account-primary">{{ t('verify.toPractice') }}</NuxtLink>
      </template>

      <template v-else>
        <h1 class="account-title thanks-title">{{ t(`verify.${state}Title`) }}</h1>
        <p class="thanks-text">{{ t(`verify.${state}Text`) }}</p>

        <button v-if="state === 'error'" type="button" class="account-primary" @click="run">
          {{ t('verify.retry') }}
        </button>
        <template v-else-if="isAuthenticated && user && !user.emailVerified">
          <button
            type="button"
            class="account-primary"
            :disabled="resend === 'pending' || resend === 'sent'"
            @click="sendAgain"
          >
            {{ t('verify.resend') }}
          </button>
          <p v-if="resend === 'sent'" class="confirm-note" role="status">
            {{ t('verify.sent', { email: user.email }) }}
          </p>
          <p v-else-if="resend === 'recent'" class="confirm-note" role="status">{{ t('verify.recent') }}</p>
          <p v-else-if="resend === 'failed'" class="confirm-note" role="status">{{ t('verify.failed') }}</p>
        </template>
        <button
          v-else-if="!isAuthenticated && !sessionRestoring"
          type="button"
          class="account-primary"
          @click="openAuth('login')"
        >
          {{ t('verify.login') }}
        </button>
        <NuxtLink :to="localePath('/')" class="account-secondary">{{ t('verify.toPractice') }}</NuxtLink>
      </template>
    </section>
  </div>
</template>
