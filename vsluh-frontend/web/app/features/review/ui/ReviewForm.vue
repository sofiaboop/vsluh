<script setup lang="ts">
import { ApiError } from '~/shared/api/apiInstance'
import { fetchReviewed, postReview, REVIEW_MAX_STARS, REVIEW_MAX_TEXT } from '~/shared/api/reviews'
import { track } from '~/shared/lib/analytics'

/**
 * Отзыв после разбора: 0–5 звёзд и необязательный текст. Один разбор — один отзыв:
 * отправленный запоминаем в браузере и сверяем с сервером, чтобы форма не всплывала повторно.
 */
const props = defineProps<{ checkId: string }>()

const { t, locale } = useI18n()
const localePath = useLocalePath()

const STORAGE_KEY = 'vsluh_reviewed'
type FormState = 'checking' | 'form' | 'sending' | 'done' | 'error'

const state = ref<FormState>('checking')
const stars = ref<number | null>(null)
const hovered = ref<number | null>(null)
const text = ref('')
const errorKey = ref('')

const shown = computed(() => hovered.value ?? stars.value ?? 0)
const textLength = computed(() => text.value.trim().length)
const textTooLong = computed(() => textLength.value > REVIEW_MAX_TEXT)
const canSend = computed(
  () => stars.value !== null && !textTooLong.value && (state.value === 'form' || state.value === 'error'),
)

function rememberedIds(): string[] {
  try {
    const parsed = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? '[]')
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

function remember(id: string) {
  // Последних полсотни разборов достаточно: старые формы уже не откроются.
  const ids = [id, ...rememberedIds().filter((item) => item !== id)].slice(0, 50)
  localStorage.setItem(STORAGE_KEY, JSON.stringify(ids))
}

onMounted(async () => {
  if (rememberedIds().includes(props.checkId)) {
    state.value = 'done'
    return
  }
  try {
    if (await fetchReviewed(props.checkId)) {
      remember(props.checkId)
      state.value = 'done'
      return
    }
  } catch {
    // Сервер не ответил — показываем форму: повтор всё равно отсечёт 409.
  }
  state.value = 'form'
  track('review_open', { check: props.checkId })
})

/** Повторное нажатие на выбранную звезду ставит ноль. */
function pick(value: number) {
  stars.value = stars.value === value ? 0 : value
  track('review_star', { stars: stars.value })
}

async function send() {
  if (!canSend.value || stars.value === null) return
  state.value = 'sending'
  errorKey.value = ''
  try {
    await postReview({
      checkId: props.checkId,
      stars: stars.value,
      text: text.value.trim(),
      locale: locale.value,
    })
    remember(props.checkId)
    state.value = 'done'
    track('review_submit', {
      stars: stars.value,
      with_text: textLength.value > 0,
    })
  } catch (error) {
    const status = error instanceof ApiError ? error.status : 0
    if (status === 409) {
      remember(props.checkId)
      state.value = 'done'
      return
    }
    track('review_failed', { status })
    errorKey.value = status === 422 || status === 400 ? 'review.errorInvalid' : 'review.errorNetwork'
    state.value = 'error'
  }
}
</script>

<template>
  <section v-if="state !== 'checking'" class="review-card" :aria-label="t('review.title')">
    <template v-if="state === 'done'">
      <strong class="review-card-title">{{ t('review.thanksTitle') }}</strong>
      <p class="review-card-text">{{ t('review.thanksText') }}</p>
      <NuxtLink class="review-card-link" :to="localePath('/reviews')">{{ t('review.allLink') }}</NuxtLink>
    </template>

    <form v-else @submit.prevent="send">
      <strong class="review-card-title">{{ t('review.title') }}</strong>
      <p class="review-card-text">{{ t('review.lead') }}</p>

      <div
        class="review-stars"
        role="radiogroup"
        :aria-label="t('review.starsLabel')"
        @mouseleave="hovered = null"
      >
        <button
          v-for="value in REVIEW_MAX_STARS"
          :key="value"
          type="button"
          role="radio"
          class="review-star"
          :class="{ 'is-on': value <= shown }"
          :aria-checked="stars === value"
          :aria-label="t('review.starN', { n: value })"
          @mouseenter="hovered = value"
          @click="pick(value)"
        >
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path d="M12 2.8l2.7 5.6 6.1.9-4.4 4.3 1 6.1L12 16.8l-5.4 2.9 1-6.1-4.4-4.3 6.1-.9z" />
          </svg>
        </button>
      </div>
      <p class="review-stars-caption" aria-live="polite">
        {{
          stars === null ? t('review.starsHint') : t('review.starsValue', { n: stars, max: REVIEW_MAX_STARS })
        }}
      </p>

      <label class="review-field">
        <span>{{ t('review.textLabel') }}</span>
        <textarea
          v-model="text"
          rows="3"
          :maxlength="REVIEW_MAX_TEXT"
          :placeholder="t('review.textPlaceholder')"
        />
        <small :class="{ 'is-over': textTooLong }">{{ textLength }} / {{ REVIEW_MAX_TEXT }}</small>
      </label>

      <p v-if="state === 'error'" class="review-error" role="alert">
        {{ t(errorKey) }}
      </p>

      <button class="review-submit" type="submit" :disabled="!canSend">
        {{ state === 'sending' ? t('review.sending') : t('review.submit') }}
      </button>
    </form>
  </section>
</template>
