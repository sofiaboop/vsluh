<script setup lang="ts">
import { TOPIC_IDS, type TopicId } from '~/shared/constants/practice'

/** Вопрос, на который отвечали: в спонтанном режиме это вопрос, в глубоком — слово-тема. */
const props = defineProps<{ mode: string; topicId: string; label: string; heading?: boolean }>()
const { t } = useI18n()

const kicker = computed(() => {
  const kind = t(props.mode === 'deep' ? 'analysis.themeLabel' : 'analysis.questionLabel')
  const known = (TOPIC_IDS as readonly string[]).includes(props.topicId)
  return known ? `${kind} · ${t(`categories.${props.topicId as TopicId}`)}` : kind
})
</script>

<template>
  <div class="check-question">
    <span class="check-question-kicker">{{ kicker }}</span>
    <component :is="heading ? 'h2' : 'p'" class="check-question-text">
      {{ label || t('history.noTopic') }}
    </component>
  </div>
</template>
