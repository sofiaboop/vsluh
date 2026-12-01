<script setup lang="ts">
import { ApiError } from '~/shared/api/apiInstance'
import { createCheck, fetchAdvice, type Check, type LiveTranscript } from '~/shared/api/checks'
import { track } from '~/shared/lib/analytics'
import { BASIC_PLAN } from '~/shared/constants/plans'
import { toBase64, type Recording } from '~/shared/lib/audioRecorder'
import type { TaskPlan } from '~/shared/api/tasks'

const { t } = useI18n()
const { locale } = useI18n()
const { analysisWanted, analysisEnabled, chosen, mode, modeOption, again, repeatTopic, backToTopics } =
  usePractice()
const { user, isAuthenticated, sessionRestoring, setBalance, openAuth, openBuy } = useAuth()
const { state: recorderState, take, takeLive } = useRecorder()
const localePath = useLocalePath()
const features = useFeatures()

/** idle — разбор ещё не запускали, silent — в записи не нашлось речи. */
type AnalysisState = 'idle' | 'pending' | 'ready' | 'empty' | 'silent' | 'unconfirmed' | 'error'
const state = ref<AnalysisState>('idle')
const check = ref<Check | null>(null)
const taskPlan = ref<TaskPlan | null>(null)
const audioUrl = ref('')
const audioFormat = ref('webm')
// Запись держим у себя: рекордер отдаёт дорожку один раз, а повтор после сбоя
// сети должен уйти с той же записью, а не с пустотой.
const taken = ref<Recording | null>(null)
// Куски живого распознавания годятся только для первой попытки: повтор после сбоя идёт целой записью.
let liveUsed = false
const advicePending = ref(false)

const needsAnalysis = computed(() => features.value.analysis && analysisEnabled.value)
const micBlocked = computed(() => recorderState.value === 'denied' || recorderState.value === 'unsupported')

async function runAnalysis() {
  if (state.value === 'pending') return

  // Пока не доказано обратное, экран показывает загрузку: сообщать о провале
  // раньше, чем разбор вообще начался, нельзя.
  state.value = 'pending'

  const recording = taken.value ?? (await take())
  if (!recording || recording.blob.size === 0) {
    // Запись ещё может прийти: экран открывается раньше, чем рекордер
    // отдаёт последний кусок. Ждём смены состояния рекордера и пробуем снова.
    state.value = micBlocked.value || recorderState.value === 'recording' ? 'idle' : 'silent'
    return
  }
  taken.value = recording

  // Запись показываем сразу: ссылка из хранилища придёт только вместе с разбором.
  if (!audioUrl.value) audioUrl.value = URL.createObjectURL(recording.blob)
  audioFormat.value = recording.format

  let live: LiveTranscript | null = null
  if (!liveUsed) {
    liveUsed = true
    live = await takeLive()
  }

  const startedAt = performance.now()
  try {
    const result = await createCheck({
      audioBase64: await toBase64(recording.blob),
      format: recording.format,
      topicId: chosen.value?.topic ?? '',
      topicLabel: chosen.value?.question ?? '',
      mode: mode.value,
      durationSec: recording.durationSec || modeOption.value.speakSec,
      language: locale.value,
      live,
    })
    check.value = result.check
    taskPlan.value = result.tasks
    setBalance(result.balance)
    state.value = 'ready'
    track('analysis_ready', {
      ms: Math.round(performance.now() - startedAt),
      live: Boolean(live),
      words: result.check.metrics.wordCount,
    })
    if (result.check.advicePending) void loadAdvice(result.check.id)
  } catch (error) {
    const status = error instanceof ApiError ? error.status : 0
    track('analysis_failed', { status, live: Boolean(live) })
    if (status === 402) {
      state.value = 'empty'
      return
    }
    if (status === 422) {
      state.value = 'silent'
      return
    }
    if (status === 403) {
      state.value = 'unconfirmed'
      return
    }
    state.value = 'error'
  }
}

/** Совет дописывается в уже показанный разбор; без него остаются подсказки по правилам. */
async function loadAdvice(id: string) {
  advicePending.value = true
  try {
    const advice = await fetchAdvice(id, locale.value)
    if (check.value?.id === id && advice) check.value = { ...check.value, advice }
  } catch {
    // 503 и сбои сети: подсказки по правилам уже на экране
  } finally {
    advicePending.value = false
  }
}

watch(
  [analysisWanted, () => recorderState.value],
  ([wanted]) => {
    if (wanted && state.value === 'idle') void runAnalysis()
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  if (audioUrl.value) URL.revokeObjectURL(audioUrl.value)
})

const metrics = computed(() => check.value?.metrics ?? null)
const downloadName = computed(() => `vsluh-${check.value?.id ?? 'answer'}.${audioFormat.value}`)
</script>

