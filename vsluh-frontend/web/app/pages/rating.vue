<script setup lang="ts">
import { fetchLeaderboard, type Board, type BoardRow } from '~/shared/api/tasks'
import { track } from '~/shared/lib/analytics'

const { t, locale } = useI18n()
const localePath = useLocalePath()
const { isAuthenticated, sessionRestoring, openAuth } = useAuth()
const features = useFeatures()

useSeoMeta({
  title: () => t('rating.metaTitle'),
  description: () => t('rating.metaDescription'),
  ogTitle: () => t('rating.metaTitle'),
  ogDescription: () => t('rating.metaDescription'),
  twitterTitle: () => t('rating.metaTitle'),
  twitterDescription: () => t('rating.metaDescription'),
})

type Period = 'all' | 'today'
const period = ref<Period>('all')
const board = ref<Board | null>(null)
const loading = ref(true)
const failed = ref(false)

const number = computed(() => new Intl.NumberFormat(locale.value))

/** Лидеры, разделитель и соседи — как в макете; если зритель среди лидеров, хвоста нет. */
const rows = computed<Array<BoardRow | 'gap'>>(() => {
  const b = board.value
  if (!b) return []
  if (!b.around.length) return b.top
  const first = b.around[0]!.place
  const last = b.top.at(-1)?.place ?? 0
  return first > last + 1 ? [...b.top, 'gap', ...b.around] : [...b.top, ...b.around]
})

async function load() {
  loading.value = true
  failed.value = false
  try {
    board.value = await fetchLeaderboard(period.value)
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

function choose(next: Period) {
  if (period.value === next) return
  period.value = next
  track('rating_period', { period: next })
  void load()
}

function join() {
  track('rating_join')
  openAuth('register')
}

// Пока поднимается сессия, ждём: иначе вошедший увидит рейтинг без своего места.
watch(
  [isAuthenticated, sessionRestoring],
  ([, restoring]) => {
    if (!restoring) void load()
  },
  { immediate: true },
)

onMounted(() => track('rating_open', { authed: isAuthenticated.value }))
</script>

<template>
  <div class="screen screen--account screen--rating">
    <section class="content account-content">
      <p class="account-kicker">{{ t('rating.kicker') }}</p>
      <h1 class="account-title">{{ t('rating.title') }}</h1>
      <p class="account-lead">{{ t('rating.lead') }}</p>

      <div class="account-card rating-card">
        <div class="rating-head">
          <div v-if="board?.me" class="rating-place">
            <span class="account-kicker">{{ t('rating.yourPlace') }}</span>
            <div class="rating-place-row">
              <strong>{{ board.me.place }}</strong>
              <small>{{ t('rating.of', { total: number.format(board.total) }, board.total) }}</small>
            </div>
          </div>
          <div v-else class="rating-place">
            <span class="account-kicker">{{ t('rating.participants') }}</span>
            <div class="rating-place-row">
              <strong>{{ board ? number.format(board.total) : '—' }}</strong>
              <small v-if="features.auth && !isAuthenticated">
                <button class="rating-join" type="button" @click="join">{{ t('rating.join') }}</button>
              </small>
              <small v-else-if="board?.hidden">
                <NuxtLink class="rating-join" :to="localePath('/profile')">{{ t('rating.hidden') }}</NuxtLink>
              </small>
            </div>
          </div>

          <div class="segmented rating-filters" role="tablist">
            <button
              :aria-selected="period === 'all'"
              class="segmented-item"
              :class="{ 'segmented-item--active': period === 'all' }"
              role="tab"
              type="button"
              @click="choose('all')"
            >
              {{ t('rating.all') }}
            </button>
            <button
              :aria-selected="period === 'today'"
              class="segmented-item"
              :class="{ 'segmented-item--active': period === 'today' }"
              role="tab"
              type="button"
              @click="choose('today')"
            >
              {{ t('rating.today') }}
            </button>
          </div>
        </div>

        <div class="rating-table" :aria-busy="loading" role="table">
          <div class="rating-row rating-row--head" role="row">
            <span role="columnheader">{{ t('rating.place') }}</span>
            <span role="columnheader">{{ t('rating.member') }}</span>
            <span role="columnheader">{{ t('rating.attempts') }}</span>
          </div>
          <p v-if="failed" class="rating-empty" role="alert">{{ t('rating.failed') }}</p>
          <p v-else-if="!loading && !rows.length" class="rating-empty">{{ t('rating.empty') }}</p>
          <template v-for="row in rows" :key="row === 'gap' ? 'gap' : row.place">
            <div v-if="row === 'gap'" aria-hidden="true" class="rating-gap">• • •</div>
            <div v-else class="rating-row" :class="{ 'rating-row--own': row.me }" role="row">
              <strong role="cell">{{ row.place }}</strong>
              <span class="rating-member" role="cell">
                <span aria-hidden="true" class="rating-avatar">{{ row.initials || '?' }}</span>
                <strong>{{
                  row.me ? t('rating.you', { name: row.name }) : row.name || t('rating.anonymous')
                }}</strong>
              </span>
              <span role="cell">{{ number.format(row.attempts) }}</span>
            </div>
          </template>
        </div>
      </div>
    </section>
  </div>
</template>
