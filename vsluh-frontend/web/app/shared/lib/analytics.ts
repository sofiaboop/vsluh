import { getAuthToken } from '~/shared/lib/authToken'

/**
 * Продуктовая аналитика: события копятся в очереди и уходят пачкой в POST /v1/events.
 * Никаких сторонних счётчиков — всё пишется в нашу DynamoDB и видно на /stats.
 */
export type EventProps = Record<string, string | number | boolean>

interface QueuedEvent {
  name: string
  ts: number
  path: string
  props?: EventProps
}

const ANON_KEY = 'vsluh_anon'
const SESSION_KEY = 'vsluh_session'
const FLUSH_MS = 2500
const BATCH = 40

let endpoint = ''
let lang = ''
let queue: QueuedEvent[] = []
let timer: ReturnType<typeof setTimeout> | undefined

function randomId(): string {
  if (typeof crypto !== 'undefined' && 'randomUUID' in crypto) return crypto.randomUUID()
  return `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 12)}`
}

function storedId(storage: Storage | undefined, key: string): string {
  try {
    const saved = storage?.getItem(key)
    if (saved && /^[A-Za-z0-9-]{8,64}$/.test(saved)) return saved
    const id = randomId()
    storage?.setItem(key, id)
    return id
  } catch {
    // приватный режим Safari бросает на записи — живём с идентификатором на вкладку
    return randomId()
  }
}

let anonId = ''
let sessionId = ''

/** Вызывается плагином один раз на клиенте. */
export function initAnalytics(apiUrl: string) {
  if (!apiUrl || typeof window === 'undefined') return
  endpoint = `${apiUrl}/v1/events`
  anonId = storedId(window.localStorage, ANON_KEY)
  sessionId = storedId(window.sessionStorage, SESSION_KEY)
  window.addEventListener('visibilitychange', () => {
    if (document.visibilityState === 'hidden') flush()
  })
  window.addEventListener('pagehide', () => flush())
}

export function setAnalyticsLang(code: string) {
  lang = code
}

export function track(name: string, props?: EventProps) {
  if (typeof window === 'undefined') return
  queue.push({ name, ts: Date.now(), path: location.pathname.slice(0, 200), props })
  if (queue.length >= BATCH) flush()
  else if (!timer) timer = setTimeout(flush, FLUSH_MS)
}

/** keepalive доносит пачку даже при закрытии вкладки, а заголовок с токеном sendBeacon не умеет. */
export function flush() {
  clearTimeout(timer)
  timer = undefined
  if (!endpoint || !queue.length) return
  const events = queue.splice(0, 50)
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  const token = getAuthToken()
  if (token) headers.Authorization = `Bearer ${token}`
  void fetch(endpoint, {
    method: 'POST',
    keepalive: true,
    headers,
    body: JSON.stringify({
      anon_id: anonId,
      session_id: sessionId,
      lang,
      referrer: document.referrer.slice(0, 200),
      events,
    }),
  }).catch(() => {
    // аналитика не должна мешать практике — потерянная пачка не повод для ошибки
  })
  if (queue.length) timer = setTimeout(flush, FLUSH_MS)
}
