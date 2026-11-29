<script setup lang="ts">
import { SUPPORT } from '~/shared/constants/practice'

const { t } = useI18n()
const localePath = useLocalePath()
const { backToTopics } = usePractice()
const { isAuthenticated, dialogMode, giftCredits, analysesLeft, openAuth, openBuy } = useAuth()
const features = useFeatures()
const route = useRoute()
const supportOpen = ref(false)

const home = computed(() => localePath('/'))

/** Логотип и «Тренировка» уводят к выбору тем: с других страниц — переходом, на практике — сбросом. */
async function goHome() {
  backToTopics()
  if (route.path !== home.value) await navigateTo(home.value)
}

function close() {
  supportOpen.value = false
}

useEventListener(import.meta.client ? window : null, 'keydown', (e: KeyboardEvent) => {
  if (e.key === 'Escape') close()
})
</script>

<template>
  <header class="topbar">
    <button :aria-label="t('nav.home')" class="brand" type="button" @click="goHome">
      <span class="brand-mark"><span /></span>
      <span>{{ t('nav.brand') }}</span>
    </button>

    <div class="topbar-actions">
      <LanguagePicker />

      <template v-if="features.auth">
        <div v-if="isAuthenticated" class="auth-nav auth-nav--in">
          <button
            :aria-label="t('credits.badge', { count: analysesLeft })"
            :title="t('credits.hint')"
            class="credits-badge"
            type="button"
            @click="openBuy('badge')"
          >
            <span aria-hidden="true" class="credits-badge-dot" />
            <span aria-hidden="true" class="credits-badge-label">
              {{ t('credits.badge', { count: analysesLeft }) }}
            </span>
            <span aria-hidden="true" class="credits-badge-count">{{ analysesLeft }}</span>
          </button>
          <nav :aria-label="t('nav.menu')" class="app-nav">
            <NuxtLink
              :to="home"
              active-class=""
              class="app-nav-item"
              exact-active-class="app-nav-item--active"
              @click.prevent="goHome"
            >
              {{ t('nav.practice') }}
            </NuxtLink>
            <NuxtLink :to="localePath('/history')" class="app-nav-item" active-class="app-nav-item--active">
              {{ t('nav.progress') }}
            </NuxtLink>
            <NuxtLink :to="localePath('/tasks')" class="app-nav-item" active-class="app-nav-item--active">
              {{ t('nav.tasks') }}
            </NuxtLink>
            <NuxtLink :to="localePath('/rating')" class="app-nav-item" active-class="app-nav-item--active">
              {{ t('nav.rating') }}
            </NuxtLink>
            <NuxtLink :to="localePath('/profile')" class="app-nav-item" active-class="app-nav-item--active">
              {{ t('nav.profile') }}
            </NuxtLink>
          </nav>
        </div>
        <div v-else class="auth-nav">
          <button
            class="auth-nav-button auth-nav-button--register"
            type="button"
            @click="openAuth('register')"
          >
            {{ t('auth.register') }}
          </button>
          <button class="auth-nav-button auth-nav-button--login" type="button" @click="openAuth('login')">
            {{ t('auth.login') }}
          </button>
        </div>
      </template>

      <button v-if="features.support" class="support-button" type="button" @click="supportOpen = true">
        {{ t('nav.support') }}
      </button>
    </div>
  </header>

  <AuthDialog v-if="features.auth && dialogMode" />
  <CreditsGiftDialog v-if="features.auth && giftCredits !== null" />

  <Teleport to="body">
    <div v-if="supportOpen" class="support-overlay" @click.self="close">
      <div class="support-dialog" role="dialog" aria-modal="true">
        <button :aria-label="t('support.close')" class="support-close" type="button" @click="close" />
        <img :alt="t('support.portraitAlt')" class="support-portrait" src="/support-portrait.png" />
        <h2>{{ t('support.title') }}</h2>
        <p>{{ t('support.text') }}</p>
        <a class="support-link" :href="SUPPORT.payUrl" rel="noreferrer" target="_blank">
          {{ t('support.cta') }}
        </a>
        <div class="support-dialog-footer">
          {{ t('support.madeBy') }}
          <a class="support-inline-link" :href="SUPPORT.authorUrl" rel="noreferrer" target="_blank">
            {{ SUPPORT.authorHandle }}
          </a>
        </div>
      </div>
    </div>
  </Teleport>
</template>
