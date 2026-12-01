<script setup lang="ts">
import { track } from '~/shared/lib/analytics'

/** Баннер «Подтверди почту» под шапкой, как в эталоне: без кнопок, ссылка — в письме. */
const { t } = useI18n()
const route = useRoute()
const { user } = useAuth()

const visible = computed(
  () => Boolean(user.value?.confirmEmail) && !/\/(stats|confirm)(\/|$)/.test(route.path),
)

let shown = false
watch(visible, (value) => {
  if (!value || shown) return
  shown = true
  track('verify_banner_show')
})
</script>

<template>
  <div v-if="visible" class="email-confirmation-banner" role="status">
    <span aria-hidden="true">!</span>
    <p>{{ t('verify.banner') }}</p>
  </div>
</template>
