<script setup lang="ts">
const { t, locale, locales } = useI18n()
const head = useLocaleHead()
const { siteUrl } = useRuntimeConfig().public

const canonical = computed(
  () => head.value.link?.find((link) => link.rel === 'canonical')?.href ?? siteUrl,
)
const language = computed(
  () => locales.value.find((item) => item.code === locale.value)?.language ?? locale.value,
)

// Разметка собрана только из видимого на главной текста и на языке страницы.
const jsonLd = computed(() =>
  JSON.stringify({
    '@context': 'https://schema.org',
    '@type': 'WebApplication',
    name: t('nav.brand'),
    url: canonical.value,
    description: t('meta.description'),
    inLanguage: language.value,
    applicationCategory: 'EducationalApplication',
    operatingSystem: 'Web',
    offers: { '@type': 'Offer', price: '0', priceCurrency: 'RUB' },
  }),
)

useHead(() => ({
  htmlAttrs: head.value.htmlAttrs,
  title: t('meta.title'),
  meta: [
    { name: 'description', content: t('meta.description') },
    { property: 'og:title', content: t('meta.title') },
    { property: 'og:description', content: t('meta.ogDescription') },
    { property: 'og:site_name', content: t('nav.brand') },
    { property: 'og:image', content: `${siteUrl}/og.png` },
    { property: 'og:image:width', content: '1200' },
    { property: 'og:image:height', content: '630' },
    { property: 'og:image:alt', content: t('meta.title') },
    { name: 'twitter:title', content: t('meta.title') },
    { name: 'twitter:description', content: t('meta.ogDescription') },
    { name: 'twitter:image', content: `${siteUrl}/og.png` },
    ...(head.value.meta ?? []),
  ],
  link: head.value.link,
  script: [{ type: 'application/ld+json', innerHTML: jsonLd.value }],
}))
</script>

<template>
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>
