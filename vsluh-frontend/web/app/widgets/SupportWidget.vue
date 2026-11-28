<script setup lang="ts">
import { ApiError } from '~/shared/api/apiInstance'
import { sendSupport } from '~/shared/api/auth'
import { track } from '~/shared/lib/analytics'

const { t } = useI18n()
const route = useRoute()
const { user } = useAuth()

const open = ref(false)
const sent = ref(false)
const sending = ref(false)
const error = ref('')

const name = ref('')
const telegram = ref('')
const email = ref('')
const message = ref('')

const EMAIL = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
const TELEGRAM = /^@?[A-Za-z0-9_]{3,32}$/
const MESSAGE_MAX = 2000

function toggle() {
  open.value = !open.value
  if (open.value) {
    if (!name.value && user.value?.name) name.value = user.value.name
    if (!email.value && user.value?.email) email.value = user.value.email
    track('help_open', { path: route.path })
  }
}

function close() {
  open.value = false
}

useEventListener('keydown', (event: KeyboardEvent) => {
  if (event.key === 'Escape' && open.value) close()
})

function validate(): string {
  if (!message.value.trim()) return 'message'
  if (!telegram.value.trim() && !email.value.trim()) return 'contact'
  if (email.value.trim() && !EMAIL.test(email.value.trim())) return 'email'
  if (telegram.value.trim() && !TELEGRAM.test(telegram.value.trim())) return 'telegram'
  return ''
}

const SERVER_ERRORS: Record<string, string> = {
  'message is required': 'message',
  'contact is required': 'contact',
  'invalid email': 'email',
  'invalid telegram': 'telegram',
}

async function submit() {
  error.value = validate()
  if (error.value) return
  sending.value = true
  try {
    await sendSupport({
      name: name.value.trim(),
      telegram: telegram.value.trim(),
      email: email.value.trim(),
      message: message.value.trim(),
      path: route.fullPath,
    })
    sent.value = true
    message.value = ''
    track('help_send', { path: route.path, telegram: Boolean(telegram.value), email: Boolean(email.value) })
  } catch (failure) {
    const code = failure instanceof ApiError ? (failure.body?.error as string | undefined) : undefined
    error.value = (code && SERVER_ERRORS[code]) || 'network'
  } finally {
    sending.value = false
  }
}

function again() {
  sent.value = false
  error.value = ''
}
</script>

<template>
  <div class="help-widget">
    <Transition name="help-panel">
      <section v-if="open" class="help-panel" role="dialog" :aria-label="t('help.title')">
        <button type="button" class="help-close" :aria-label="t('help.close')" @click="close" />

        <template v-if="sent">
          <p class="help-kicker">{{ t('help.kicker') }}</p>
          <h2 class="help-title">{{ t('help.sentTitle') }}</h2>
          <p class="help-text">{{ t('help.sentText') }}</p>
          <div class="help-sent">
            <button type="button" class="help-submit" @click="again">{{ t('help.again') }}</button>
          </div>
        </template>

        <template v-else>
          <p class="help-kicker">{{ t('help.kicker') }}</p>
          <h2 class="help-title">{{ t('help.title') }}</h2>
          <p class="help-text">{{ t('help.text') }}</p>
        <form novalidate @submit.prevent="submit">

          <div class="help-row">
            <label class="help-field">
              <span>{{ t('help.name') }}</span>
              <input v-model="name" class="help-input" maxlength="60" :placeholder="t('help.namePlaceholder')" />
            </label>
            <label class="help-field">
              <span>{{ t('help.telegram') }}</span>
              <input
                v-model="telegram"
                class="help-input"
                maxlength="33"
                autocomplete="off"
                :placeholder="t('help.telegramPlaceholder')"
                @input="error = ''"
              />
            </label>
          </div>
          <label class="help-field">
            <span>{{ t('help.email') }}</span>
            <input
              v-model="email"
              class="help-input"
              type="email"
              autocomplete="email"
              :placeholder="t('help.emailPlaceholder')"
              @input="error = ''"
            />
          </label>
          <label class="help-field">
            <span>{{ t('help.message') }}</span>
            <textarea
              v-model="message"
              class="help-input help-textarea"
              :maxlength="MESSAGE_MAX"
              :placeholder="t('help.messagePlaceholder')"
              @input="error = ''"
            />
          </label>

          <p v-if="error" class="help-error" role="alert">{{ t(`help.errors.${error}`) }}</p>

          <button type="submit" class="help-submit" :disabled="sending">
            {{ sending ? t('help.sending') : t('help.send') }}
          </button>
        </form>
        </template>
      </section>
    </Transition>

    <button
      type="button"
      class="help-fab"
      :class="{ 'help-fab--open': open }"
      :aria-label="open ? t('help.close') : t('help.open')"
      :aria-expanded="open"
      @click="toggle"
    >
      <span class="help-fab-inner" aria-hidden="true"><i /><i /><i /></span>
    </button>
  </div>
</template>
