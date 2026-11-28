<script setup lang="ts">
import { ApiError } from '~/shared/api/apiInstance'
import { subscribe, type PaymentMethod } from '~/shared/api/auth'
import { track } from '~/shared/lib/analytics'
import { BASIC_PLAN, formatPrice, paymentMethodsFor } from '~/shared/constants/plans'

const { t, locale } = useI18n()
const localePath = useLocalePath()
const { plan, isAuthenticated, sessionRestoring, openAuth, setUser } = useAuth()
const features = useFeatures()

useSeoMeta({ title: () => t('plans.metaTitle'), robots: 'noindex, follow' })

const selected = ref(false)
const method = ref<PaymentMethod | null>(null)
const pending = ref(false)
const failed = ref(false)
const done = ref(false)
const lockedUntil = ref(0)

const price = computed(() => formatPrice(locale.value))
const methods = computed(() => paymentMethodsFor(locale.value))

onMounted(() => track('subscription_page_open', { has_plan: Boolean(plan.value) }))

function select() {
  if (plan.value) {
    lockedUntil.value = plan.value.until
    track('subscription_locked_open', { source: 'select' })
    return
  }
  selected.value = !selected.value
  if (selected.value) track('plan_select', { plan: BASIC_PLAN.id, price: price.value })
}

function pick(value: PaymentMethod) {
  method.value = value
  track('payment_method_select', { method: value })
}

async function proceed() {
  if (!method.value || pending.value) return
  if (!isAuthenticated.value) {
    openAuth('register')
    return
  }
  pending.value = true
  failed.value = false
  track('subscription_continue', { plan: BASIC_PLAN.id, method: method.value })
  try {
    setUser(await subscribe(BASIC_PLAN.id, method.value))
    done.value = true
    window.scrollTo({ top: 0 })
  } catch (error) {
    if (error instanceof ApiError && error.status === 409) {
      const until = Date.parse(String(error.body.until ?? ''))
      lockedUntil.value = Number.isFinite(until) ? until : (plan.value?.until ?? Date.now())
    } else failed.value = true
  } finally {
    pending.value = false
  }
}
</script>

<template>
  <div class="screen screen--account screen--plans">
    <section v-if="done" class="thanks-card">
      <span aria-hidden="true" class="thanks-check" />
      <p class="account-kicker">{{ t('plans.thanks.kicker') }}</p>
      <h1 class="account-title thanks-title">{{ t('plans.thanks.title') }}</h1>
      <p class="thanks-text">{{ t('plans.thanks.text') }}</p>
      <div class="thanks-plan">
        <strong>{{ t('plans.basic.name') }}</strong>
        <span>{{ t('plans.perDay', BASIC_PLAN.dailyChecks) }}</span>
      </div>
      <NuxtLink :to="localePath('/profile')" class="account-secondary">{{ t('plans.backToProfile') }}</NuxtLink>
    </section>

    <section v-else class="content account-content plans-content">
      <NuxtLink :to="localePath('/profile')" class="plans-back">
        <span aria-hidden="true">←</span>{{ t('plans.back') }}
      </NuxtLink>
      <div class="plans-head">
        <span class="account-kicker">{{ t('plans.kicker') }}</span>
        <h1 class="account-title plans-title">{{ t('plans.title') }}</h1>
        <p class="account-lead plans-lead">{{ t('plans.lead') }}</p>
      </div>

      <p v-if="features.auth && sessionRestoring" class="analysis-pending" role="status">
        {{ t('history.loading') }}
      </p>

      <template v-else>
        <article :class="{ 'is-selected': selected }" class="plan-card">
          <p class="plan-name">{{ t('plans.basic.name') }}</p>
          <p class="plan-price">
            <strong>{{ price }}</strong>
            <span>/ {{ t('plans.month') }}</span>
          </p>
          <div class="plan-row">
            <strong>{{ BASIC_PLAN.dailyChecks }}</strong>
            <span>{{ t('plans.checksLine1') }}<br />{{ t('plans.checksLine2') }}</span>
          </div>
          <button :aria-pressed="selected" class="plan-choose" type="button" @click="select">
            {{ selected ? t('plans.chosen') : t('plans.choose') }}
          </button>
        </article>

        <form v-if="selected" class="pay-panel" @submit.prevent="proceed">
          <div class="pay-summary">
            <div>
              <small>{{ t('plans.selected') }}</small>
              <strong>{{ t('plans.basic.name') }}</strong>
            </div>
            <div class="pay-summary-price">
              <strong>{{ price }}</strong>
              <small>{{ t('plans.perMonth') }}</small>
            </div>
          </div>
          <fieldset class="pay-methods">
            <legend>{{ t('plans.methodLegend') }}</legend>
            <div class="pay-options">
              <label
                v-for="value in methods"
                :key="value"
                :class="{ 'is-selected': method === value }"
                class="pay-method"
              >
                <input
                  :checked="method === value"
                  :value="value"
                  name="payment-method"
                  type="radio"
                  @change="pick(value)"
                />
                <span aria-hidden="true" class="pay-radio" />
                <span>{{ t(`plans.methods.${value}`) }}</span>
              </label>
            </div>
          </fieldset>
          <p v-if="failed" class="profile-error" role="alert">{{ t('plans.error') }}</p>
          <button :disabled="!method || pending" class="account-primary pay-continue" type="submit">
            {{ pending ? t('auth.submitting') : t('plans.continue') }}
          </button>
        </form>
      </template>
    </section>

    <SubscriptionLockedDialog v-if="lockedUntil" :until="lockedUntil" @close="lockedUntil = 0" />
  </div>
</template>
