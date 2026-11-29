<script setup lang="ts">
import type { TaskPlan } from '~/shared/api/tasks'
import { exerciseById, formatChange, formatValue, problemText } from '~/shared/lib/exercises'
import { track } from '~/shared/lib/analytics'

/** Что разбор поменял в заданиях: прогресс по активным и новые упражнения. */
const props = defineProps<{ plan: TaskPlan }>()
const { t, locale } = useI18n()
const localePath = useLocalePath()

const progress = computed(() =>
  props.plan.progress.map((p) => ({ ...p, title: problemText(p.problem, locale.value)?.title ?? p.problem })),
)
const created = computed(() =>
  props.plan.created.flatMap((task) => {
    const exercise = exerciseById(task.exerciseId, locale.value)
    return exercise ? [{ task, exercise, problem: problemText(task.problem, locale.value)?.title ?? '' }] : []
  }),
)

onMounted(() =>
  track('analysis_tasks_shown', { created: props.plan.created.length, progress: props.plan.progress.length }),
)
</script>

<template>
  <div v-if="progress.length || created.length" class="analysis-tasks">
    <span class="analysis-summary-label">{{ t('tasks.kickerCard') }}</span>

    <ul v-if="progress.length" class="analysis-tasks-progress">
      <li v-for="p in progress" :key="p.taskId">
        <span>{{ p.title }}</span>
        <span class="analysis-tasks-values">
          {{ formatValue(p.problem, p.baseline, locale) }} →
          <b>{{ formatValue(p.problem, p.value, locale) }}</b>
        </span>
        <strong :class="p.met ? 'is-met' : p.changePct >= 0 ? 'is-better' : 'is-worse'">
          {{ p.met ? t('tasks.met') : formatChange(p.problem, p.changePct) }}
        </strong>
      </li>
    </ul>

    <div v-for="item in created" :key="item.task.id" class="analysis-tasks-new">
      <small
        >{{ item.task.source === 'escalation' ? t('tasks.newEscalated') : t('tasks.newTask') }} ·
        {{ item.problem }}</small
      >
      <strong>{{ item.exercise.title }}</strong>
      <p>{{ item.exercise.summary }}</p>
    </div>

    <NuxtLink class="analysis-history-link" :to="localePath('/tasks')" @click="track('analysis_tasks_open')">
      {{ t('tasks.openAll') }}
    </NuxtLink>
  </div>
</template>
