import { initAnalytics, setAnalyticsLang, track } from '~/shared/lib/analytics'

export default defineNuxtPlugin((nuxtApp) => {
  initAnalytics(useRuntimeConfig().public.apiUrl)
  const i18n = nuxtApp.$i18n
  setAnalyticsLang(i18n.locale.value)
  watch(i18n.locale, setAnalyticsLang)

  const router = useRouter()
  const view = () => track('page_view', { title: document.title.slice(0, 120) })
  nuxtApp.hook('app:mounted', view)
  router.afterEach((to, from) => {
    if (to.path !== from.path && from.matched.length) setTimeout(view, 0)
  })
})
