<script setup lang="ts">
import { ApiError } from '~/shared/api/apiInstance'
import { fetchSummary, type AnalyticsSummary, type RecentEvent } from '~/shared/api/analytics'
import { deleteReview, fetchReviews, type Review } from '~/shared/api/reviews'

/**
 * Живая аналитика для заказчика: сводка по событиям из нашей базы,
 * обновляется каждые несколько секунд. Вход по ключу, а не по аккаунту.
 * Экран внутренний и только на русском, поэтому подписи прямо здесь.
 */
definePageMeta({ layout: false })
useSeoMeta({ title: 'Аналитика — ВСЛУХ', robots: 'noindex, nofollow' })

const KEY_STORAGE = 'vsluh_stats_key'
const POLL_MS = 5000

const EVENT_LABELS: Record<string, string> = {
  page_view: 'Открыл страницу',
  language_change: 'Сменил язык',
  auth_open: 'Открыл вход',
  register_submit: 'Отправил регистрацию',
  register_done: 'Зарегистрировался',
  login_submit: 'Отправил вход',
  login_done: 'Вошёл',
  logout: 'Вышел',
  topics_continue: 'Выбрал темы',
  analysis_toggle: 'Переключил анализ',
  mood_toggle: 'Переключил настроение',
  wheel_start: 'Крутит барабан',
  speak_start: 'Начал говорить',
  speak_finish: 'Закончил ответ',
  practice_again: 'Ещё раз',
  practice_exit: 'Вернулся к темам',
  check_done: 'Получил разбор',
  analysis_ready: 'Разбор показан',
  analysis_failed: 'Разбор не удался',
  segment_failed: 'Кусок записи не ушёл',
  mic_denied: 'Закрыл микрофон',
  mic_unsupported: 'Браузер без записи',
  mic_muted: 'Браузер заглушил микрофон',
  mic_reopen: 'Микрофон открыт заново',
  mic_banner_show: 'Увидел баннер микрофона',
  mic_banner_retry: 'Нажал «Разрешить» (старый баннер)',
  review_open: 'Увидел форму отзыва',
  review_star: 'Поставил звёзды',
  review_submit: 'Отправил отзыв',
  review_failed: 'Отзыв не ушёл',
  review_created: 'Отзыв опубликован',
  reviews_open: 'Открыл страницу отзывов',
  reviews_more: 'Листает отзывы',
  profile_open: 'Открыл профиль',
  profile_edit_open: 'Открыл правку данных',
  profile_edit_save: 'Сохранил данные',
  profile_board_visibility: 'Переключил видимость в рейтинге',
  board_visibility: 'Видимость в рейтинге сохранена',
  profile_update: 'Данные обновлены',
  subscription_click: 'Нажал «Подписка»',
  subscription_page_open: 'Открыл экран подписки',
  plan_select: 'Выбрал тариф',
  payment_method_select: 'Выбрал способ оплаты',
  subscription_continue: 'Нажал «Продолжить»',
  subscription_activated: 'Получил подписку',
  subscription_locked_open: 'Увидел «подписка уже есть»',
  subscription_manage_click: 'Нажал «Управление подпиской»',
  help_open: 'Открыл поддержку',
  help_send: 'Написал в поддержку',
  analysis_tasks_shown: 'Увидел задания в разборе',
  analysis_tasks_open: 'Перешёл к заданиям из разбора',
  tasks_open: 'Открыл задания',
  tasks_tab: 'Переключил вкладку заданий',
  task_set: 'Отметил подход',
  task_close: 'Закрыл задание',
  task_create: 'Добавил упражнение в задания',
  exercises_open: 'Открыл библиотеку упражнений',
  exercise_open: 'Открыл упражнение',
  exercise_try: 'Нажал «Попробовать сейчас»',
  exercise_auth_prompt: 'Упражнение: попросили войти',
  exercise_attempt_start: 'Начал онлайн-подход',
  exercise_attempt_done: 'Сдал онлайн-подход',
  exercise_attempt_failed: 'Онлайн-подход не удался',
  exercise_attempt_retry: 'Повторил онлайн-подход',
  rating_open: 'Открыл рейтинг',
  rating_period: 'Переключил период рейтинга',
  rating_join: 'Нажал «Войти» в рейтинге',
  topics_open: 'Открыл банк тем',
  topic_open: 'Открыл категорию тем',
  progress_open: 'Открыл прогресс',
  progress_period: 'Переключил период графика',
  progress_answer_open: 'Открыл разбор из прогресса',
}

