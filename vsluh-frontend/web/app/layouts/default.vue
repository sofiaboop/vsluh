<script setup lang="ts">
const { t } = useI18n()
const localePath = useLocalePath()
</script>

<template>
  <main class="app-shell">
    <div class="ambient ambient--one" />
    <div class="ambient ambient--two" />

    <TopBar />
    <EmailBanner />
    <MicBanner />

    <slot />

    <footer class="footer">
      <span class="footer-group">
        <span>{{ t('footer') }}</span>
        <NuxtLink class="footer-link" :to="localePath('/exercises')">{{
          t('footerLinks.exercises')
        }}</NuxtLink>
        <NuxtLink class="footer-link" :to="localePath('/topics')">{{ t('footerLinks.topics') }}</NuxtLink>
        <NuxtLink class="footer-link" :to="localePath('/rating')">{{ t('footerLinks.rating') }}</NuxtLink>
        <NuxtLink class="footer-link" :to="localePath('/reviews')">{{ t('reviews.footerLink') }}</NuxtLink>
      </span>
    </footer>

    <SupportWidget />
  </main>
</template>
