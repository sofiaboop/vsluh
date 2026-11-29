<script setup lang="ts">
import { fetchReviews, REVIEW_MAX_STARS, type Review, type ReviewStats } from '~/shared/api/reviews'
import { track } from '~/shared/lib/analytics'

const { t, locale } = useI18n()
const localePath = useLocalePath()

useSeoMeta({
  title: () => t('reviews.metaTitle'),
  description: () => t('reviews.metaDescription'),
  ogTitle: () => t('reviews.metaTitle'),
  ogDescription: () => t('reviews.metaDescription'),
  twitterTitle: () => t('reviews.metaTitle'),
  twitterDescription: () => t('reviews.metaDescription'),
})

const reviews = ref<Review[]>([])
const stats = ref<ReviewStats | null>(null)
const cursor = ref('')
const loading = ref(true)
const failed = ref(false)

/** Строки раскладки — от пяти звёзд к нулю, доля от общего числа отзывов. */
const breakdown = computed(() => {
  const s = stats.value
  if (!s) return []
  return Array.from({ length: REVIEW_MAX_STARS + 1 }, (_, i) => REVIEW_MAX_STARS - i).map((value) => {
    const count = s.breakdown[value] ?? 0
    return {
      value,
      count,
      share: s.count ? Math.round((count / s.count) * 100) : 0,
    }
  })
})

const dateFormat = computed(
  () =>
    new Intl.DateTimeFormat(locale.value, {
      day: 'numeric',
      month: 'long',
      year: 'numeric',
    }),
)

async function load(reset = false) {
  loading.value = true
  failed.value = false
  try {
    const page = await fetchReviews(reset ? '' : cursor.value)
    reviews.value = reset ? page.reviews : [...reviews.value, ...page.reviews]
    stats.value = page.stats
    cursor.value = page.nextCursor
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

function more() {
  track('reviews_more', { shown: reviews.value.length })
  void load()
}

onMounted(() => {
  track('reviews_open')
  void load(true)
})
</script>

<template>
  <div class="screen screen--account screen--reviews">
    <section class="content account-content reviews-content">
      <header class="plans-head reviews-head">
        <span class="account-kicker">{{ t('reviews.kicker') }}</span>
        <h1 class="account-title plans-title">{{ t('reviews.title') }}</h1>
        <p class="account-lead plans-lead">{{ t('reviews.lead') }}</p>
      </header>

      <!-- Загрузка первой страницы стоит выше ошибки и пустого списка -->
      <p v-if="loading && !stats" class="analysis-pending" role="status">
        {{ t('reviews.loading') }}
      </p>

      <div v-else-if="failed && !stats" class="analysis-auth-callout">
        <p>{{ t('reviews.error') }}</p>
        <button type="button" @click="load(true)">
          {{ t('credits.retry') }}
        </button>
      </div>

      <div v-else-if="stats && !stats.count" class="analysis-auth-callout">
        <strong>{{ t('reviews.emptyTitle') }}</strong>
        <p>{{ t('reviews.emptyText') }}</p>
        <NuxtLink class="reviews-cta" :to="localePath('/')">{{ t('reviews.cta') }}</NuxtLink>
      </div>

      <template v-else-if="stats">
        <div class="reviews-summary">
          <div class="reviews-score">
            <strong>{{
              stats.average.toLocaleString(locale, {
                minimumFractionDigits: 1,
                maximumFractionDigits: 1,
              })
            }}</strong>
            <span
              class="reviews-score-stars"
              :aria-label="
                t('review.starsValue', {
                  n: stats.average,
                  max: REVIEW_MAX_STARS,
                })
              "
            >
              <span
                v-for="value in REVIEW_MAX_STARS"
                :key="value"
                :class="{ 'is-on': value <= Math.round(stats.average) }"
                aria-hidden="true"
                >★</span
              >
            </span>
            <span class="reviews-score-count">{{ t('reviews.count', stats.count) }}</span>
          </div>

          <ul class="reviews-bars">
            <li v-for="row in breakdown" :key="row.value">
              <span class="reviews-bar-label">{{ row.value }} ★</span>
              <span class="reviews-bar"><span :style="{ width: `${row.share}%` }" /></span>
              <span class="reviews-bar-count">{{ row.count }}</span>
            </li>
          </ul>
        </div>

        <ul class="reviews-list">
          <li v-for="review in reviews" :key="review.id" class="review-item">
            <div class="review-item-head">
              <span class="review-item-avatar" aria-hidden="true">{{
                (review.name || t('reviews.anonymous')).charAt(0)
              }}</span>
              <div class="review-item-meta">
                <strong>{{ review.name || t('reviews.anonymous') }}</strong>
                <time :datetime="new Date(review.createdAt).toISOString()">{{
                  dateFormat.format(review.createdAt)
                }}</time>
              </div>
              <span
                class="review-item-stars"
                :aria-label="
                  t('review.starsValue', {
                    n: review.stars,
                    max: REVIEW_MAX_STARS,
                  })
                "
              >
                <span
                  v-for="value in REVIEW_MAX_STARS"
                  :key="value"
                  :class="{ 'is-on': value <= review.stars }"
                  aria-hidden="true"
                  >★</span
                >
              </span>
            </div>
            <p v-if="review.text" class="review-item-text" :lang="review.locale || undefined">
              {{ review.text }}
            </p>
          </li>
        </ul>

        <p v-if="failed" class="review-error" role="alert">
          {{ t('reviews.error') }}
        </p>
        <button v-if="cursor" class="reviews-more" type="button" :disabled="loading" @click="more">
          {{ loading ? t('reviews.loading') : t('reviews.more') }}
        </button>
      </template>
    </section>
  </div>
</template>
