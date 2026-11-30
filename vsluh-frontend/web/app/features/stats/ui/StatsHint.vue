<script setup lang="ts">
/**
 * Подсказка «?» на дашборде: как считается цифра, откуда данные и зачем она.
 * Открывается по нажатию (на телефоне наведения нет), закрывается тапом мимо,
 * Esc и прокруткой. Окно висит в body, чтобы карточки его не обрезали.
 */
const props = defineProps<{ text: string; label?: string }>()

const open = ref(false)
const button = ref<HTMLButtonElement>()
const popover = ref<HTMLElement>()
const style = ref<Record<string, string>>({})
const id = useId()

const paragraphs = computed(() => props.text.split('\n').filter(Boolean))

const GAP = 8
const EDGE = 12

async function place() {
  const anchor = button.value?.getBoundingClientRect()
  if (!anchor) return
  const width = Math.min(320, window.innerWidth - EDGE * 2)
  const left = Math.min(
    Math.max(EDGE, anchor.left + anchor.width / 2 - width / 2),
    window.innerWidth - width - EDGE,
  )
  style.value = { left: `${left}px`, top: `${anchor.bottom + GAP}px`, width: `${width}px` }
  await nextTick()
  const height = popover.value?.offsetHeight ?? 0
  const bottom = window.innerHeight - EDGE
  let top = anchor.bottom + GAP
  if (top + height > bottom) {
    // снизу не влезает: пробуем над кнопкой, иначе прижимаем к низу экрана
    top = anchor.top - GAP - height >= EDGE ? anchor.top - GAP - height : Math.max(EDGE, bottom - height)
  }
  style.value = { ...style.value, top: `${top}px` }
}

function toggle() {
  open.value = !open.value
  if (open.value) void place()
}

function close() {
  open.value = false
}

function onPointer(event: PointerEvent) {
  const target = event.target as Node
  if (button.value?.contains(target) || popover.value?.contains(target)) return
  close()
}

function onKey(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    close()
    button.value?.focus()
  }
}

function onScroll(event: Event) {
  // прокрутка внутри самой подсказки её не закрывает
  if (popover.value?.contains(event.target as Node)) return
  close()
}

watch(open, (value) => {
  if (value) {
    document.addEventListener('pointerdown', onPointer)
    document.addEventListener('keydown', onKey)
    window.addEventListener('scroll', onScroll, true)
    window.addEventListener('resize', close)
  } else {
    document.removeEventListener('pointerdown', onPointer)
    document.removeEventListener('keydown', onKey)
    window.removeEventListener('scroll', onScroll, true)
    window.removeEventListener('resize', close)
  }
})

onBeforeUnmount(close)
</script>

<template>
  <button
    ref="button"
    type="button"
    class="stats-hint"
    :class="{ 'stats-hint--open': open }"
    :aria-label="label ? `Как считается: ${label}` : 'Как считается'"
    :aria-expanded="open"
    :aria-controls="open ? id : undefined"
    @click.stop="toggle"
  >
    ?
  </button>
  <Teleport v-if="open" to="body">
    <div :id="id" ref="popover" class="stats-hint-pop" role="tooltip" :style="style">
      <p v-for="(line, i) in paragraphs" :key="i">{{ line }}</p>
    </div>
  </Teleport>
</template>
