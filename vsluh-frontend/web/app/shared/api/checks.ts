import { apiFetch } from '~/shared/api/apiInstance'

export interface FillerWord {
  word: string
  count: number
}

export interface CheckMetrics {
  durationSec: number
  speechSec: number
  /** Сколько секунд записи ушло в тишину: молчание в начале, середине и хвосте. */
  silenceSec: number
  wordCount: number
  uniqueWords: number
  wordsPerMin: number
  fillerCount: number
  fillerWords: FillerWord[]
  repeatCount: number
  longPauses: number
  longestPause: number
}

export interface Check {
  id: string
  createdAt: number
  topicId: string
  topicLabel: string
  mode: string
  transcript: string
  metrics: CheckMetrics
  /** Связный совет текстовой модели. Пустой, когда модель недоступна. */
  advice: string
  /** Совет модели ещё готовится: его просят отдельным запросом. */
  advicePending: boolean
  /** Коды коротких рекомендаций по правилам: ключи переводов analysis.tips.*. */
  tips: string[]
  audioUrl: string
}

export interface DailyPoint {
  date: string
  checks: number
  speechSec: number
  wordsPerMin: number
  fillerCount: number
}

export interface Stats {
  totalChecks: number
  totalSpeechSec: number
  totalWords: number
  totalFillers: number
  avgWordsPerMin: number
  avgFillersPerCheck: number
  streakDays: number
  topFillers: FillerWord[]
  daily: DailyPoint[]
}

interface MetricsPayload {
  duration_sec: number
  speech_sec: number
  silence_sec: number
  word_count: number
  unique_words: number
  words_per_min: number
  filler_count: number
  filler_words: FillerWord[] | null
  repeat_count: number
  long_pauses: number
  longest_pause: number
}

interface CheckPayload {
  id: string
  created_at: number
  topic_id: string
  topic_label: string
  mode: string
  transcript: string
  metrics: MetricsPayload
  advice: string
  advice_pending?: boolean
  tips: string[] | null
  audio_url?: string
}

interface StatsPayload {
  total_checks: number
  total_speech_sec: number
  total_words: number
  total_fillers: number
  avg_words_per_min: number
  avg_fillers_per_check: number
  streak_days: number
  top_fillers: FillerWord[] | null
  daily: DailyPoint[] | null
}

function toCheck(payload: CheckPayload): Check {
  return {
    id: payload.id,
    createdAt: payload.created_at,
    topicId: payload.topic_id,
    topicLabel: payload.topic_label,
    mode: payload.mode,
    transcript: payload.transcript,
    advice: payload.advice ?? '',
    advicePending: payload.advice_pending ?? false,
    tips: payload.tips ?? [],
    audioUrl: payload.audio_url ?? '',
    metrics: {
      durationSec: payload.metrics.duration_sec,
      speechSec: payload.metrics.speech_sec,
      silenceSec: payload.metrics.silence_sec ?? 0,
      wordCount: payload.metrics.word_count,
      uniqueWords: payload.metrics.unique_words,
      wordsPerMin: payload.metrics.words_per_min,
      fillerCount: payload.metrics.filler_count,
      fillerWords: payload.metrics.filler_words ?? [],
      repeatCount: payload.metrics.repeat_count,
      longPauses: payload.metrics.long_pauses,
      longestPause: payload.metrics.longest_pause,
    },
  }
}

/** Отправляет запись на разбор. Кредит списывает бэкенд, остаток приходит в ответе. */
export async function createCheck(input: {
  audioBase64: string
  format: string
  topicId: string
  topicLabel: string
  mode: string
  durationSec: number
  language: string
  live?: LiveTranscript | null
}): Promise<{ check: Check; balance: Balance }> {
  const payload = await apiFetch<{ check: CheckPayload } & BalancePayload>('/v1/checks', {
    method: 'POST',
    body: JSON.stringify({
      audio_base64: input.audioBase64,
      format: input.format,
      topic_id: input.topicId,
      topic_label: input.topicLabel,
      mode: input.mode,
      duration_sec: input.durationSec,
      language: input.language,
      ...(input.live
        ? {
            segments_session_id: input.live.sessionId,
            segments_count: input.live.count,
            final_segment_base64: input.live.finalBase64,
            final_segment_offset_sec: input.live.finalOffsetSec,
          }
        : {}),
    }),
  })
  return { check: toCheck(payload.check), balance: toBalance(payload) }
}

export interface Balance {
  credits: number
  dailyLeft?: number
  analysesLeft?: number
}

interface BalancePayload {
  credits: number
  daily_left?: number
  analyses_left?: number
}

function toBalance(payload: BalancePayload): Balance {
  return { credits: payload.credits, dailyLeft: payload.daily_left, analysesLeft: payload.analyses_left }
}

/** Куски, распознанные во время ответа: к концу записи остаётся распознать только хвост. */
export interface LiveTranscript {
  sessionId: string
  count: number
  finalBase64: string
  finalOffsetSec: number
}

export async function uploadSegment(input: {
  sessionId: string
  index: number
  offsetSec: number
  audioBase64: string
  language: string
}): Promise<void> {
  await apiFetch<{ index: number; text: string }>('/v1/checks/segments', {
    method: 'POST',
    body: JSON.stringify({
      session_id: input.sessionId,
      index: input.index,
      offset_sec: input.offsetSec,
      format: 'wav',
      audio_base64: input.audioBase64,
      language: input.language,
    }),
  })
}

/**
 * Совет модели приходит отдельным запросом: разбор показываем сразу,
 * а совет дописываем, когда он готов. 503 — модель недоступна, остаются подсказки по правилам.
 */
export async function fetchAdvice(id: string, language: string): Promise<string> {
  const payload = await apiFetch<{ advice: string }>(`/v1/checks/${id}/advice`, {
    method: 'POST',
    body: JSON.stringify({ language }),
  })
  return payload.advice ?? ''
}

export async function fetchChecks(cursor = ''): Promise<{ checks: Check[]; nextCursor: string }> {
  const query = cursor ? `?cursor=${encodeURIComponent(cursor)}` : ''
  const payload = await apiFetch<{ checks: CheckPayload[]; next_cursor: string }>(
    `/v1/checks${query}`,
  )
  return { checks: payload.checks.map(toCheck), nextCursor: payload.next_cursor ?? '' }
}

export async function fetchCheck(id: string): Promise<Check> {
  const payload = await apiFetch<{ check: CheckPayload }>(`/v1/checks/${id}`)
  return toCheck(payload.check)
}

export async function fetchStats(): Promise<Stats> {
  const payload = await apiFetch<{ stats: StatsPayload }>('/v1/stats')
  return {
    totalChecks: payload.stats.total_checks,
    totalSpeechSec: payload.stats.total_speech_sec,
    totalWords: payload.stats.total_words,
    totalFillers: payload.stats.total_fillers ?? 0,
    avgWordsPerMin: payload.stats.avg_words_per_min,
    avgFillersPerCheck: payload.stats.avg_fillers_per_check ?? 0,
    streakDays: payload.stats.streak_days,
    topFillers: payload.stats.top_fillers ?? [],
    daily: payload.stats.daily ?? [],
  }
}
