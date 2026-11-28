import { LOCALE_COOKIE } from '~/shared/lib/locale'

/**
 * Язык задаёт адрес страницы, а первый визит уводит на свою версию ранний
 * скрипт в <head> (nuxt.config.ts). Здесь только запоминаем явный выбор
 * в переключателе, чтобы следующий визит на «/» открылся на нём же.
 */
export default defineNuxtPlugin((nuxtApp) => {
  const i18n = nuxtApp.$i18n
  const cookie = useCookie<string | null>(LOCALE_COOKIE, {
    maxAge: 60 * 60 * 24 * 365,
    sameSite: 'lax',
    secure: location.protocol === 'https:',
  })
  watch(i18n.locale, (code) => (cookie.value = code))
})
