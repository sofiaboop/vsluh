<script setup lang="ts">
import { TOPIC_IDS, type TopicId } from '~/shared/constants/practice'
import { topicBank } from '~/shared/data/topicBank'
import { track } from '~/shared/lib/analytics'

const { t, locale } = useI18n()
const localePath = useLocalePath()
const route = useRoute()

const id = String(route.params.category ?? '') as TopicId
if (!TOPIC_IDS.includes(id))
  throw createError({ statusCode: 404, statusMessage: 'Topic not found', fatal: true })

const name = computed(() => t(`categories.${id}`))
const questions = computed(() => topicBank(locale.value, 'spontaneous')[id])
const concepts = computed(() => topicBank(locale.value, 'deep')[id])
const others = computed(() => TOPIC_IDS.filter((x) => x !== id))

const title = computed(() => t('topics.categoryMetaTitle', { name: name.value }))
const description = computed(() =>
  t('topics.categoryMetaDescription', {
    name: name.value,
    sample: questions.value.find((q) => /[?؟]\s*$/.test(q)) ?? '',
  }),
)
useSeoMeta({
  title,
  description,
  ogTitle: title,
  ogDescription: description,
  twitterTitle: title,
  twitterDescription: description,
})

useHead(() => ({
  script: [
    {
      type: 'application/ld+json',
      innerHTML: JSON.stringify({
        '@context': 'https://schema.org',
        '@type': 'ItemList',
        name: title.value,
        inLanguage: locale.value,
        itemListElement: questions.value.map((q, i) => ({ '@type': 'ListItem', position: i + 1, name: q })),
      }),
    },
  ],
}))

onMounted(() => track('topic_open', { topic: id }))
</script>

<template>
  <div class="screen screen--account screen--topic">
    <section class="content account-content">
      <nav :aria-label="t('exercises.breadcrumbs')" class="breadcrumbs">
        <NuxtLink :to="localePath('/topics')">{{ t('topics.title') }}</NuxtLink>
      </nav>
      <h1 class="account-title">{{ name }}</h1>
      <p class="account-lead">{{ t('topics.categoryLead') }}</p>

      <div class="topic-detail">
        <section class="account-card topic-list">
          <span class="account-kicker">{{ t('modes.spontaneous.label') }}</span>
          <h2 class="progress-card-title">{{ t('topics.questionsTitle') }}</h2>
          <p class="exercise-group-text">{{ t('modes.spontaneous.duration') }}</p>
          <ol>
            <li v-for="q in questions" :key="q">{{ q }}</li>
          </ol>
        </section>
        <section class="account-card topic-list">
          <span class="account-kicker">{{ t('modes.deep.label') }}</span>
          <h2 class="progress-card-title">{{ t('topics.conceptsTitle') }}</h2>
          <p class="exercise-group-text">{{ t('modes.deep.duration') }}</p>
          <ol>
            <li v-for="c in concepts" :key="c">{{ c }}</li>
          </ol>
        </section>
      </div>

      <div class="topic-cta">
        <NuxtLink class="account-primary" :to="localePath('/')">{{ t('topics.practice') }}</NuxtLink>
      </div>

      <nav :aria-label="t('topics.others')" class="topic-others">
        <span class="account-kicker">{{ t('topics.others') }}</span>
        <div>
          <NuxtLink v-for="other in others" :key="other" :to="localePath(`/topics/${other}`)">
            {{ t(`categories.${other}`) }}
          </NuxtLink>
        </div>
      </nav>
    </section>
  </div>
</template>
