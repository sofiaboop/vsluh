import { apiFetch } from '~/shared/api/apiInstance'

/** Ограничения отзыва — те же держит бэкенд (common/domain/review.go). */
export const REVIEW_MAX_STARS = 5
export const REVIEW_MAX_TEXT = 1000

export interface Review {
  id: string
  name: string
  stars: number
  text: string
  locale: string
  createdAt: number
}

export interface ReviewStats {
  count: number
  average: number
  /** breakdown[i] — сколько отзывов с i звёздами. */
  breakdown: number[]
}

export interface ReviewPage {
  reviews: Review[]
  nextCursor: string
  stats: ReviewStats
}

interface ReviewPayload {
  id: string
  name: string
  stars: number
  text?: string
  locale?: string
  created_at: number
}

interface ReviewPagePayload {
  reviews: ReviewPayload[] | null
  next_cursor: string
  stats: { count: number; average: number; breakdown: number[] | null }
}

function toReview(p: ReviewPayload): Review {
  return {
    id: p.id,
    name: p.name,
    stars: p.stars,
    text: p.text ?? '',
    locale: p.locale ?? '',
    createdAt: p.created_at,
  }
}

export async function fetchReviews(cursor = ''): Promise<ReviewPage> {
  const query = cursor ? `?cursor=${encodeURIComponent(cursor)}` : ''
  const p = await apiFetch<ReviewPagePayload>(`/v1/reviews${query}`)
  return {
    reviews: (p.reviews ?? []).map(toReview),
    nextCursor: p.next_cursor,
    stats: {
      count: p.stats.count,
      average: p.stats.average,
      breakdown: p.stats.breakdown ?? Array(REVIEW_MAX_STARS + 1).fill(0),
    },
  }
}

export async function postReview(input: {
  checkId: string
  stars: number
  text: string
  locale: string
}): Promise<Review> {
  const p = await apiFetch<{ review: ReviewPayload }>('/v1/reviews', {
    method: 'POST',
    body: JSON.stringify({
      check_id: input.checkId,
      stars: input.stars,
      text: input.text,
      locale: input.locale,
    }),
  })
  return toReview(p.review)
}

export async function fetchReviewed(checkId: string): Promise<boolean> {
  const p = await apiFetch<{ reviewed: boolean }>(`/v1/reviews/mine?check_id=${encodeURIComponent(checkId)}`)
  return p.reviewed
}

/** Модерация из дашборда: снимает отзыв с ленты по ключу аналитики. */
export async function deleteReview(input: { id: string; createdAt: number; key: string }): Promise<void> {
  const query = new URLSearchParams({ key: input.key, created_at: String(input.createdAt) })
  await apiFetch(`/v1/reviews/${encodeURIComponent(input.id)}?${query}`, { method: 'DELETE' })
}
