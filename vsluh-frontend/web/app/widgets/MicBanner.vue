<script setup lang="ts">
import { track } from '~/shared/lib/analytics'
import { isRecordingSupported } from '~/shared/lib/audioRecorder'

/**
 * Красный баннер под шапкой: висит всё время, пока микрофон закрыт
 * или браузер не умеет записывать. Без микрофона разбор речи не работает.
 */
const { t } = useI18n()
const { state, prepare, release } = useRecorder()
const stage = useState<string>('practice-stage')

const permissionDenied = ref(false)
// Браузер без записи видно сразу, не дожидаясь первой попытки начать ответ.
const recordingSupported = ref(true)
let permission: PermissionStatus | null = null

function syncPermission() {
  permissionDenied.value = permission?.state === 'denied'
}

onMounted(async () => {
  recordingSupported.value = isRecordingSupported()
  try {
    permission = await navigator.permissions.query({ name: 'microphone' as PermissionName })
    syncPermission()
    permission.addEventListener('change', syncPermission)
  } catch {
    // Safari до 16 и часть встроенных браузеров не знают permission «microphone»
  }
})

onBeforeUnmount(() => permission?.removeEventListener('change', syncPermission))

const kind = computed<'denied' | 'unsupported' | null>(() => {
  if (state.value === 'unsupported' || !recordingSupported.value) return 'unsupported'
  if (state.value === 'denied' || permissionDenied.value) return 'denied'
  return null
})

watch(kind, (value) => {
  if (value) track('mic_banner_show', { kind: value })
})

const retrying = ref(false)

async function retry() {
  retrying.value = true
  track('mic_banner_retry')
  try {
    const ok = await prepare()
    // Микрофон открыт ради проверки — гасим индикатор, если ответ ещё не начался.
    if (ok && (stage.value === 'topics' || stage.value === 'finished')) release()
    if (ok) permissionDenied.value = false
  } finally {
    retrying.value = false
  }
}
</script>

<template>
  <Transition name="mic-banner">
    <div v-if="kind" class="mic-banner" role="alert">
      <span class="mic-banner-icon" aria-hidden="true">!</span>
      <span class="mic-banner-text mic-banner-text--full">{{ t(`mic.${kind}`) }}</span>
      <span class="mic-banner-text mic-banner-text--short">{{ t(`mic.${kind}Short`) }}</span>
      <button
        v-if="kind === 'denied'"
        type="button"
        class="mic-banner-button"
        :disabled="retrying"
        @click="retry"
      >
        {{ t('mic.retry') }}
      </button>
    </div>
  </Transition>
</template>
