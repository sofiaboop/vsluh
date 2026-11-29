<script setup lang="ts">
import { ApiError } from '~/shared/api/apiInstance'
import { submitAttempt, type AttemptResult, type Task } from '~/shared/api/tasks'
import { toBase64 } from '~/shared/lib/audioRecorder'
import { exerciseById, formatChange, formatValue, problemText } from '~/shared/lib/exercises'
import { track } from '~/shared/lib/analytics'

/** Онлайн-подход: запись на время упражнения, оценка сразу, подход засчитывается в задание. */
const props = defineProps<{ exerciseId: string; taskId?: string }>()
const emit = defineEmits<{ close: []; done: [task: Task | null] }>()

const { t, locale } = useI18n()
const { user, isAuthenticated, openAuth, setUser } = useAuth()
const recorder = useRecorder()

type Phase = 'intro' | 'recording' | 'sending' | 'result' | 'error'
const phase = ref<Phase>('intro')
const errorKey = ref('')
const left = ref(0)
const result = ref<AttemptResult | null>(null)
const task = ref<Task | null>(null)
let timer: ReturnType<typeof setInterval> | null = null
let startedAt = 0

const exercise = computed(() => exerciseById(props.exerciseId, locale.value))
const unit = computed(() => problemText(exercise.value?.problem ?? '', locale.value)?.unit ?? '')
const seconds = computed(() => exercise.value?.attempt_sec || 30)
const clock = computed(() => {
  const s = Math.max(0, left.value)
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`
})
/** Длина окружности кольца таймера (r = 46). */
const RING = 2 * Math.PI * 46
const ringOffset = computed(() => RING * (1 - (seconds.value ? Math.max(0, left.value) / seconds.value : 0)))

function clearTimer() {
  if (timer) clearInterval(timer)
  timer = null
}

function fail(key: string) {
  errorKey.value = key
  phase.value = 'error'
}

async function begin() {
  if (!isAuthenticated.value) {
    track('exercise_auth_prompt', { exercise: props.exerciseId })
    openAuth('register')
    return
  }
  // Норма на сегодня кончилась — не просим микрофон и не пишем зря; бэк ответит 429 так же.
  if (user.value?.exercisesLeft === 0) return fail('exercises.runner.limit')
  errorKey.value = ''
  if (!(await recorder.prepare())) return fail('exercises.runner.micError')
  recorder.start({ language: locale.value, segments: false })
  if (recorder.state.value !== 'recording') return fail('exercises.runner.micError')

  track('exercise_attempt_start', { exercise: props.exerciseId, task: Boolean(props.taskId) })
  phase.value = 'recording'
  startedAt = Date.now()
  left.value = seconds.value
  timer = setInterval(() => {
    left.value = seconds.value - Math.floor((Date.now() - startedAt) / 1000)
    if (left.value <= 0) void finish()
  }, 250)
}

async function finish() {
  if (phase.value !== 'recording') return
  clearTimer()
  phase.value = 'sending'
  const recording = await recorder.stop()
  if (!recording) return fail('exercises.runner.micError')
  try {
    const response = await submitAttempt({
      exerciseId: props.exerciseId,
      audioBase64: await toBase64(recording.blob),
      format: recording.format,
      language: locale.value,
      durationSec: Math.round(recording.durationSec),
      taskId: props.taskId,
    })
    result.value = response.result
    task.value = response.task
    if (user.value && response.exercisesLeft !== null) {
      setUser({ ...user.value, exercisesLeft: response.exercisesLeft })
    }
    phase.value = 'result'
    track('exercise_attempt_done', {
      exercise: props.exerciseId,
      score: response.result.score,
      passed: response.result.passed,
    })
    emit('done', response.task)
  } catch (error) {
    const status = error instanceof ApiError ? error.status : 0
    track('exercise_attempt_failed', { exercise: props.exerciseId, status })
    fail(
      status === 422
        ? 'exercises.runner.noSpeech'
        : status === 429
          ? 'exercises.runner.limit'
          : 'exercises.runner.failed',
    )
    if (status === 429 && user.value) setUser({ ...user.value, exercisesLeft: 0 })
  }
}

function again() {
  result.value = null
  phase.value = 'intro'
  track('exercise_attempt_retry', { exercise: props.exerciseId })
}

function close() {
  if (phase.value === 'sending') return
  clearTimer()
  if (phase.value === 'recording') void recorder.stop()
  emit('close')
}

useEventListener(import.meta.client ? window : null, 'keydown', (e: KeyboardEvent) => {
  if (e.key === 'Escape') close()
})

onBeforeUnmount(clearTimer)
</script>

<template>
  <Teleport to="body">
    <div class="exercise-overlay" @click.self="close">
      <div
        v-if="exercise"
        :aria-label="exercise.title"
        aria-modal="true"
        class="exercise-dialog"
        role="dialog"
      >
        <button
          :aria-label="t('support.close')"
          :disabled="phase === 'sending'"
          class="support-close"
          type="button"
          @click="close"
        />
        <span class="account-kicker">{{ t('exercises.runner.kicker') }}</span>
        <h2 class="exercise-dialog-title">{{ exercise.title }}</h2>

        <template v-if="phase === 'intro'">
          <p class="exercise-dialog-prompt">{{ exercise.prompt }}</p>
          <ol class="exercise-steps exercise-steps--compact">
            <li v-for="(step, i) in exercise.steps" :key="i">{{ step }}</li>
          </ol>
          <p class="exercise-dialog-note">
            {{ t('exercises.runner.note', { seconds }) }}
            <template v-if="user">
              {{ t('exercises.runner.left', { left: user.exercisesLeft, limit: user.exerciseLimit }) }}
            </template>
          </p>
          <button class="account-primary exercise-dialog-action" type="button" @click="begin">
            {{ isAuthenticated ? t('exercises.runner.start') : t('exercises.runner.loginToStart') }}
          </button>
        </template>

        <template v-else-if="phase === 'recording' || phase === 'sending'">
          <div class="exercise-timer" :class="{ 'exercise-timer--sending': phase === 'sending' }">
            <VoiceWave v-if="phase === 'recording'" />
            <svg aria-hidden="true" class="exercise-timer-ring" viewBox="0 0 100 100">
              <circle cx="50" cy="50" r="46" />
              <circle
                class="exercise-timer-progress"
                cx="50"
                cy="50"
                r="46"
                :stroke-dasharray="RING"
                :stroke-dashoffset="ringOffset"
              />
            </svg>
            <strong class="exercise-timer-clock" role="timer">{{
              phase === 'recording' ? clock : '···'
            }}</strong>
          </div>
          <p class="exercise-dialog-prompt exercise-dialog-prompt--center">
            {{ phase === 'recording' ? exercise.prompt : t('exercises.runner.sending') }}
          </p>
          <button
            v-if="phase === 'recording'"
            class="account-secondary exercise-dialog-action"
            type="button"
            @click="finish"
          >
            {{ t('exercises.runner.stop') }}
          </button>
        </template>

        <template v-else-if="phase === 'result' && result">
          <div class="exercise-result" :class="{ 'exercise-result--passed': result.passed }">
            <strong class="exercise-result-score">{{ result.score }}%</strong>
            <span class="exercise-result-verdict">
              {{ result.passed ? t('exercises.runner.passed') : t('exercises.runner.notYet') }}
            </span>
          </div>
          <dl class="exercise-compare">
            <div>
              <dt>{{ t('exercises.runner.now') }}</dt>
              <dd>{{ formatValue(exercise.problem, result.value, locale) }}</dd>
              <small>{{ unit }}</small>
            </div>
            <div>
              <dt>{{ t('exercises.runner.target') }}</dt>
              <dd>{{ formatValue(exercise.problem, result.target, locale) }}</dd>
              <small>{{ unit }}</small>
            </div>
            <div v-if="result.hasBaseline">
              <dt>{{ t('exercises.runner.before') }}</dt>
              <dd>{{ formatValue(exercise.problem, result.baseline, locale) }}</dd>
              <small :class="result.changePct >= 0 ? 'is-better' : 'is-worse'">
                {{ formatChange(exercise.problem, result.changePct) }}
              </small>
            </div>
          </dl>
          <p v-if="task" class="exercise-dialog-note">
            {{ t('tasks.setsDone', { done: task.setsDone, total: task.setsTotal }) }}
          </p>
          <div class="exercise-dialog-buttons">
            <button class="account-secondary" type="button" @click="close">
              {{ t('exercises.runner.back') }}
            </button>
            <button class="account-primary" type="button" @click="again">
              {{ t('exercises.runner.again') }}
            </button>
          </div>
        </template>

        <template v-else-if="phase === 'error'">
          <p class="exercise-dialog-error" role="alert">
            {{ t(errorKey, { n: user?.exerciseLimit ?? 10 }) }}
          </p>
          <div class="exercise-dialog-buttons">
            <button class="account-secondary" type="button" @click="close">
              {{ t('exercises.runner.back') }}
            </button>
            <button
              v-if="errorKey !== 'exercises.runner.limit'"
              class="account-primary"
              type="button"
              @click="again"
            >
              {{ t('exercises.runner.retry') }}
            </button>
          </div>
        </template>
      </div>
    </div>
  </Teleport>
</template>
