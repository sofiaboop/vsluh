<script setup lang="ts">
import { addTaskSet, closeTask, type Task } from '~/shared/api/tasks'
import {
  exerciseById,
  formatChange,
  formatValue,
  improvementPct,
  problemRule,
  problemText,
} from '~/shared/lib/exercises'
import { track } from '~/shared/lib/analytics'

/** Карточка задания «Работа над ошибками»: ошибка, упражнение, подходы и срок. */
const props = defineProps<{ task: Task; now: number }>()
const emit = defineEmits<{ update: [task: Task]; run: [task: Task] }>()

const { t, locale } = useI18n()
const localePath = useLocalePath()
const busy = ref(false)
const failed = ref(false)

const exercise = computed(() => exerciseById(props.task.exerciseId, locale.value))
const problem = computed(() => problemText(props.task.problem, locale.value))
const rule = computed(() => problemRule(props.task.problem))
const active = computed(() => props.task.status === 'active')
const overdue = computed(() => active.value && props.now >= props.task.dueAt)
const complete = computed(() => props.task.setsDone >= props.task.setsTotal)

/** Последний замер по ошибке из разборов — его сравниваем с базой. */
const latest = computed(() => props.task.measurements.at(-1)?.value ?? null)
const change = computed(() =>
  latest.value === null || !props.task.hasBaseline
    ? null
    : improvementPct(props.task.problem, props.task.baseline, latest.value),
)

const due = computed(() =>
  new Intl.DateTimeFormat(locale.value, { day: 'numeric', month: 'long' }).format(
    new Date(props.task.dueAt * 1000),
  ),
)
const closed = computed(() =>
  props.task.closedAt
    ? new Intl.DateTimeFormat(locale.value, { day: 'numeric', month: 'long' }).format(
        new Date(props.task.closedAt * 1000),
      )
    : '',
)
const daysLeft = computed(() => Math.max(1, Math.ceil((props.task.dueAt - props.now) / 86400)))

async function guarded<T>(fn: () => Promise<T>): Promise<T | null> {
  busy.value = true
  failed.value = false
  try {
    return await fn()
  } catch {
    failed.value = true
    return null
  } finally {
    busy.value = false
  }
}

async function addSet() {
  const task = await guarded(() => addTaskSet(props.task.id))
  if (!task) return
  track('task_set', { exercise: task.exerciseId, done: task.setsDone, total: task.setsTotal })
  emit('update', task)
}

async function close(outcome: 'done' | 'not_done') {
  const wasOverdue = overdue.value
  const task = await guarded(() => closeTask(props.task.id, outcome))
  if (!task) return
  track('task_close', { exercise: task.exerciseId, outcome, overdue: wasOverdue, sets: task.setsDone })
  emit('update', task)
}
</script>

<template>
  <article
    v-if="exercise"
    class="task-card"
    :class="{ 'task-card--overdue': overdue, 'task-card--closed': !active }"
  >
    <header class="task-card-head">
      <span class="account-kicker">{{ t('tasks.kickerCard') }}</span>
      <span v-if="active" class="task-badge" :class="{ 'task-badge--alert': overdue }">
        {{ overdue ? t('tasks.overdue') : t('tasks.due', { date: due, count: daysLeft }, daysLeft) }}
      </span>
      <span v-else class="task-badge" :class="{ 'task-badge--done': task.status === 'done' }">
        {{ task.status === 'done' ? t('tasks.statusDone') : t('tasks.statusNotDone') }}
        <template v-if="closed"> · {{ closed }}</template>
      </span>
    </header>

    <div v-if="problem" class="task-problem">
      <h3>
        {{ problem.title }}
        <span v-if="task.escalated" class="task-escalated">{{ t('tasks.escalated') }}</span>
      </h3>
      <p v-if="task.hasBaseline && rule" class="task-metric">
        {{ t('tasks.baseline') }} <b>{{ formatValue(task.problem, task.baseline, locale) }}</b>
        <template v-if="latest !== null">
          → {{ t('tasks.latest') }} <b>{{ formatValue(task.problem, latest, locale) }}</b>
        </template>
        · {{ t('tasks.target') }} {{ formatValue(task.problem, rule.target, locale) }} {{ problem.unit }}
        <span v-if="change !== null" class="task-change" :class="change >= 0 ? 'is-better' : 'is-worse'">
          {{ formatChange(task.problem, change) }}
        </span>
      </p>
    </div>

    <div class="task-exercise">
      <span class="task-exercise-label">{{ t('tasks.yourExercise') }}</span>
      <NuxtLink class="task-exercise-title" :to="localePath(`/exercises/${exercise.id}`)">
        {{ exercise.title }}
      </NuxtLink>
      <p class="task-exercise-summary">{{ exercise.summary }}</p>
      <details v-if="active" class="task-steps">
        <summary>{{ t('exercises.how') }}</summary>
        <ol class="exercise-steps">
          <li v-for="(step, i) in exercise.steps" :key="i">{{ step }}</li>
        </ol>
      </details>
    </div>

    <div class="task-sets">
      <span>{{ t('tasks.setsDone', { done: task.setsDone, total: task.setsTotal }) }}</span>
      <div aria-hidden="true" class="task-sets-bar">
        <i v-for="n in task.setsTotal" :key="n" :class="{ 'is-done': n <= task.setsDone }" />
      </div>
    </div>

    <template v-if="active">
      <p v-if="overdue" class="task-ask">{{ t('tasks.askOutcome') }}</p>
      <p v-else-if="complete" class="task-ask task-ask--done">{{ t('tasks.allSets') }}</p>
      <p v-if="failed" class="review-error" role="alert">{{ t('tasks.failed') }}</p>

      <div class="task-actions">
        <template v-if="overdue || complete">
          <button class="account-primary" :disabled="busy" type="button" @click="close('done')">
            {{ t('tasks.markDone') }}
          </button>
          <button class="account-secondary" :disabled="busy" type="button" @click="close('not_done')">
            {{ t('tasks.markNotDone') }}
          </button>
        </template>
        <template v-else>
          <button
            v-if="exercise.online"
            class="account-primary"
            :disabled="busy"
            type="button"
            @click="emit('run', task)"
          >
            {{ t('tasks.startSet') }}
          </button>
          <button v-else class="account-primary" :disabled="busy" type="button" @click="addSet">
            {{ t('tasks.addSet') }}
          </button>
          <button class="task-skip" :disabled="busy" type="button" @click="close('not_done')">
            {{ t('tasks.skip') }}
          </button>
        </template>
      </div>
    </template>
  </article>
</template>