const FUNNELS: { id: string; title: string }[] = [
  { id: 'subscription', title: 'Подписка' },
  { id: 'practice', title: 'Практика' },
  { id: 'auth', title: 'Вход и регистрация' },
  { id: 'reviews', title: 'Отзывы' },
  { id: 'exercises', title: 'Задания и упражнения' },
]

const METHOD_LABELS: Record<string, string> = {
  card_ru: 'Карта РФ',
  telegram_stars: 'Telegram Stars',
  card_foreign: 'Зарубежная карта',
}

const SOURCE_LABELS: Record<string, string> = {
  direct: 'Прямой заход',
}

const PROP_LABELS: Record<string, string> = {
  source: 'откуда',
  method: 'способ',
  mode: 'режим',
  topic: 'тема',
  topics: 'темы',
  plan: 'тариф',
  payment_method: 'способ',
  words: 'слов',
  ms: 'мс',
  spoken_sec: 'сек',
  lang: 'язык',
  from: 'с',
  to: 'на',
  on: 'вкл',
  status: 'код',
  utm_source: 'метка',
  utm_medium: 'канал',
  utm_campaign: 'кампания',
  ref: 'реф',
}

const PERIODS = [
  { id: 'today', title: 'Сегодня', days: 1 },
  { id: 'week', title: '7 дней', days: 7 },
  { id: 'month', title: '30 дней', days: 30 },
] as const

type PeriodId = (typeof PERIODS)[number]['id']

const key = ref('')
const keyDraft = ref('')
const period = ref<PeriodId>('today')
const summary = ref<AnalyticsSummary | null>(null)
const error = ref('')
const loading = ref(false)
const fresh = ref(new Set<string>())
let timer: ReturnType<typeof setTimeout> | undefined
let known = new Set<string>()

function isoDay(date: Date): string {
  return date.toISOString().slice(0, 10)
}

function range(): { from: string; to: string } {
  const days = PERIODS.find((p) => p.id === period.value)?.days ?? 1
  const to = new Date()
  const from = new Date(to.getTime() - (days - 1) * 86_400_000)
  return { from: isoDay(from), to: isoDay(to) }
}

function eventId(e: RecentEvent): string {
  return `${e.ts}-${e.name}-${e.who}`
}

// Модерация отзывов: лента та же, что на /reviews, удаление — по ключу дашборда.
const reviewList = ref<Review[]>([])
const reviewCount = ref(0)
const reviewCursor = ref('')
const reviewPaged = ref(false)
const reviewConfirm = ref('')
const reviewBusy = ref('')
const reviewError = ref('')

async function loadReviews(more = false) {
  try {
    const page = await fetchReviews(more ? reviewCursor.value : '')
    reviewList.value = more ? [...reviewList.value, ...page.reviews] : page.reviews
    reviewCursor.value = page.nextCursor
    reviewCount.value = page.stats.count
    reviewPaged.value = more
  } catch {
    // лента отзывов не критична для сводки — обновится на следующем опросе
  }
}

async function removeReview(review: Review) {
  if (reviewConfirm.value !== review.id) {
    reviewConfirm.value = review.id
    return
  }
  reviewBusy.value = review.id
  reviewError.value = ''
  try {
    await deleteReview({ id: review.id, createdAt: review.createdAt, key: key.value })
    reviewList.value = reviewList.value.filter((r) => r.id !== review.id)
    reviewCount.value = Math.max(0, reviewCount.value - 1)
  } catch (failure) {
    if (failure instanceof ApiError && failure.status === 404) {
      reviewList.value = reviewList.value.filter((r) => r.id !== review.id)
    } else {
      reviewError.value = 'Не удалось удалить — попробуй ещё раз'
    }
  } finally {
    reviewBusy.value = ''
    reviewConfirm.value = ''
  }
}

async function load() {
  clearTimeout(timer)
  if (!key.value) return
  loading.value = true
  // Догруженные страницы опрос не перетирает.
  if (!reviewPaged.value) void loadReviews()
  try {
    const next = await fetchSummary({ key: key.value, ...range() })
    const ids = next.recent.map(eventId)
    fresh.value = known.size ? new Set(ids.filter((id) => !known.has(id))) : new Set()
    known = new Set(ids)
    summary.value = next
    error.value = ''
  } catch (failure) {
    if (failure instanceof ApiError && failure.status === 401) {
      error.value = 'Ключ не подходит'
      key.value = ''
      localStorage.removeItem(KEY_STORAGE)
      summary.value = null
      return
    }
    error.value =
      failure instanceof ApiError && failure.status === 503
        ? 'Аналитика ещё не включена на этом стенде'
        : 'Не удалось обновить — пробуем снова'
  } finally {
    loading.value = false
  }
  schedule()
}

