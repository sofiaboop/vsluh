/**
 * Живой отвод звука с микрофона: уровни для волны за таймером и куски
 * 16 кГц моно PCM16 WAV, которые уходят на распознавание прямо во время ответа.
 * Тогда к концу записи распознать остаётся только последний короткий хвост.
 */
export interface LiveSegment {
  index: number
  offsetSec: number
  wav: Blob
}

const TARGET_RATE = 16000
/**
 * Кусок режем в паузе после 10 с, но не позже 14 с: так слова не рвутся пополам,
 * а хвост, который распознаётся уже после «Закончить», остаётся коротким.
 */
const MIN_SEGMENT_SEC = 10
const MAX_SEGMENT_SEC = 14
const QUIET_RMS = 0.012
const QUIET_RUN_SEC = 0.25
/** Сколько отсчётов копим до обработки: ~85 мс при 48 кГц. */
const BLOCK = 4096

// Узел в аудиопотоке только копит отсчёты блоками и отдаёт их в основной поток.
const WORKLET = `
class VsluhTap extends AudioWorkletProcessor {
  constructor() { super(); this.buffer = new Float32Array(${BLOCK}); this.size = 0 }
  process(inputs) {
    const channel = inputs[0] && inputs[0][0]
    if (!channel) return true
    let at = 0
    while (at < channel.length) {
      const take = Math.min(channel.length - at, this.buffer.length - this.size)
      this.buffer.set(channel.subarray(at, at + take), this.size)
      this.size += take
      at += take
      if (this.size === this.buffer.length) {
        this.port.postMessage(this.buffer)
        this.buffer = new Float32Array(${BLOCK})
        this.size = 0
      }
    }
    return true
  }
}
registerProcessor('vsluh-tap', VsluhTap)
`

export interface LiveTap {
  /** Громкость последнего кадра 0..1 — для столбиков волны. */
  level: () => number
  /** Останавливает отвод и отдаёт хвост записи, который не успел стать куском. */
  stop: () => LiveSegment | null
}

type AudioContextCtor = typeof AudioContext

function audioContextCtor(): AudioContextCtor | null {
  if (typeof window === 'undefined') return null
  return (
    window.AudioContext ?? (window as unknown as { webkitAudioContext?: AudioContextCtor }).webkitAudioContext ?? null
  )
}

export function isLiveAudioSupported(): boolean {
  return audioContextCtor() !== null
}

export function encodeWav(samples: Int16Array, rate = TARGET_RATE): Blob {
  const buffer = new ArrayBuffer(44 + samples.length * 2)
  const view = new DataView(buffer)
  const write = (offset: number, text: string) => {
    for (let i = 0; i < text.length; i++) view.setUint8(offset + i, text.charCodeAt(i))
  }
  write(0, 'RIFF')
  view.setUint32(4, 36 + samples.length * 2, true)
  write(8, 'WAVE')
  write(12, 'fmt ')
  view.setUint32(16, 16, true)
  view.setUint16(20, 1, true)
  view.setUint16(22, 1, true)
  view.setUint32(24, rate, true)
  view.setUint32(28, rate * 2, true)
  view.setUint16(32, 2, true)
  view.setUint16(34, 16, true)
  write(36, 'data')
  view.setUint32(40, samples.length * 2, true)
  new Int16Array(buffer, 44).set(samples)
  return new Blob([buffer], { type: 'audio/wav' })
}

export function startLiveTap(stream: MediaStream, onSegment?: (segment: LiveSegment) => void): LiveTap | null {
  const Ctor = audioContextCtor()
  if (!Ctor) return null

  const context = new Ctor()
  void context.resume()
  const source = context.createMediaStreamSource(stream)
  const analyser = context.createAnalyser()
  analyser.fftSize = 1024
  analyser.smoothingTimeConstant = 0.4
  source.connect(analyser)

  const frame = new Float32Array(analyser.fftSize)
  const ratio = context.sampleRate / TARGET_RATE

  const mute = context.createGain()
  mute.gain.value = 0

  let pending: Int16Array[] = []
  let pendingLength = 0
  let index = 0
  let emitted = 0
  let quietRun = 0
  let phase = 0
  let stopped = false
  let node: AudioNode | null = null

  const flush = (): LiveSegment | null => {
    if (!pendingLength) return null
    const samples = new Int16Array(pendingLength)
    let at = 0
    for (const part of pending) {
      samples.set(part, at)
      at += part.length
    }
    pending = []
    pendingLength = 0
    const segment = { index: index++, offsetSec: emitted / TARGET_RATE, wav: encodeWav(samples) }
    emitted += samples.length
    return segment
  }

  const consume = (input: Float32Array) => {
    if (stopped || !onSegment) return
    // Децимация усреднением: для речи в 16 кГц этого фильтра хватает.
    // phase — где в текущем буфере начинается окно следующего выходного отсчёта.
    const values: number[] = []
    let energy = 0
    let start = phase
    while (start + ratio <= input.length) {
      const from = Math.max(0, Math.floor(start))
      const to = Math.floor(start + ratio)
      let sum = 0
      for (let j = from; j < to; j++) sum += input[j]!
      const value = to > from ? sum / (to - from) : 0
      energy += value * value
      values.push(value)
      start += ratio
    }
    phase = start - input.length
    const outLength = values.length
    const out = new Int16Array(outLength)
    for (let i = 0; i < outLength; i++) out[i] = Math.max(-32768, Math.min(32767, Math.round(values[i]! * 32767)))
    pending.push(out)
    pendingLength += out.length

    const rms = outLength ? Math.sqrt(energy / outLength) : 0
    quietRun = rms < QUIET_RMS ? quietRun + outLength / TARGET_RATE : 0
    const length = pendingLength / TARGET_RATE
    if ((length >= MIN_SEGMENT_SEC && quietRun >= QUIET_RUN_SEC) || length >= MAX_SEGMENT_SEC) {
      const segment = flush()
      if (segment) onSegment(segment)
    }
  }

  const attach = (target: AudioNode) => {
    node = target
    source.connect(target)
    target.connect(mute)
    mute.connect(context.destination)
  }

  // ScriptProcessor — запасной путь для браузеров без AudioWorklet (Safari до 14.5).
  const attachScriptProcessor = () => {
    if (stopped) return
    const processor = context.createScriptProcessor(BLOCK, 1, 1)
    processor.onaudioprocess = (event) => consume(event.inputBuffer.getChannelData(0))
    attach(processor)
  }

  if (onSegment) {
    if (context.audioWorklet && typeof AudioWorkletNode !== 'undefined') {
      const url = URL.createObjectURL(new Blob([WORKLET], { type: 'application/javascript' }))
      context.audioWorklet
        .addModule(url)
        .then(() => {
          if (stopped) return
          const worklet = new AudioWorkletNode(context, 'vsluh-tap', { numberOfOutputs: 1, outputChannelCount: [1] })
          worklet.port.onmessage = (event: MessageEvent<Float32Array>) => consume(event.data)
          attach(worklet)
        })
        .catch(attachScriptProcessor)
        .finally(() => URL.revokeObjectURL(url))
    } else {
      attachScriptProcessor()
    }
  }

  return {
    level() {
      analyser.getFloatTimeDomainData(frame)
      let sum = 0
      for (const v of frame) sum += v * v
      return Math.min(1, Math.sqrt(sum / frame.length) * 4)
    },
    stop() {
      if (stopped) return null
      stopped = true
      const tail = flush()
      node?.disconnect()
      source.disconnect()
      mute.disconnect()
      void context.close()
      return tail
    },
  }
}
