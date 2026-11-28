<script setup lang="ts">
const props = defineProps<{ until: number }>()
const emit = defineEmits<{ close: [] }>()
const { t, locale } = useI18n()

const date = computed(() =>
  new Intl.DateTimeFormat(locale.value, { day: '2-digit', month: '2-digit', year: 'numeric' }).format(props.until),
)

useEventListener(import.meta.client ? window : null, 'keydown', (e: KeyboardEvent) => {
  if (e.key === 'Escape') emit('close')
})
</script>

<template>
  <Teleport to="body">
    <div class="locked-overlay" @click.self="emit('close')">
      <div aria-labelledby="locked-title" aria-modal="true" class="locked-dialog" role="dialog">
        <button :aria-label="t('auth.close')" class="locked-close" type="button" @click="emit('close')" />
        <p class="account-kicker">{{ t('plans.locked.kicker') }}</p>
        <h2 id="locked-title">{{ t('plans.locked.title') }}</h2>
        <p>{{ t('plans.locked.text', { date }) }}</p>
        <button class="account-primary locked-ok" type="button" @click="emit('close')">
          {{ t('plans.locked.ok') }}
        </button>
      </div>
    </div>
  </Teleport>
</template>