function schedule() {
  clearTimeout(timer)
  if (document.visibilityState === 'visible') timer = setTimeout(load, POLL_MS)
}

function submitKey() {
  const value = keyDraft.value.trim()
  if (!value) return
  key.value = value
  localStorage.setItem(KEY_STORAGE, value)
  known = new Set()
  void load()
}

function forget() {
  clearTimeout(timer)
  localStorage.removeItem(KEY_STORAGE)
  key.value = ''
  keyDraft.value = ''
  summary.value = null
}

watch(period, () => {
  known = new Set()
  void load()
})

function onVisibility() {
  if (document.visibilityState === 'visible') void load()
  else clearTimeout(timer)
}

function useKey(value: string) {
  key.value = value
  keyDraft.value = value
  known = new Set()
  void load()
}

// Пока страница гидрируется, Nuxt держит маршрут без query и возвращает настоящий
// уже после монтирования — поэтому ключ из ссылки ловим наблюдателем, а не в onMounted.
const router = useRouter()
watch(
  () => router.currentRoute.value.query.key,
  (fromUrl) => {
    if (!import.meta.client || typeof fromUrl !== 'string' || !fromUrl) return
    localStorage.setItem(KEY_STORAGE, fromUrl)
    // ключ не должен оставаться в адресной строке и истории
    void router.replace({ query: {} })
    if (fromUrl !== key.value) useKey(fromUrl)
  },
  { immediate: true },
)

onMounted(() => {
  document.addEventListener('visibilitychange', onVisibility)
  const stored = localStorage.getItem(KEY_STORAGE)
  if (stored && !key.value) useKey(stored)
})

onBeforeUnmount(() => {
  clearTimeout(timer)
  document.removeEventListener('visibilitychange', onVisibility)
})

const number = new Intl.NumberFormat('ru-RU')
const fmt = (value: number) => number.format(value)

const kpis = computed(() => {
  const s = summary.value
  if (!s) return []
  const n = (name: string) => s.byName[name] ?? 0
  return [
    { label: 'Посетители', value: s.visitors },
    { label: 'Вошедшие', value: s.users },
    { label: 'Регистрации', value: n('register_done') },
    { label: 'Ответы', value: n('speak_finish') },
    { label: 'Разборы', value: n('check_done') },
    { label: 'Подписки', value: n('subscription_activated') },
  ]
})

const funnels = computed(() =>
  FUNNELS.map((f) => {
    const steps = summary.value?.funnels[f.id] ?? []
    const top = steps[0]?.visitors ?? 0
    return {
      ...f,
      steps: steps.map((step, i) => {
        const prev = i ? steps[i - 1]!.visitors : step.visitors
        return {
          ...step,
          label: EVENT_LABELS[step.step] ?? step.step,
          width: top ? Math.max(2, (step.visitors / top) * 100) : 0,
          conversion: i && prev ? Math.round((step.visitors / prev) * 100) : null,
        }
      }),
      total: top && steps.length ? Math.round((steps[steps.length - 1]!.visitors / top) * 100) : 0,
    }
  }),
)

function ranked(map: Record<string, number>, labels: Record<string, string> = {}) {
  const entries = Object.entries(map).sort((a, b) => b[1] - a[1])
  const total = entries.reduce((sum, [, v]) => sum + v, 0)
  return entries.slice(0, 10).map(([id, value]) => ({
    id,
    label: labels[id] ?? (id || '—'),
    value,
    share: total ? Math.round((value / total) * 100) : 0,
  }))
}

const methods = computed(() => ranked(summary.value?.paymentMethods ?? {}, METHOD_LABELS))
const languages = computed(() => ranked(summary.value?.languages ?? {}))
const countries = computed(() => ranked(summary.value?.countries ?? {}))
const sources = computed(() => ranked(summary.value?.sources ?? {}, SOURCE_LABELS))
const events = computed(() => ranked(summary.value?.byName ?? {}, EVENT_LABELS).slice(0, 10))

const days = computed(() => {
  const list = summary.value?.byDay ?? []
  const peak = Math.max(1, ...list.map((d) => d.visitors))
  return list.map((d) => ({
    ...d,
    height: (d.visitors / peak) * 100,
    label: d.day.slice(5).split('-').reverse().join('.'),
  }))
})

