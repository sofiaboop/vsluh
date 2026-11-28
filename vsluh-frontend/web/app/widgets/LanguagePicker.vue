<script setup lang="ts">
import { LOCALE_COOKIE } from '~/shared/lib/locale'
import { track } from '~/shared/lib/analytics'

const { locale, locales, t } = useI18n()
const switchLocalePath = useSwitchLocalePath()
const cookie = useCookie<string | null>(LOCALE_COOKIE, { maxAge: 60 * 60 * 24 * 365, sameSite: 'lax' })

const root = ref<HTMLElement | null>(null)
const open = ref(false)
const current = computed(() => locales.value.find((item) => item.code === locale.value))

/** Язык живёт в адресе: переключение — это переход на ту же страницу другого языка. */
async function choose(code: string) {
  open.value = false
  if (code === locale.value) return
  cookie.value = code
  track('language_change', { from: locale.value, to: code })
  await navigateTo(switchLocalePath(code as typeof locale.value))
}

onClickOutside(root, () => (open.value = false))
useEventListener(window, 'keydown', (e: KeyboardEvent) => {
  if (e.key === 'Escape') open.value = false
})
</script>

<template>
  <div ref="root" class="lang">
    <button
      type="button"
      class="lang-button"
      :aria-label="t('language.switch')"
      :aria-expanded="open"
      @click="open = !open"
    >
      <span class="lang-globe" aria-hidden="true" />
      <span class="lang-code">{{ current?.code.toUpperCase() }}</span>
    </button>

    <ul v-if="open" class="lang-menu" role="listbox">
      <li v-for="item in locales" :key="item.code">
        <button
          type="button"
          class="lang-option"
          :class="{ 'lang-option--active': item.code === locale }"
          role="option"
          :aria-selected="item.code === locale"
          @click="choose(item.code)"
        >
          {{ item.name }}
        </button>
      </li>
    </ul>
  </div>
</template>
