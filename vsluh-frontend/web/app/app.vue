<script setup lang="ts">
const { t, locale } = useI18n()
const head = useLocaleHead()
const { siteUrl } = useRuntimeConfig().public

// Приложение одно на язык — его адрес это главная языка, а не текущая страница.
const home = computed(() => `${siteUrl}${locale.value === 'ru' ? '' : `/${locale.value}`}`)

// Разметка собрана только из видимого на главной текста и на языке страницы.
const jsonLd = computed(() =>
  JSON.stringify({
    '@context': 'https://schema.org',
    '@type': 'WebApplication',
    name: t('nav.brand'),
    url: home.value,
    description: t('meta.description'),
    inLanguage: locale.value,
    applicationCategory: 'EducationalApplication',
    operatingSystem: 'Web',
    offers: { '@type': 'Offer', price: '0', priceCurrency: 'RUB' },
  }),
)

// Язык страницы и hreflang — код без региона, как в адресе и в карте сайта (`es`, а не `es-ES`).
// Регион остаётся только в og:locale (`es_ES`): там он обязателен.
const htmlAttrs = computed(() => ({ ...head.value.htmlAttrs, lang: locale.value }))
const links = computed(() =>
  (head.value.link ?? []).filter(
    (link) => !('hreflang' in link) || link.hreflang === 'x-default' || !link.hreflang.includes('-'),
  ),
)

useHead(() => ({
  htmlAttrs: htmlAttrs.value,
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
  link: links.value,
  script: [{ type: 'application/ld+json', innerHTML: jsonLd.value }],
}))
</script>

<template>
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>
