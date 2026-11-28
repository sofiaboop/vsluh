import type { PaymentMethod } from '~/shared/api/auth'

export interface PlanPrice {
  amount: number
  currency: string
}

/**
 * Тариф «Базовая» из макета. Цена в рублях — из Figma, остальные подогнаны
 * под привычные ценники рынка языка интерфейса (а не под курс).
 */
export const BASIC_PLAN = {
  id: 'basic',
  dailyChecks: 5,
  prices: {
    ru: { amount: 200, currency: 'RUB' },
    en: { amount: 2.99, currency: 'USD' },
    ar: { amount: 2.99, currency: 'USD' },
    de: { amount: 2.99, currency: 'EUR' },
    fr: { amount: 2.99, currency: 'EUR' },
    it: { amount: 2.99, currency: 'EUR' },
    es: { amount: 2.99, currency: 'EUR' },
    pt: { amount: 12.9, currency: 'BRL' },
    pl: { amount: 9.99, currency: 'PLN' },
    tr: { amount: 79.99, currency: 'TRY' },
  } as Record<string, PlanPrice>,
} as const

/** Свой способ оплаты первым: рублёвая карта — в русском интерфейсе, иностранная — в остальных. */
export function paymentMethodsFor(locale: string): PaymentMethod[] {
  return locale === 'ru'
    ? ['card_ru', 'telegram_stars', 'card_foreign']
    : ['card_foreign', 'telegram_stars', 'card_ru']
}

export function planPrice(locale: string): PlanPrice {
  return BASIC_PLAN.prices[locale] ?? BASIC_PLAN.prices.en!
}

export function formatPrice(locale: string): string {
  const price = planPrice(locale)
  return new Intl.NumberFormat(locale, {
    style: 'currency',
    currency: price.currency,
    minimumFractionDigits: Number.isInteger(price.amount) ? 0 : 2,
    maximumFractionDigits: 2,
  }).format(price.amount)
}
