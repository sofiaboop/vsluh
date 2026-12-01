import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { defineNuxtConfig } from 'nuxt/config'

// Библиотека упражнений — общий файл с бэкендом: правила назначения живут в одном месте.
const repoRoot = fileURLToPath(new URL('../..', import.meta.url))
const exerciseLibrary = fileURLToPath(
  new URL('../../vsluh-backend/lambdas-go/common/exercises/library.json', import.meta.url),
)

const siteUrl = process.env.NUXT_PUBLIC_SITE_URL || 'https://vsluh.club'

const LOCALES = [
  { code: 'ru', language: 'ru-RU', name: 'Русский', file: 'ru.json' },
  { code: 'en', language: 'en-US', name: 'English', file: 'en.json' },
  { code: 'es', language: 'es-ES', name: 'Español', file: 'es.json' },
  { code: 'pt', language: 'pt-BR', name: 'Português', file: 'pt.json' },
  { code: 'fr', language: 'fr-FR', name: 'Français', file: 'fr.json' },
  { code: 'de', language: 'de-DE', name: 'Deutsch', file: 'de.json' },
  { code: 'it', language: 'it-IT', name: 'Italiano', file: 'it.json' },
  { code: 'pl', language: 'pl-PL', name: 'Polski', file: 'pl.json' },
  { code: 'tr', language: 'tr-TR', name: 'Türkçe', file: 'tr.json' },
  { code: 'ar', language: 'ar-SA', name: 'العربية', dir: 'rtl' as const, file: 'ar.json' },
]
const DEFAULT_LOCALE = 'ru'
const library = JSON.parse(readFileSync(exerciseLibrary, 'utf8')) as { exercises: { id: string }[] }
const TOPICS = ['personal', 'people', 'work', 'life', 'opinions', 'stories', 'fantasy', 'unexpected']
// Публичные страницы библиотеки и тем: каждую пререндерим на всех языках.
const CONTENT_PAGES = [
  '/exercises',
  ...library.exercises.map((e) => `/exercises/${e.id}`),
  '/topics',
  ...TOPICS.map((id) => `/topics/${id}`),
]
const PAGES = [
  '/',
  '/history',
  '/profile',
  '/subscription',
  '/stats',
  '/reviews',
  '/rating',
  '/tasks',
  '/confirm',
  ...CONTENT_PAGES,
]
const localizedRoutes = LOCALES.flatMap(({ code }) =>
  PAGES.map((page) => {
    if (code === DEFAULT_LOCALE) return page
    return page === '/' ? `/${code}` : `/${code}${page}`
  }),
)

/**
 * Язык живёт в адресе (`/`, `/en`, `/de`…), поэтому каждая страница пререндерится
 * на своём языке. Первый визит на русский адрес с чужим языком браузера уводим
 * на свою версию ещё до отрисовки: так язык не перещёлкивается на глазах.
 * Явный выбор в переключателе лежит в cookie и побеждает язык браузера.
 * Поисковых ботов не уводим — им нужен ровно тот адрес, который они спросили.
 */
const localeRedirect = `(function(){try{var L=${JSON.stringify(LOCALES.map((l) => l.code))},D='${DEFAULT_LOCALE}',p=location.pathname,m=p.match(/^\\/([a-z]{2})(?=\\/|$)/);if(m&&L.indexOf(m[1])>0||/^\\/stats(\\/|$)/.test(p))return;if(/bot|crawl|spider|slurp|lighthouse|preview|facebookexternalhit|vkshare|whatsapp/i.test(navigator.userAgent))return;var c=(document.cookie.match(/(?:^|; )vsluh_locale=([a-z]{2})/)||[])[1],t=c&&L.indexOf(c)>=0?c:'';if(!t){var n=navigator.languages||[navigator.language||''];for(var i=0;i<n.length&&!t;i++){var k=String(n[i]).toLowerCase().split('-')[0];if(L.indexOf(k)>=0)t=k}t=t||'en'}if(t!==D)location.replace('/'+t+(p==='/'?'':p)+location.search+location.hash)}catch(e){}})()`

export default defineNuxtConfig({
  compatibilityDate: '2025-01-01',

  // devtools доустанавливает зависимости в рантайме и ломает npm ci
  devtools: { enabled: false },

  modules: ['@nuxtjs/tailwindcss', '@vueuse/nuxt', '@nuxtjs/google-fonts', '@nuxtjs/i18n'],

  // вложенности в CSS нет, а модуль тянет для неё отдельный пакет и ругается
  postcss: { plugins: { 'tailwindcss/nesting': false } },

  devServer: { host: '127.0.0.1', port: 3000 },

  alias: { '#exercise-library': exerciseLibrary },
  vite: { server: { fs: { allow: [repoRoot] } } },

  i18n: {
    baseUrl: siteUrl,
    defaultLocale: DEFAULT_LOCALE,
    strategy: 'prefix_except_default',
    locales: LOCALES,
    // Язык берётся из адреса; ранний редирект — скрипт localeRedirect в <head>
    detectBrowserLanguage: false,
    vueI18n: './i18n.config.ts',
  },

  components: [
    { path: '~/components', pathPrefix: false },
    { path: '~/widgets', pathPrefix: false },
    { path: '~/features', pathPrefix: false, pattern: '**/ui/**/*.vue' },
    { path: '~/entities', pathPrefix: false, pattern: '**/ui/**/*.vue' },
  ],

  // Набор начертаний — ровно как в макете
  googleFonts: {
    families: { Manrope: [400, 500, 600, 700] },
    display: 'swap',
    preload: true,
  },

  css: ['~/assets/css/tailwind.css', '~/assets/css/account.css', '~/assets/css/learning.css'],

  runtimeConfig: {
    // Индексируемые страницы для карты сайта; личные экраны закрыты noindex и сюда не входят.
    sitemapPages: ['/', '/reviews', '/rating', ...CONTENT_PAGES],
    public: {
      siteUrl,
      apiUrl: process.env.NUXT_PUBLIC_API_URL || '',
      botName: process.env.NUXT_PUBLIC_BOT_NAME || '',
      // вход обкатывается на dev раньше, чем включается на проде
      featureAuth: process.env.NUXT_PUBLIC_FEATURE_AUTH === 'true',
      // разбор речи тратит кредиты, поэтому включается вместе с входом
      featureAnalysis: process.env.NUXT_PUBLIC_FEATURE_ANALYSIS === 'true',
      appVersion: process.env.NUXT_PUBLIC_APP_VERSION || 'local',
    },
  },

  app: {
    head: {
      charset: 'utf-8',
      viewport: 'width=device-width, initial-scale=1',
      meta: [
        { name: 'theme-color', content: '#f3f6fa' },
        { property: 'og:type', content: 'website' },
        { name: 'twitter:card', content: 'summary_large_image' },
      ],
      link: [{ rel: 'icon', href: '/favicon.svg', type: 'image/svg+xml' }],
      script: [{ innerHTML: localeRedirect, tagPriority: 'critical' }],
    },
  },

  nitro: {
    preset: 'static',
    prerender: { crawlLinks: true, routes: [...localizedRoutes, '/sitemap.xml'] },
  },

  typescript: { strict: true, typeCheck: false },
})
