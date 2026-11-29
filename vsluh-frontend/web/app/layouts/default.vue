<script setup lang="ts">
const { t } = useI18n()
const localePath = useLocalePath()
</script>

<template>
  <main class="app-shell">
    <div class="ambient ambient--one" />
    <div class="ambient ambient--two" />

    <TopBar />
    <MicBanner />

    <slot />

    <footer class="footer">
      <span>{{ t('footer') }}</span>
      <NuxtLink class="footer-link" :to="localePath('/reviews')">{{ t('reviews.footerLink') }}</NuxtLink>
    </footer>

    <SupportWidget />
  </main>
</template>
