<script setup lang="ts">
import { ApiError } from '~/shared/api/apiInstance'
import { updateProfile } from '~/shared/api/auth'
import { track } from '~/shared/lib/analytics'

const { t, locale } = useI18n()
const localePath = useLocalePath()
const { user, plan, analysesLeft, isAuthenticated, sessionRestoring, openAuth, openBuy, logout, setUser, refreshUser } =
  useAuth()
const features = useFeatures()

useSeoMeta({ title: () => t('profile.metaTitle'), robots: 'noindex, follow' })

const manageOpen = ref(false)
const editing = ref(false)
const draftName = ref('')
const saving = ref(false)
const editError = ref('')

/** Столбики — по одному на разбор, доступный сегодня; лишние бонусные не раздувают ряд. */
const bars = computed(() => {
  const total = Math.min(Math.max(analysesLeft.value, user.value?.dailyLimit ?? 1), 10)
  return Array.from({ length: total }, (_, i) => i < analysesLeft.value)
})

const untilText = computed(() =>
  plan.value ? new Intl.DateTimeFormat(locale.value, { day: '2-digit', month: '2-digit', year: 'numeric' }).format(plan.value.until) : '',
)

let opened = false
watch(
  isAuthenticated,
  (authed) => {
    if (!authed || opened) return
    opened = true
    track('profile_open', { plan: plan.value?.id ?? 'free' })
    void refreshUser()
  },
  { immediate: true },
)

function startEdit() {
  draftName.value = user.value?.name ?? ''
  editError.value = ''
  editing.value = true
  track('profile_edit_open')
}

async function saveEdit() {
  const name = draftName.value.trim()
  if (!name) {
    editError.value = t('profile.errors.nameRequired')
    return
  }
  if (name === user.value?.name) {
    editing.value = false
    return
  }
  saving.value = true
  editError.value = ''
  try {
    setUser(await updateProfile({ name }))
    editing.value = false
    track('profile_edit_save')
  } catch (error) {
    editError.value = t(error instanceof ApiError && error.status === 422 ? 'profile.errors.nameInvalid' : 'profile.errors.save')
  } finally {
    saving.value = false
  }
}

function manage() {
  track('subscription_manage_click')
  manageOpen.value = true
}

async function signOut() {
  logout()
  await navigateTo(localePath('/'))
}
</script>

<template>
  <div class="screen screen--account">
    <section class="content account-content">
      <p class="account-kicker">{{ t('profile.kicker') }}</p>
      <h1 class="account-title">{{ t('profile.title') }}</h1>
      <p class="account-lead">{{ t('profile.lead') }}</p>

      <p v-if="features.auth && sessionRestoring" class="analysis-pending" role="status">
        {{ t('history.loading') }}
      </p>

      <div v-else-if="!features.auth || !isAuthenticated" class="analysis-auth-callout">
        <p>{{ t('profile.authCallout') }}</p>
        <button v-if="features.auth" type="button" @click="openAuth('login')">
          {{ t('analysis.authCta') }}
        </button>
      </div>

      <template v-else-if="user">
        <div class="profile-grid">
          <article class="account-card profile-quota">
            <p class="account-card-label">
              {{ plan ? t('profile.quotaPlan', { plan: t('plans.basic.name') }) : t('profile.quotaFree') }}
            </p>
            <strong class="profile-count">{{ analysesLeft }}</strong>
            <span class="profile-count-text">{{ t('profile.left', analysesLeft) }}</span>
            <div class="profile-bars" aria-hidden="true">
              <span v-for="(full, i) in bars" :key="i" :class="{ 'is-empty': !full }" />
            </div>
            <p class="profile-note">
              <span aria-hidden="true" class="profile-note-icon">＋</span>
              <span v-if="plan">{{ t('profile.notePlan', { count: plan.dailyChecks, date: untilText }) }}</span>
              <span v-else>{{ t('profile.noteFree', user.dailyLimit) }}</span>
            </p>
            <button v-if="plan" class="profile-manage" type="button" @click="manage">
              {{ t('profile.manage') }}
            </button>
            <button v-else class="account-primary profile-buy" type="button" @click="openBuy('profile')">
              {{ t('profile.buy') }}
            </button>
          </article>

          <article class="account-card profile-data">
            <p class="account-card-label">{{ t('profile.data') }}</p>
            <form v-if="editing" class="profile-field" @submit.prevent="saveEdit">
              <label for="profile-name">{{ t('auth.name') }}</label>
              <input
                id="profile-name"
                v-model="draftName"
                :placeholder="t('auth.namePlaceholder')"
                autocomplete="name"
                class="help-input"
                maxlength="60"
              />
              <p v-if="editError" class="profile-error" role="alert">{{ editError }}</p>
            </form>
            <div v-else class="profile-field">
              <small>{{ t('auth.name') }}</small>
              <p>{{ user.name }}</p>
            </div>
            <div class="profile-field">
              <small>{{ t('auth.email') }}</small>
              <p>{{ user.email }}</p>
            </div>
            <div v-if="editing" class="profile-edit-actions">
              <button :disabled="saving" class="profile-edit" type="button" @click="saveEdit">
                {{ saving ? t('auth.submitting') : t('profile.save') }}
              </button>
              <button class="profile-edit profile-edit--muted" type="button" @click="editing = false">
                {{ t('profile.cancel') }}
              </button>
            </div>
            <button v-else class="profile-edit" type="button" @click="startEdit">
              {{ t('profile.edit') }}
            </button>
          </article>
        </div>

        <button class="account-logout" type="button" @click="signOut">{{ t('profile.logout') }}</button>
      </template>
    </section>

    <SubscriptionLockedDialog v-if="manageOpen" :until="plan?.until ?? 0" @close="manageOpen = false" />
  </div>
</template>
