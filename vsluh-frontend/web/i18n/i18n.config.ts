/** Формы множественного числа через Intl: «1 попытка, 3 попытки, 5 попыток». */
function pluralFor(locale: string) {
  const rules = new Intl.PluralRules(locale)
  const order: Intl.LDMLPluralRule[] = ['one', 'few', 'many']
  return (choice: number, choicesLength: number) => {
    if (choicesLength === 2) return rules.select(choice) === 'one' ? 0 : 1
    const index = order.indexOf(rules.select(choice))
    return index === -1 ? choicesLength - 1 : Math.min(index, choicesLength - 1)
  }
}

export default defineI18nConfig(() => ({
  pluralRules: {
    ru: pluralFor('ru'),
    pl: pluralFor('pl'),
  },
}))
