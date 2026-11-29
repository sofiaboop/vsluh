<script setup lang="ts">
import { fetchCheck, fetchChecks, fetchStats, type Check, type Stats } from '~/shared/api/checks'
import { fetchTasks, type Task } from '~/shared/api/tasks'
import { exerciseById, problemText } from '~/shared/lib/exercises'
import { verdictFor } from '~/shared/lib/verdict'
import { TOPIC_IDS, type TopicId } from '~/shared/constants/practice'
import { track } from '~/shared/lib/analytics'

const { t, locale } = useI18n()
const { isAuthenticated, sessionRestoring, openAuth, userName } = useAuth()
const localePath = useLocalePath()
const features = useFeatures()
useSeoMeta({ title: () => t('progress.metaTitle'), robots: 'noindex, follow' })

const stats = ref<Stats | null>(null)
const checks = ref<Check[]>([])
const tasks = ref<Task[]>([])
const cursor = ref('')
const loading = ref(false)
const failed = ref(false)
const openCheck = ref<Check | null>(null)
const openPending = ref('')
const openFailed = ref(false)

type Period = 'day' | 'week' | 'month'
const period = ref<Period>('week')

const firstName = computed(() => userName.value.trim().split(/\s+/)[0] ?? '')

/** Местная дата YYYY-MM-DD: серия и рекорд считаются по часам человека, а не UTC. */
function dayKey(d: Date) {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

const points = computed(() =>
  (stats.value?.points ?? []).map((p) => ({ ...p, date: new Date(p.at * 1000) })).sort((a, b) => a.at - b.at),
)

const byDay = computed(() => {
  const map = new Map<string, { count: number; errors: number }>()
  for (const p of points.value) {
    const key = dayKey(p.date)
    const cur = map.get(key) ?? { count: 0, errors: 0 }
    cur.count += 1
    cur.errors += p.errors
    map.set(key, cur)
  }
  return map
})

const practicedToday = computed(() => byDay.value.has(dayKey(new Date())))

const record = computed(() => {
  let best: { key: string; count: number } | null = null
  for (const [key, v] of byDay.value) if (!best || v.count > best.count) best = { key, count: v.count }
  return best
})

const recordDate = computed(() => {
  if (!record.value) return ''
  const [y, m, d] = record.value.key.split('-').map(Number)
  return new Intl.DateTimeFormat(locale.value, { day: 'numeric', month: 'long' }).format(
    new Date(y!, m! - 1, d!),
  )
})

const decimal = computed(() => new Intl.NumberFormat(locale.value, { maximumFractionDigits: 1 }))

interface Bar {
  key: string
  label: string
  value: number
}

function shiftDays(base: Date, days: number) {
  const d = new Date(base)
  d.setDate(d.getDate() + days)
  return d
}

function changePct(cur: number, prev: number): number | null {
  if (!prev) return null
  return Math.round(((cur - prev) / prev) * 100)
}

/** Столбики, среднее и сравнение для выбранного периода — как в макете. */
const chart = computed(() => {
  const now = new Date()
  const bars: Bar[] = []
  let total = 0
  let average = 0
  let change: number | null = null

  if (period.value === 'day') {
    const today = dayKey(now)
    const list = points.value.filter((p) => dayKey(p.date) === today)
    const hour = new Intl.DateTimeFormat(locale.value, { hour: '2-digit', minute: '2-digit' })
    for (const p of list) bars.push({ key: String(p.at), label: hour.format(p.date), value: p.errors })
    total = list.reduce((n, p) => n + p.errors, 0)
    average = list.length ? total / list.length : 0
    const y = byDay.value.get(dayKey(shiftDays(now, -1)))
    change = list.length && y ? changePct(average, y.errors / y.count) : null
  } else if (period.value === 'week') {
    const weekday = new Intl.DateTimeFormat(locale.value, { weekday: 'short' })
    let prev = 0
    for (let i = 6; i >= 0; i--) {
      const d = shiftDays(now, -i)
      const value = byDay.value.get(dayKey(d))?.errors ?? 0
      const label = weekday.format(d).replace('.', '')
      bars.push({ key: dayKey(d), label: label.charAt(0).toUpperCase() + label.slice(1), value })
      total += value
      prev += byDay.value.get(dayKey(shiftDays(now, -i - 7)))?.errors ?? 0
    }
    average = total / 7
    change = changePct(total, prev)
  } else {
    const year = now.getFullYear()
    const month = now.getMonth()
    const last = new Date(year, month + 1, 0).getDate()
    const starts = [1, 5, 9, 13, 17, 21, 25, 29]
    const sums: number[] = []
    for (const [i, start] of starts.entries()) {
      const end = i === starts.length - 1 ? last : start + 3
      let sum = 0
      let days = 0
      for (let d = start; d <= end; d++) {
        const v = byDay.value.get(dayKey(new Date(year, month, d)))
        sum += v?.errors ?? 0
        if (new Date(year, month, d) <= now) days++
      }
      total += sum
      sums.push(days ? sum / days : 0)
      bars.push({
        key: String(start),
        label: `${start}–${end}`,
        value: Math.round((days ? sum / days : 0) * 10) / 10,
      })
    }
    const passed = now.getDate()
    average = total / passed
    const filled = sums.filter((v) => v > 0)
    change = filled.length > 1 ? changePct(filled.at(-1)!, filled[0]!) : null
  }

  const peak = Math.max(...bars.map((b) => b.value), 1)
  return {
    bars: bars.map((b) => ({ ...b, height: b.value ? Math.max(6, Math.round((b.value / peak) * 100)) : 0 })),
    total,
    average,
    change,
  }
})

function choosePeriod(next: Period) {
  period.value = next
  track('progress_period', { period: next })
}

/** Последние ответы: вопрос, категория, оценка вердикта. */
const answers = computed(() =>
  checks.value.map((check) => ({
    check,
    score: verdictFor(check.metrics).score,
    category: (TOPIC_IDS as readonly string[]).includes(check.topicId)
      ? t(`categories.${check.topicId as TopicId}`)
      : t('progress.noCategory'),
  })),
)

const focus = computed(() =>
  tasks.value.flatMap((task) => {
    const exercise = exerciseById(task.exerciseId, locale.value)
    if (!exercise) return []
    return [{ task, exercise, problem: problemText(task.problem, locale.value)?.title ?? '' }]
  }),
)

const relative = computed(() => new Intl.RelativeTimeFormat(locale.value, { numeric: 'auto' }))
const timeFormat = computed(
  () => new Intl.DateTimeFormat(locale.value, { hour: '2-digit', minute: '2-digit' }),
)
const dateFormat = computed(
  () =>
    new Intl.DateTimeFormat(locale.value, {
      day: 'numeric',
      month: 'short',
      hour: '2-digit',
      minute: '2-digit',
    }),
)

/** «Сегодня, 12:40», «Вчера, 19:15», иначе дата. */
function formatDate(seconds: number) {
  const d = new Date(seconds * 1000)
  const diff = Math.round((new Date(dayKey(d)).getTime() - new Date(dayKey(new Date())).getTime()) / 86400000)
  if (diff === 0 || diff === -1) {
    const word = relative.value.format(diff, 'day')
    return `${word.charAt(0).toUpperCase()}${word.slice(1)}, ${timeFormat.value.format(d)}`
  }
  return dateFormat.value.format(d)
}

const hasMore = computed(() => cursor.value !== '')

async function load(reset = false) {
  if (loading.value) return
  loading.value = true
  failed.value = false
  try {
    if (reset) {
      cursor.value = ''
      checks.value = []
      const [s, overview] = await Promise.all([fetchStats(), fetchTasks().catch(() => null)])
      stats.value = s
      tasks.value = overview?.active ?? []
    }
    const page = await fetchChecks(cursor.value)
    checks.value = [...checks.value, ...page.checks]
    cursor.value = page.nextCursor
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

async function openReport(check: Check) {
  openPending.value = check.id
  openFailed.value = false
  track('progress_answer_open')
  try {
    openCheck.value = await fetchCheck(check.id)
  } catch {
    openFailed.value = true
  } finally {
    openPending.value = ''
  }
}

watch(
  isAuthenticated,
  (authed) => {
    if (authed) void load(true)
    else {
      checks.value = []
      stats.value = null
      tasks.value = []
      openCheck.value = null
    }
  },
  { immediate: true },
)

onMounted(() => track('progress_open'))
</script>

<template>
  <div class="screen screen--account screen--progress">
    <section class="content account-content">
      <p class="account-kicker">{{ t('progress.kicker') }}</p>
      <h1 class="account-title">{{ t('progress.title') }}</h1>
      <p class="account-lead">
        {{ firstName ? t('progress.leadNamed', { name: firstName }) : t('progress.lead') }}
      </p>

      <p v-if="features.auth && sessionRestoring" class="analysis-pending" role="status">
        {{ t('history.loading') }}
      </p>

      <div v-else-if="!features.auth || !isAuthenticated" class="analysis-auth-callout">
        <p>{{ t('history.authCallout') }}</p>
        <button v-if="features.auth" type="button" @click="openAuth('login')">
          {{ t('analysis.authCta') }}
        </button>
      </div>

      <template v-else>
        <p v-if="failed" class="analysis-pending" role="alert">{{ t('history.failed') }}</p>
        <p v-else-if="loading && !stats" class="analysis-pending" role="status">{{ t('history.loading') }}</p>

        <template v-if="stats">
          <div class="progress-stats">
            <article class="progress-stat progress-stat--streak">
              <span>{{ t('progress.streak') }}</span>
              <svg aria-hidden="true" class="progress-stat-icon" viewBox="0 0 24 24">
                <path
                  d="M12.6 2.6c.4 3-1.4 4.6-2.9 6.2C8.3 10.4 7 12 7 14.5A5 5 0 0 0 12 19.5a5 5 0 0 0 5-5c0-2.2-1-3.7-2-5 .1 1.6-.5 2.8-1.6 3.4.5-3.6-.6-7.6-.8-10.3Z"
                />
              </svg>
              <strong>{{ t('progress.days', stats.streakDays) }}</strong>
              <small>{{
                stats.streakDays && practicedToday
                  ? t('progress.streakTomorrow')
                  : stats.streakDays
                    ? t('progress.streakToday')
                    : t('progress.streakStart')
              }}</small>
            </article>
            <article class="progress-stat">
              <span>{{ t('progress.topics') }}</span>
              <strong>{{ stats.totalChecks }}</strong>
              <small>{{ t('progress.allTime') }}</small>
            </article>
            <article class="progress-stat">
              <span>{{ t('progress.record') }}</span>
              <strong>{{ record ? t('progress.topicsCount', record.count) : '—' }}</strong>
              <small>{{ record ? recordDate : t('progress.recordEmpty') }}</small>
            </article>
          </div>

          <section class="progress-card">
            <div class="progress-card-head">
              <div>
                <span class="account-kicker">{{ t('progress.dynamics') }}</span>
                <h2 class="progress-card-title">{{ t(`progress.chartTitle.${period}`) }}</h2>
              </div>
              <div class="progress-card-tools">
                <p class="progress-average">
                  <strong>{{ decimal.format(chart.average) }}</strong>
                  <span>{{ period === 'day' ? t('progress.perAttempt') : t('progress.perDay') }}</span>
                </p>
                <div class="segmented segmented--small" role="tablist">
                  <button
                    v-for="p in ['day', 'week', 'month'] as const"
                    :key="p"
                    :aria-selected="period === p"
                    class="segmented-item"
                    :class="{ 'segmented-item--active': period === p }"
                    role="tab"
                    type="button"
                    @click="choosePeriod(p)"
                  >
                    {{ t(`progress.period.${p}`) }}
                  </button>
                </div>
              </div>
            </div>

            <div v-if="chart.bars.length" class="progress-chart" :class="`progress-chart--${period}`">
              <div v-for="bar in chart.bars" :key="bar.key" class="progress-chart-col">
                <strong>{{ decimal.format(bar.value) }}</strong>
                <span class="progress-chart-track">
                  <span v-if="bar.height" class="progress-chart-bar" :style="{ height: `${bar.height}%` }" />
                </span>
                <span>{{ bar.label }}</span>
              </div>
            </div>
            <p v-else class="progress-chart-empty">{{ t('progress.chartEmpty') }}</p>

            <div class="progress-card-foot">
              <span>{{ t('progress.errorsTotal', chart.total) }}</span>
              <strong v-if="chart.change !== null" :class="{ 'is-worse': chart.change > 0 }">
                {{ chart.change > 0 ? '+' : chart.change < 0 ? '−' : '' }}{{ Math.abs(chart.change) }}%
                {{ t(`progress.changeSuffix.${period}`) }}
              </strong>
            </div>
          </section>

          <section class="progress-card">
            <div class="progress-card-head">
              <div>
                <span class="account-kicker">{{ t('progress.recommendations') }}</span>
                <h2 class="progress-card-title">{{ t('progress.focus') }}</h2>
              </div>
              <small class="progress-card-count">{{ t('progress.exercisesCount', focus.length) }}</small>
            </div>
            <div v-if="focus.length" class="progress-focus">
              <details v-for="(item, i) in focus" :key="item.task.id" class="progress-focus-item">
                <summary>
                  <span>{{ String(i + 1).padStart(2, '0') }}</span>
                  <strong>{{ item.exercise.title }}</strong>
                </summary>
                <p>
                  <b>{{ item.problem }}.</b> {{ item.exercise.summary }}
                  <NuxtLink :to="localePath('/tasks')">{{ t('progress.toTasks') }} →</NuxtLink>
                </p>
              </details>
            </div>
            <p v-else class="progress-chart-empty">
              {{ t('progress.focusEmpty') }}
              <NuxtLink :to="localePath('/exercises')">{{ t('tasks.library') }} →</NuxtLink>
            </p>
          </section>

          <section class="progress-card">
            <div class="progress-card-head">
              <div>
                <span class="account-kicker">{{ t('progress.historyKicker') }}</span>
                <h2 class="progress-card-title">{{ t('progress.answers') }}</h2>
              </div>
              <small class="progress-card-count">{{ t('progress.answersCount', stats.totalChecks) }}</small>
            </div>
            <p v-if="!loading && !answers.length" class="progress-chart-empty">{{ t('history.empty') }}</p>
            <ul v-else class="progress-answers">
              <li v-for="row in answers" :key="row.check.id">
                <button
                  class="progress-answer"
                  :disabled="openPending === row.check.id"
                  type="button"
                  @click="openReport(row.check)"
                >
                  <span class="progress-answer-category">{{ row.category }}</span>
                  <span class="progress-answer-title">
                    {{ row.check.topicLabel || t('history.noTopic') }}
                    <small>{{ formatDate(row.check.createdAt) }}</small>
                  </span>
                  <strong class="progress-answer-score">{{ row.score }}%</strong>
                  <i aria-hidden="true">→</i>
                </button>
              </li>
            </ul>
            <p v-if="openFailed" class="review-error" role="alert">{{ t('history.failed') }}</p>
            <button v-if="hasMore" class="progress-more" :disabled="loading" type="button" @click="load()">
              {{ loading ? t('history.loading') : t('history.more') }}
            </button>
          </section>
        </template>
      </template>
    </section>

    <CheckReportDialog v-if="openCheck" :check="openCheck" @close="openCheck = null" />
  </div>
</template>
