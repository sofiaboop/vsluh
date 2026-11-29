<script setup lang="ts">
import { TOPIC_IDS } from '~/shared/constants/practice'
import { topicBank } from '~/shared/data/topicBank'
import { track } from '~/shared/lib/analytics'

const { t, locale } = useI18n()
const localePath = useLocalePath()

useSeoMeta({
  title: () => t('topics.metaTitle'),
  description: () => t('topics.metaDescription'),
  ogTitle: () => t('topics.metaTitle'),
  ogDescription: () => t('topics.metaDescription'),
  twitterTitle: () => t('topics.metaTitle'),
  twitterDescription: () => t('topics.metaDescription'),
})

const categories = computed(() => {
  const spontaneous = topicBank(locale.value, 'spontaneous')
  const deep = topicBank(locale.value, 'deep')
  return TOPIC_IDS.map((id) => ({
    id,
    title: t(`categories.${id}`),
    questions: spontaneous[id].length,
    concepts: deep[id].length,
    // Примеры — законченные вопросы: по ним понятно, о чём категория.
    samples: spontaneous[id].filter((q) => /[?؟]\s*$/.test(q)).slice(0, 3),
  }))
})

const total = computed(() => categories.value.reduce((n, c) => n + c.questions + c.concepts, 0))

onMounted(() => track('topics_open'))
</script>

<template>
  <div class="screen screen--account screen--topics">
    <section class="content account-content">
      <p class="account-kicker">{{ t('topics.kicker') }}</p>
      <h1 class="account-title">{{ t('topics.title') }}</h1>
      <p class="account-lead">{{ t('topics.lead', { count: total }) }}</p>

      <ul class="topic-cards">
        <li v-for="category in categories" :key="category.id">
          <NuxtLink class="account-card topic-card" :to="localePath(`/topics/${category.id}`)">
            <span class="account-kicker">{{
              t('topics.counts', {
                questions: t('topics.questionsCount', category.questions),
                concepts: t('topics.conceptsCount', category.concepts),
              })
            }}</span>
            <h2 class="progress-card-title">{{ category.title }}</h2>
            <ul class="topic-samples">
              <li v-for="sample in category.samples" :key="sample">{{ sample }}</li>
            </ul>
            <span class="tasks-library-link">{{ t('topics.open') }} →</span>
          </NuxtLink>
        </li>
      </ul>
    </section>
  </div>
</template>