<template>
  <section class="content finished-content">
    <div class="done-mark"><span /></div>

    <h1>{{ t('finished.title') }}</h1>
    <p class="lead">{{ t('finished.lead') }}</p>

    <div v-if="needsAnalysis && state === 'ready' && check && metrics" class="analysis-summary">
      <div class="analysis-summary-heading">
        <span>{{ t('analysis.kicker') }}</span>
        <strong>{{ t('analysis.title') }}</strong>
      </div>

      <CheckQuestion class="analysis-question" :topic-id="check.topicId" :label="check.topicLabel" />

      <audio v-if="audioUrl" class="analysis-audio" :src="audioUrl" controls preload="metadata" />
      <a v-if="audioUrl" class="analysis-download" :href="audioUrl" :download="downloadName">{{
        t('report.download')
      }}</a>

      <p v-if="check.transcript" class="analysis-transcript">{{ check.transcript }}</p>

      <div class="analysis-summary-grid">
        <div class="analysis-summary-metric">
          <span>{{ t('analysis.pace') }}</span>
          <strong>{{ t('report.wpmValue', { value: metrics.wordsPerMin }) }}</strong>
        </div>

        <div class="analysis-summary-metric">
          <span>{{ t('report.words') }}</span>
          <strong>{{ metrics.wordCount }}</strong>
        </div>

        <div class="analysis-summary-metric">
          <span>{{ t('analysis.fillerPauses') }}</span>
          <strong>{{ metrics.longPauses }}</strong>
        </div>

        <div class="analysis-summary-metric">
          <span>{{ t('analysis.repeats') }}</span>
          <strong>{{ metrics.repeatCount }}</strong>
        </div>

        <div class="analysis-summary-metric">
          <span>{{ t('report.silence') }}</span>
          <strong>{{
            t('report.silenceValue', { value: metrics.silenceSec, total: metrics.durationSec })
          }}</strong>
        </div>

        <div class="analysis-summary-group">
          <span class="analysis-summary-label">{{ t('analysis.fillerWords') }}</span>
          <div v-if="!metrics.fillerWords.length" class="analysis-summary-row">
            <span>{{ t('report.noFillers') }}</span>
            <strong>0</strong>
          </div>
          <div v-for="item in metrics.fillerWords" :key="item.word" class="analysis-summary-row">
            <span>{{ item.word }}</span>
            <strong>{{ item.count }}</strong>
          </div>
        </div>
      </div>

      <p v-if="check.advice" class="analysis-advice">{{ check.advice }}</p>
      <p v-else-if="advicePending" class="analysis-advice analysis-advice--pending" role="status">
        {{ t('analysis.advicePending') }}
      </p>
      <ul v-if="!check.advice && check.tips.length" class="analysis-tips">
        <li v-for="tip in check.tips" :key="tip">{{ t(`report.tips.${tip}`) }}</li>
      </ul>

      <AnalysisTasks v-if="taskPlan" :plan="taskPlan" />

      <NuxtLink class="analysis-history-link" :to="localePath('/history')">{{
        t('report.historyLink')
      }}</NuxtLink>
    </div>

    <div v-else-if="needsAnalysis && !isAuthenticated && !sessionRestoring" class="analysis-auth-callout">
      <p>{{ t('analysis.authCallout') }}</p>
      <button type="button" @click="openAuth('login')">{{ t('analysis.authCta') }}</button>
    </div>

    <!-- Загрузка идёт раньше любых сообщений о неудаче: пока разбор не ответил,
         пользователь видит ожидание, а не «что-то пошло не так». -->
    <p
      v-else-if="needsAnalysis && !micBlocked && (state === 'pending' || state === 'idle')"
      class="analysis-pending"
      role="status"
    >
      {{ t('report.pending') }}
    </p>

    <div v-else-if="needsAnalysis && state === 'empty'" class="analysis-auth-callout">
      <strong>{{ t('credits.empty.title') }}</strong>
      <p>{{ t('credits.empty.text', { n: BASIC_PLAN.dailyChecks }) }}</p>
      <button class="credits-buy" type="button" @click="openBuy('analysis_empty')">
        {{ t('credits.empty.cta') }}
      </button>
    </div>

    <div v-else-if="needsAnalysis && state === 'silent'" class="analysis-auth-callout">
      <strong>{{ t('report.silentTitle') }}</strong>
      <p>{{ t('report.silentText') }}</p>
    </div>

    <div v-else-if="needsAnalysis && state === 'unconfirmed'" class="analysis-auth-callout">
      <strong>{{ t('verify.blockedTitle') }}</strong>
      <p>{{ t('verify.blockedText', { email: user?.email ?? '' }) }}</p>
    </div>

    <div v-else-if="needsAnalysis && state === 'error'" class="analysis-auth-callout">
      <p>{{ t('credits.error') }}</p>
      <button type="button" @click="runAnalysis">{{ t('credits.retry') }}</button>
    </div>

    <ReviewForm v-if="needsAnalysis && state === 'ready' && check" :key="check.id" :check-id="check.id" />

    <div class="finished-actions">
      <button type="button" class="action-button action-button--primary" @click="again">
        {{ t('finished.again') }}
      </button>
      <button type="button" class="action-button action-button--secondary" @click="repeatTopic">
        {{ t('finished.repeat') }}
      </button>
      <button type="button" class="action-button action-button--tertiary" @click="backToTopics">
        {{ t('finished.changeTopics') }}
      </button>
    </div>
  </section>
</template>
