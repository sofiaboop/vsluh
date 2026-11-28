import { initAnalytics, setAnalyticsLang, track } from '~/shared/lib/analytics'

export default defineNuxtPlugin((nuxtApp) => {
  initAnalytics(useRuntimeConfig().public.apiUrl)
  const i18n = nuxtApp.$i18n
  setAnalyticsLang(i18n.locale.value)
  watch(i18n.locale, setAnalyticsLang)

  // Метки рекламы берём сейчас: при гидрации Nuxt на время прячет query из адреса.
  const landing = new URLSearchParams(location.search)
  const campaign: Record<string, string> = {}
  for (const key of ['utm_source', 'utm_medium', 'utm_campaign', 'ref']) {
    const value = landing.get(key)?.trim()
    if (value) campaign[key] = value.slice(0, 100)
  }

  const router = useRouter()
  const view = () => track('page_view', { title: document.title.slice(0, 120) })
  nuxtApp.hook('app:mounted', () => track('page_view', { title: document.title.slice(0, 120), ...campaign }))
  router.afterEach((to, from) => {
    if (to.path !== from.path && from.matched.length) setTimeout(view, 0)
  })
})
