import { LOCALE_COOKIE, pickLocale } from '~/shared/lib/locale'

/**
 * Язык выбирается в браузере, а не при сборке: страница пререндерится один раз
 * на русском, и встроенное определение модуля запекало в неё язык сборщика.
 * Переключаемся только после гидрации — иначе Vue ругается на расхождение
 * серверной разметки с клиентской.
 */
export default defineNuxtPlugin((nuxtApp) => {
  const i18n = nuxtApp.$i18n
  const cookie = useCookie<string | null>(LOCALE_COOKIE, {
    maxAge: 60 * 60 * 24 * 365,
    sameSite: 'lax',
    secure: location.protocol === 'https:',
  })

  nuxtApp.hook('app:mounted', async () => {
    const available = i18n.availableLocales as string[]
    const target = pickLocale(cookie.value, navigator.languages ?? [navigator.language], available)
    if (target !== i18n.locale.value) {
      await i18n.setLocale(target as typeof i18n.locale.value)
    }

    // Явный выбор в переключателе запоминаем; автоопределение — тоже, чтобы
    // следующий визит не мигал языком по умолчанию.
    cookie.value = i18n.locale.value
    watch(i18n.locale, (code) => (cookie.value = code))
  })
})
