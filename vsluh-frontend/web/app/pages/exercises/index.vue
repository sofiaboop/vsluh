<script setup lang="ts">
import { exercisesFor, PROBLEMS, problemText, type Exercise } from '~/shared/lib/exercises'
import { track } from '~/shared/lib/analytics'

const { t, locale } = useI18n()
const localePath = useLocalePath()

useSeoMeta({
  title: () => t('exercises.metaTitle'),
  description: () => t('exercises.metaDescription'),
  ogTitle: () => t('exercises.metaTitle'),
  ogDescription: () => t('exercises.metaDescription'),
  twitterTitle: () => t('exercises.metaTitle'),
  twitterDescription: () => t('exercises.metaDescription'),
})

/** Группы — по ошибкам в порядке библиотеки, общая разминка — последней. */
const groups = computed(() => {
  const all = exercisesFor(locale.value)
  const byProblem = (id: string) => all.filter((e) => e.problem === id).sort((a, b) => a.level - b.level)
  const list: { id: string; title: string; description: string; items: Exercise[] }[] = PROBLEMS.map((p) => ({
    id: p.id,
    title: problemText(p.id, locale.value)?.title ?? p.id,
    description: problemText(p.id, locale.value)?.description ?? '',
    items: byProblem(p.id),
  }))
  list.push({
    id: 'general',
    title: t('exercises.general'),
    description: t('exercises.generalDescription'),
    items: byProblem(''),
  })
  return list.filter((g) => g.items.length)
})

function dose(e: Exercise) {
  return t('exercises.dose', {
    sets: t('exercises.sets', e.sets_total),
    days: t('exercises.days', e.period_days),
  })
}

const count = computed(() => groups.value.reduce((n, g) => n + g.items.length, 0))

onMounted(() => track('exercises_open'))
</script>

<template>
  <div class="screen screen--account screen--exercises">
    <section class="content account-content">
      <p class="account-kicker">{{ t('exercises.kicker') }}</p>
      <h1 class="account-title">{{ t('exercises.title') }}</h1>
      <p class="account-lead">{{ t('exercises.lead', { count }) }}</p>

      <section v-for="group in groups" :id="group.id" :key="group.id" class="account-card exercise-group">
        <span class="account-kicker">{{ t('exercises.groupKicker') }}</span>
        <h2 class="progress-card-title">{{ group.title }}</h2>
        <p class="exercise-group-text">{{ group.description }}</p>
        <ul class="exercise-cards">
          <li v-for="exercise in group.items" :key="exercise.id">
            <NuxtLink class="exercise-card" :to="localePath(`/exercises/${exercise.id}`)">
              <strong>{{ exercise.title }}</strong>
              <span>{{ exercise.summary }}</span>
              <small class="exercise-tags">
                <i :class="{ 'is-online': exercise.online }">{{
                  exercise.online
                    ? t('exercises.online', { seconds: exercise.attempt_sec })
                    : t('exercises.offline')
                }}</i>
                <i>{{ dose(exercise) }}</i>
              </small>
            </NuxtLink>
          </li>
        </ul>
      </section>
    </section>
  </div>
</template>