const time = new Intl.DateTimeFormat('ru-RU', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
const dateTime = new Intl.DateTimeFormat('ru-RU', {
  day: '2-digit',
  month: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
})

function describe(e: RecentEvent): string {
  return Object.entries(e.props ?? {})
    .filter(([k]) => k !== 'path')
    .map(
      ([k, v]) =>
        `${PROP_LABELS[k] ?? k}: ${k === 'method' || k === 'payment_method' ? (METHOD_LABELS[String(v)] ?? v) : v}`,
    )
    .join(' · ')
}

const updatedAt = computed(() => (summary.value ? time.format(new Date(summary.value.generatedAt)) : ''))
</script>

<template>
  <main class="app-shell stats-shell">
    <div class="ambient ambient--one" />
    <div class="ambient ambient--two" />

    <header class="stats-head">
      <div>
        <p class="stats-kicker">ВСЛУХ · АНАЛИТИКА</p>
        <h1 class="stats-title">Что происходит на сайте</h1>
      </div>
      <div v-if="key" class="stats-controls">
        <div class="stats-periods" role="tablist">
          <button
            v-for="p in PERIODS"
            :key="p.id"
            type="button"
            role="tab"
            :aria-selected="period === p.id"
            :class="{ 'stats-period--active': period === p.id }"
            class="stats-period"
            @click="period = p.id"
          >
            {{ p.title }}
          </button>
        </div>
        <span class="stats-live" :class="{ 'stats-live--error': error }">
          <i aria-hidden="true" />{{ error || (updatedAt ? `обновлено в ${updatedAt}` : 'загружаем…') }}
        </span>
        <button type="button" class="stats-forget" @click="forget">Выйти</button>
      </div>
    </header>

    <form v-if="!key" class="stats-card stats-login" @submit.prevent="submitKey">
      <h2>Вход в аналитику</h2>
      <p>Введи ключ доступа — его выдаёт команда.</p>
      <input v-model="keyDraft" class="help-input" type="password" autocomplete="off" placeholder="Ключ" />
      <p v-if="error" class="help-error">{{ error }}</p>
      <button type="submit" class="help-submit">Открыть</button>
    </form>

    <template v-else-if="summary">
      <section class="stats-kpis">
        <div v-for="k in kpis" :key="k.label" class="stats-card stats-kpi">
          <span>{{ k.label }}</span>
          <strong>{{ fmt(k.value) }}</strong>
        </div>
      </section>

      <section class="stats-grid stats-grid--funnels">
        <article v-for="f in funnels" :key="f.id" class="stats-card">
          <header class="stats-card-head">
            <h2>{{ f.title }}</h2>
            <span v-if="f.steps.length">итог {{ f.total }}%</span>
          </header>
          <ol class="stats-funnel">
            <li v-for="s in f.steps" :key="s.step">
              <div class="stats-funnel-row">
                <span>{{ s.label }}</span>
                <strong>{{ fmt(s.visitors) }}</strong>
              </div>
              <div class="stats-bar"><i :style="{ width: `${s.width}%` }" /></div>
              <small v-if="s.conversion !== null">{{ s.conversion }}% от шага выше</small>
            </li>
          </ol>
        </article>
      </section>

      <section class="stats-grid">
        <article class="stats-card stats-card--wide">
          <header class="stats-card-head">
            <h2>Посетители по дням</h2>
          </header>
          <div class="stats-days">
            <div
              v-for="d in days"
              :key="d.day"
              class="stats-day"
              :title="`${d.visitors} посетителей · ${d.events} событий`"
            >
              <b>{{ d.visitors }}</b>
              <i :style="{ height: `${d.height}%` }" />
              <span>{{ d.label }}</span>
            </div>
          </div>
        </article>

        <article class="stats-card">
          <header class="stats-card-head"><h2>Частые действия</h2></header>
          <ul class="stats-list">
            <li v-for="row in events" :key="row.id">
              <span>{{ row.label }}</span><strong>{{ fmt(row.value) }}</strong>
            </li>
          </ul>
        </article>
      </section>

      <section class="stats-grid stats-grid--four">
        <article
          v-for="block in [
            { title: 'Откуда пришли', rows: sources, empty: 'Нет данных' },
            { title: 'Способы оплаты', rows: methods, empty: 'Ещё никто не выбирал' },
            { title: 'Языки', rows: languages, empty: 'Нет данных' },
            { title: 'Страны', rows: countries, empty: 'Нет данных' },
          ]"
          :key="block.title"
          class="stats-card"
        >
          <header class="stats-card-head">
            <h2>{{ block.title }}</h2>
          </header>
          <p v-if="!block.rows.length" class="stats-empty">{{ block.empty }}</p>
          <ul v-else class="stats-list stats-list--share">
            <li v-for="row in block.rows" :key="row.id">
              <span>{{ row.label }}</span>
              <div class="stats-bar"><i :style="{ width: `${row.share}%` }" /></div>
              <strong>{{ fmt(row.value) }}</strong>
            </li>
          </ul>
        </article>
      </section>

      <section class="stats-grid">
        <article class="stats-card stats-card--wide">
          <header class="stats-card-head">
            <h2>Прямой эфир</h2>
            <span>последние {{ summary.recent.length }}</span>
          </header>
          <p v-if="!summary.recent.length" class="stats-empty">Пока тихо</p>
          <TransitionGroup v-else tag="ul" name="stats-feed" class="stats-feed">
            <li
              v-for="e in summary.recent"
              :key="eventId(e)"
              :class="{ 'stats-feed--fresh': fresh.has(eventId(e)) }"
            >
              <time>{{ time.format(new Date(e.ts)) }}</time>
              <div>
                <strong>{{ EVENT_LABELS[e.name] ?? e.name }}</strong>
                <small v-if="describe(e)">{{ describe(e) }}</small>
              </div>
              <span class="stats-feed-who"
                >{{ e.who }}<template v-if="e.country"> · {{ e.country }}</template></span
              >
            </li>
          </TransitionGroup>
        </article>

        <article class="stats-card">
          <header class="stats-card-head">
            <h2>Поддержка</h2>
            <span>{{ summary.supportMessages.length }}</span>
          </header>
          <p v-if="!summary.supportMessages.length" class="stats-empty">Сообщений нет</p>
          <ul v-else class="stats-support">
            <li v-for="m in summary.supportMessages" :key="`${m.ts}-${m.email}-${m.telegram}`">
              <header>
                <strong>{{ m.name || 'Без имени' }}</strong>
                <time>{{ dateTime.format(new Date(m.ts)) }}</time>
              </header>
              <p>{{ m.message }}</p>
              <small>
                <template v-if="m.telegram">{{ m.telegram }}</template>
                <template v-if="m.telegram && m.email"> · </template>
                <template v-if="m.email">{{ m.email }}</template>
                <template v-if="m.path"> · {{ m.path }}</template>
              </small>
            </li>
          </ul>
        </article>
      </section>

      <section class="stats-grid stats-grid--single">
        <article class="stats-card">
          <header class="stats-card-head">
            <h2>Отзывы · модерация</h2>
            <span>{{ fmt(reviewCount) }}</span>
          </header>
          <p v-if="!reviewList.length" class="stats-empty">Отзывов нет</p>
          <ul v-else class="stats-support stats-reviews">
            <li v-for="r in reviewList" :key="r.id">
              <header>
                <strong>{{ r.name || 'Без имени' }}</strong>
                <span class="review-item-stars stats-review-stars" :aria-label="`${r.stars} из 5`">
                  <span v-for="v in 5" :key="v" :class="{ 'is-on': v <= r.stars }" aria-hidden="true">★</span>
                </span>
                <time
                  >{{ dateTime.format(new Date(r.createdAt))
                  }}<template v-if="r.locale"> · {{ r.locale }}</template></time
                >
              </header>
              <p v-if="r.text">{{ r.text }}</p>
              <button
                type="button"
                class="stats-review-delete"
                :class="{ 'stats-review-delete--confirm': reviewConfirm === r.id }"
                :disabled="reviewBusy === r.id"
                @click="removeReview(r)"
                @blur="reviewConfirm === r.id && (reviewConfirm = '')"
              >
                {{ reviewBusy === r.id ? 'Удаляем…' : reviewConfirm === r.id ? 'Точно удалить?' : 'Удалить' }}
              </button>
            </li>
          </ul>
          <p v-if="reviewError" class="stats-empty stats-review-error">{{ reviewError }}</p>
          <button
            v-if="reviewCursor"
            type="button"
            class="stats-forget stats-reviews-more"
            @click="loadReviews(true)"
          >
            Показать ещё
          </button>
        </article>
      </section>
    </template>

    <p v-else class="stats-empty stats-loading">{{ error || 'Загружаем сводку…' }}</p>
  </main>
</template>
