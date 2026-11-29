<script setup lang="ts">
import { ApiError } from '~/shared/api/apiInstance'
import { createTask } from '~/shared/api/tasks'
import { exerciseById, exercisesFor, problemText, type Exercise } from '~/shared/lib/exercises'
import { track } from '~/shared/lib/analytics'

const { t, locale } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const features = useFeatures()
const { isAuthenticated, openAuth } = useAuth()

const id = computed(() => String(route.params.id ?? ''))
const exercise = computed(() => exerciseById(id.value, locale.value))
if (!exercise.value) throw createError({ statusCode: 404, statusMessage: 'Exercise not found', fatal: true })

const problem = computed(() =>
  exercise.value?.problem ? problemText(exercise.value.problem, locale.value) : null,
)
const related = computed(() =>
  exercisesFor(locale.value).filter((e) => e.problem === exercise.value?.problem && e.id !== id.value),
)

function dose(e: Exercise) {
  return t('exercises.dose', {
    sets: t('exercises.sets', e.sets_total),
    days: t('exercises.days', e.period_days),
  })
}

const title = computed(() => t('exercises.detailMetaTitle', { title: exercise.value?.title ?? '' }))
const description = computed(() => exercise.value?.summary ?? '')
useSeoMeta({
  title,
  description,
  ogTitle: title,
  ogDescription: description,
  twitterTitle: title,
  twitterDescription: description,
})

// Пошаговая инструкция для поиска: HowTo с шагами упражнения.
useHead(() => ({
  script: [
    {
      type: 'application/ld+json',
      innerHTML: JSON.stringify({
        '@context': 'https://schema.org',
        '@type': 'HowTo',
        name: exercise.value?.title,
        description: exercise.value?.summary,
        inLanguage: locale.value,
        step: (exercise.value?.steps ?? []).map((text, i) => ({
          '@type': 'HowToStep',
          position: i + 1,
          text,
        })),
      }),
    },
  ],
}))

const running = ref(false)
const adding = ref(false)
const added = ref<'' | 'added' | 'exists' | 'failed'>('')

function tryNow() {
  track('exercise_try', { exercise: id.value, authed: isAuthenticated.value })
  running.value = true
}

async function addToTasks() {
  if (!isAuthenticated.value) {
    track('exercise_auth_prompt', { exercise: id.value, from: 'add' })
    openAuth('register')
    return
  }
  adding.value = true
  try {
    await createTask(id.value)
    added.value = 'added'
    track('task_create', { exercise: id.value })
  } catch (error) {
    added.value = error instanceof ApiError && error.status === 409 ? 'exists' : 'failed'
  } finally {
    adding.value = false
  }
}

onMounted(() => track('exercise_open', { exercise: id.value }))
</script>

<template>
  <div v-if="exercise" class="screen screen--account screen--exercise">
    <section class="content account-content">
      <nav :aria-label="t('exercises.breadcrumbs')" class="breadcrumbs">
        <NuxtLink :to="localePath('/exercises')">{{ t('exercises.title') }}</NuxtLink>
        <span aria-hidden="true">/</span>
        <NuxtLink :to="localePath('/exercises') + `#${exercise.problem || 'general'}`">
          {{ problem?.title ?? t('exercises.general') }}
        </NuxtLink>
      </nav>
      <h1 class="account-title">{{ exercise.title }}</h1>
      <p class="account-lead">{{ exercise.summary }}</p>

      <div class="exercise-detail">
        <article class="account-card exercise-howto">
          <span class="account-kicker">{{ t('exercises.how') }}</span>
          <ol class="exercise-steps">
            <li v-for="(step, i) in exercise.steps" :key="i">{{ step }}</li>
          </ol>
          <p v-if="exercise.prompt" class="exercise-prompt">{{ exercise.prompt }}</p>
        </article>

        <aside class="exercise-side">
          <div class="account-card exercise-facts">
            <dl>
              <div>
                <dt>{{ t('exercises.when') }}</dt>
                <dd>{{ exercise.when }}</dd>
              </div>
              <div>
                <dt>{{ t('exercises.doseLabel') }}</dt>
                <dd>{{ dose(exercise) }}</dd>
              </div>
              <div>
                <dt>{{ t('exercises.formatLabel') }}</dt>
                <dd>
                  {{
                    exercise.online
                      ? t('exercises.onlineLong', { seconds: exercise.attempt_sec })
                      : t('exercises.offlineLong')
                  }}
                </dd>
              </div>
            </dl>
            <div class="exercise-buttons">
              <button
                v-if="exercise.online && features.analysis"
                class="account-primary"
                type="button"
                @click="tryNow"
              >
                {{ t('exercises.tryNow') }}
              </button>
              <button
                v-if="features.auth"
                class="account-secondary"
                :disabled="adding || added === 'added' || added === 'exists'"
                type="button"
                @click="addToTasks"
              >
                {{
                  added === 'added'
                    ? t('exercises.added')
                    : added === 'exists'
                      ? t('exercises.exists')
                      : t('exercises.addToTasks')
                }}
              </button>
              <NuxtLink
                v-if="added === 'added' || added === 'exists'"
                class="tasks-library-link"
                :to="localePath('/tasks')"
              >
                {{ t('exercises.openTasks') }} →
              </NuxtLink>
              <p v-if="added === 'failed'" class="review-error" role="alert">{{ t('tasks.failed') }}</p>
            </div>
          </div>
        </aside>
      </div>

      <section v-if="problem" class="account-card exercise-group">
        <span class="account-kicker">{{ t('exercises.problemKicker') }}</span>
        <h2 class="progress-card-title">{{ problem.title }}</h2>
        <p class="exercise-group-text">{{ problem.description }}</p>
        <ul v-if="related.length" class="exercise-cards">
          <li v-for="item in related" :key="item.id">
            <NuxtLink class="exercise-card" :to="localePath(`/exercises/${item.id}`)">
              <strong>{{ item.title }}</strong>
              <span>{{ item.summary }}</span>
            </NuxtLink>
          </li>
        </ul>
      </section>
    </section>

    <ExerciseRunner v-if="running" :exercise-id="exercise.id" @close="running = false" />
  </div>
</template>
