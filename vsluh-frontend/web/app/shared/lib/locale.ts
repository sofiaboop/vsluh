/** Cookie с выбранным языком: переживает перезагрузку и следующий визит. */
export const LOCALE_COOKIE = 'vsluh_locale'

/** Язык для браузеров, чей язык мы не переводили. */
export const FOREIGN_FALLBACK_LOCALE = 'en'

/**
 * Выбирает язык интерфейса: сначала явный выбор из cookie, затем первый
 * знакомый язык браузера (`de-AT` → `de`), иначе английский.
 */
export function pickLocale(saved: string | null | undefined, browser: readonly string[], available: readonly string[]): string {
  if (saved && available.includes(saved)) return saved

  for (const tag of browser) {
    const code = tag.toLowerCase().split('-')[0]
    if (code && available.includes(code)) return code
  }

  return available.includes(FOREIGN_FALLBACK_LOCALE) ? FOREIGN_FALLBACK_LOCALE : (available[0] ?? '')
}
