<script setup lang="ts">
import { micLevel } from '~/composables/useRecorder'

/**
 * Живая волна голоса за таймером, как у голосовых в Telegram: столбики
 * бегут справа налево, высота — громкость микрофона в этот момент.
 */
const canvas = ref<HTMLCanvasElement | null>(null)
const paused = toRef(defineProps<{ paused?: boolean }>(), 'paused')

const BAR = 3
const GAP = 3
const STEP_MS = 70

let frame = 0
let levels: number[] = []
let last = 0
let peak = 0

function draw(now: number) {
  frame = requestAnimationFrame(draw)
  const el = canvas.value
  if (!el) return
  const ctx = el.getContext('2d')
  if (!ctx) return

  const ratio = window.devicePixelRatio || 1
  const width = el.clientWidth
  const height = el.clientHeight
  if (el.width !== Math.round(width * ratio) || el.height !== Math.round(height * ratio)) {
    el.width = Math.round(width * ratio)
    el.height = Math.round(height * ratio)
  }
  const count = Math.floor((width + GAP) / (BAR + GAP))

  // Пик держим между шагами: короткий слог не должен проскочить мимо столбика.
  peak = Math.max(peak, micLevel())
  if (now - last >= STEP_MS) {
    last = now
    levels.push(paused.value ? 0 : peak)
    peak = 0
    if (levels.length > count) levels = levels.slice(levels.length - count)
  }

  ctx.setTransform(ratio, 0, 0, ratio, 0, 0)
  ctx.clearRect(0, 0, width, height)
  ctx.fillStyle = getComputedStyle(el).color
  const offset = width - levels.length * (BAR + GAP) + GAP
  levels.forEach((level, i) => {
    const h = Math.max(BAR, Math.min(1, Math.pow(level, 0.7)) * height)
    const x = offset + i * (BAR + GAP)
    const y = (height - h) / 2
    ctx.beginPath()
    ctx.roundRect(x, y, BAR, h, BAR / 2)
    ctx.fill()
  })
}

onMounted(() => {
  frame = requestAnimationFrame(draw)
})

onBeforeUnmount(() => cancelAnimationFrame(frame))
</script>

<template>
  <canvas ref="canvas" aria-hidden="true" class="voice-wave" />
</template>
