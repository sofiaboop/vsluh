import {
  isRecordingSupported,
  openMicrophone,
  recordStream,
  toBase64,
  type Recording,
} from '~/shared/lib/audioRecorder'
import { ApiError } from '~/shared/api/apiInstance'
import { uploadSegment, type LiveTranscript } from '~/shared/api/checks'
import { startLiveTap, type LiveSegment, type LiveTap } from '~/shared/lib/liveAudio'
import { track } from '~/shared/lib/analytics'

/** idle — микрофон не открывали, denied — доступ не дали, error — не смогли записать. */
export type RecorderState = 'idle' | 'ready' | 'recording' | 'denied' | 'unsupported' | 'error'

/** Почему микрофон не открылся: доступ закрыт или устройства нет вовсе. */
export type MicProblem = 'denied' | 'missing'

// Поток и запись живут вне компонента: экран ответа размонтируется раньше,
// чем запись успевает закрыться и уехать на разбор.
let stream: MediaStream | null = null
let session: { stop: () => Promise<Recording> } | null = null
let recording: Recording | null = null
// Остановка записи асинхронная: экран разбора открывается раньше, чем
// MediaRecorder отдаёт последний кусок, и должен дождаться именно его.
let stopping: Promise<void> | null = null

// Живой отвод: уровни для волны и куски для распознавания на лету.
let tap: LiveTap | null = null
interface LiveRun {
  sessionId: string
  language: string
  uploads: Promise<boolean>[]
  count: number
  broken: boolean
  tail: LiveSegment | null
}
let live: LiveRun | null = null

function streamUsable(media: MediaStream): boolean {
  const tracks = media.getAudioTracks()
  return (
    tracks.length > 0 && tracks.every((track) => track.readyState === 'live' && !track.muted && track.enabled)
  )
}

function watchMute(media: MediaStream) {
  for (const audio of media.getAudioTracks()) {
    audio.addEventListener('mute', () => {
      if (session) track('mic_muted')
    })
  }
}

function newSessionId(): string {
  if ('randomUUID' in crypto) return crypto.randomUUID()
  return `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 12)}`
}

function sendSegment(run: LiveRun, segment: LiveSegment) {
  if (run.broken) return
  run.count = segment.index + 1
  run.uploads.push(
    toBase64(segment.wav)
      .then((audioBase64) =>
        uploadSegment({
          sessionId: run.sessionId,
          index: segment.index,
          offsetSec: segment.offsetSec,
          audioBase64,
          language: run.language,
        }),
      )
      .then(() => true)
      .catch((error) => {
        // Кусок потерян — разбор распознает запись целиком, как раньше.
        run.broken = true
        track('segment_failed', { status: error instanceof ApiError ? error.status : 0 })
        return false
      }),
  )
}

/** Громкость микрофона 0..1 для волны за таймером; 0, когда запись не идёт. */
export function micLevel(): number {
  return tap?.level() ?? 0
}

export function useRecorder() {
  const state = useState<RecorderState>('recorder-state', () => 'idle')
  const problem = useState<MicProblem | null>('recorder-problem', () => null)

  /** Спрашивает доступ к микрофону заранее — до начала отсчёта времени ответа. */
  async function prepare(): Promise<boolean> {
    if (!isRecordingSupported()) {
      state.value = 'unsupported'
      track('mic_unsupported')
      return false
    }
    if (stream && streamUsable(stream)) {
      state.value = 'ready'
      return true
    }
    if (stream) {
      // Safari глушит дорожку, пока вкладка в фоне или микрофон занят другим окном:
      // readyState остаётся «live», но в запись идёт тишина. Такую дорожку открываем заново.
      track('mic_reopen', { muted: stream.getAudioTracks().some((track) => track.muted) })
      stream.getTracks().forEach((track) => track.stop())
      stream = null
    }

    try {
      stream = await openMicrophone()
      watchMute(stream)
      state.value = 'ready'
      problem.value = null
      return true
    } catch (error) {
      // Отказ в доступе — обычный сценарий: практика продолжается без разбора.
      const name = error instanceof DOMException ? error.name : ''
      // «Разреши» показываем только на настоящий отказ; занятое, отключённое
      // или неподходящее устройство (NotFound, NotReadable, Abort…) — это «нет микрофона».
      problem.value = name === 'NotAllowedError' || name === 'SecurityError' || !name ? 'denied' : 'missing'
      state.value = 'denied'
      track('mic_denied', { reason: problem.value, error: name })
      return false
    }
  }

  /** segments: false — без живого распознавания: волна есть, куски никуда не уходят. */
  function start(options: { language?: string; segments?: boolean } = {}) {
    if (!stream || state.value === 'denied' || state.value === 'unsupported') return
    try {
      recording = null
      stopping = null
      session = recordStream(stream)
      state.value = 'recording'
    } catch {
      state.value = 'error'
      return
    }
    try {
      const run: LiveRun = {
        sessionId: newSessionId(),
        language: options.language ?? 'ru',
        uploads: [],
        count: 0,
        broken: false,
        tail: null,
      }
      const segments = options.segments ?? true
      live = segments ? run : null
      tap = startLiveTap(stream, segments ? (segment) => sendSegment(run, segment) : undefined)
    } catch {
      // Без живого отвода запись всё равно идёт: волны не будет, разбор просто чуть дольше.
      tap = null
      live = null
    }
  }

  function stopTap() {
    const tail = tap?.stop() ?? null
    tap = null
    if (live) live.tail = tail
  }

  /**
   * Дожидается отправленных кусков и отдаёт их вместе с хвостом.
   * null — живого распознавания не было или кусок потерялся: тогда разбор идёт по целой записи.
   */
  async function takeLive(): Promise<LiveTranscript | null> {
    const run = live
    live = null
    if (!run) return null
    const results = await Promise.all(run.uploads)
    if (run.broken || results.some((ok) => !ok) || (!run.count && !run.tail)) return null
    const tail = run.tail
    return {
      sessionId: run.sessionId,
      count: run.count,
      finalBase64: tail ? await toBase64(tail.wav) : '',
      finalOffsetSec: tail?.offsetSec ?? 0,
    }
  }

  /** Останавливает запись и запоминает её до отправки на разбор. */
  async function stop(): Promise<Recording | null> {
    stopTap()
    if (!session) return null
    const current = session
    session = null
    stopping = current
      .stop()
      .then((result) => {
        recording = result
        state.value = 'ready'
      })
      .catch(() => {
        recording = null
        state.value = 'error'
      })
    await stopping
    return recording
  }

  /** Забирает запись: повторная отправка той же дорожки не нужна. */
  async function take(): Promise<Recording | null> {
    if (stopping) await stopping
    const result = recording
    recording = null
    return result
  }

  /** Закрывает микрофон — иначе индикатор записи висит в браузере после практики. */
  function release() {
    stopTap()
    live = null
    session = null
    stopping = null
    recording = null
    stream?.getTracks().forEach((track) => track.stop())
    stream = null
    if (state.value !== 'denied' && state.value !== 'unsupported') state.value = 'idle'
  }

  /** Доступ дали в настройках браузера — снимаем отказ, следующий ответ снова спросит микрофон. */
  function clearDenied() {
    problem.value = null
    if (state.value === 'denied') state.value = 'idle'
  }

  return { state, problem, prepare, start, stop, take, takeLive, release, clearDenied }
}
