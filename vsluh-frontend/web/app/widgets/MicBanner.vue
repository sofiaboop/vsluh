<script setup lang="ts">
import { track } from '~/shared/lib/analytics'
import { isRecordingSupported } from '~/shared/lib/audioRecorder'

/**
 * Красный баннер под шапкой: висит всё время, пока микрофон закрыт, не найден
 * или браузер не умеет записывать. Без микрофона разбор речи не работает,
 * поэтому доступ проверяем сразу при входе, а не в момент начала ответа.
 */
const { t } = useI18n()
const route = useRoute()
const { state, problem, prepare, release, clearDenied } = useRecorder()
const stage = useState<string>('practice-stage')
const features = useFeatures()
const { isAuthenticated } = useAuth()

const permissionDenied = ref(false)
const recordingSupported = ref(true)
let permission: PermissionStatus | null = null

function syncPermission() {
  permissionDenied.value = permission?.state === 'denied'
  if (permission?.state === 'granted') clearDenied()
}

// Микрофон нужен только для разбора; на дашборде и в отзывах его не спрашиваем.
const probeWanted = computed(
  () => features.value.analysis && isAuthenticated.value && !/\/(stats|reviews)(\/|$)/.test(route.path),
)
let probed = false

/** Открывает микрофон на мгновение: так видно и системный запрет, и отсутствие устройства. */
async function probe() {
  const ok = await prepare()
  if (ok && stage.value !== 'speak' && stage.value !== 'prepare') release()
}

onMounted(async () => {
  recordingSupported.value = isRecordingSupported()
  if (!recordingSupported.value) return
  try {
    permission = await navigator.permissions.query({
      name: 'microphone' as PermissionName,
    })
    syncPermission()
    permission.addEventListener('change', syncPermission)
  } catch {
    // Safari до 16 и часть встроенных браузеров не знают permission «microphone»
  }
  watch(
    probeWanted,
    (wanted) => {
      if (!wanted || probed || permissionDenied.value || state.value !== 'idle') return
      probed = true
      void probe()
    },
    { immediate: true },
  )
})

onBeforeUnmount(() => permission?.removeEventListener('change', syncPermission))

const kind = computed<'denied' | 'missing' | 'unsupported' | null>(() => {
  if (state.value === 'unsupported' || !recordingSupported.value) return 'unsupported'
  if (permissionDenied.value) return 'denied'
  if (state.value === 'denied') return problem.value ?? 'denied'
  return null
})

watch(kind, (value) => {
  if (value) track('mic_banner_show', { kind: value })
})
</script>

<template>
  <Transition name="mic-banner">
    <div v-if="kind" class="mic-banner" role="alert">
      <span class="mic-banner-icon" aria-hidden="true">!</span>
      <span class="mic-banner-text mic-banner-text--full">{{ t(`mic.${kind}`) }}</span>
      <span class="mic-banner-text mic-banner-text--short">{{ t(`mic.${kind}Short`) }}</span>
    </div>
  </Transition>
</template>
