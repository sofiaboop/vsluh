<script setup lang="ts">
import { fetchTasks, type Task, type TasksOverview } from '~/shared/api/tasks'
import { track } from '~/shared/lib/analytics'

const { t } = useI18n()
const localePath = useLocalePath()
const features = useFeatures()
const { isAuthenticated, sessionRestoring, openAuth } = useAuth()

useSeoMeta({ title: () => t('tasks.metaTitle'), robots: 'noindex, follow' })

const overview = ref<TasksOverview | null>(null)
const loading = ref(false)
const failed = ref(false)
const tab = ref<'active' | 'archive'>('active')
const running = ref<Task | null>(null)
/** Сдвиг часов телефона к серверу: просрочку считаем по серверному времени. */
let skew = 0
const now = ref(Math.floor(Date.now() / 1000))

async function load() {
  loading.value = true
  failed.value = false
  try {
    overview.value = await fetchTasks()
    skew = overview.value.now - Math.floor(Date.now() / 1000)
    now.value = overview.value.now
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

const shown = computed(
  () => (tab.value === 'active' ? overview.value?.active : overview.value?.archive) ?? [],
)
const trends = computed(() => overview.value?.problems.filter((p) => p.series.length) ?? [])

function update(task: Task) {
  const o = overview.value
  if (!o) return
  if (task.status === 'active') {
    o.active = o.active.map((x) => (x.id === task.id ? task : x))
    return
  }
  o.active = o.active.filter((x) => x.id !== task.id)
  o.archive = [task, ...o.archive.filter((x) => x.id !== task.id)]
}

function switchTab(next: 'active' | 'archive') {
  tab.value = next
  track('tasks_tab', { tab: next })
}

function startRun(task: Task) {
  running.value = task
}

function attemptDone(task: Task | null) {
  if (task) update(task)
}

useIntervalFn(() => {
  now.value = Math.floor(Date.now() / 1000) + skew
}, 30_000)

watch(
  isAuthenticated,
  (authed) => {
    if (authed) void load()
    else overview.value = null
  },
  { immediate: true },
)

onMounted(() => track('tasks_open'))
</script>

<template>
  <div class="screen screen--account screen--tasks">
    <section class="content account-content tasks-content">
      <header class="account-head">
        <span class="account-kicker">{{ t('tasks.kicker') }}</span>
        <h1 class="account-title">{{ t('tasks.title') }}</h1>
        <p class="account-lead">{{ t('tasks.lead') }}</p>
      </header>

      <p v-if="features.auth && sessionRestoring" class="analysis-pending" role="status">
        {{ t('history.loading') }}
      </p>

      <div v-else-if="!features.auth || !isAuthenticated" class="account-card tasks-guest">
        <p>{{ t('tasks.authCallout') }}</p>
        <div class="task-actions">
          <button v-if="features.auth" class="account-primary" type="button" @click="openAuth('register')">
            {{ t('auth.register') }}
          </button>
          <NuxtLink class="account-secondary" :to="localePath('/exercises')">{{
            t('tasks.library')
          }}</NuxtLink>
        </div>
      </div>

      <template v-else>
        <p v-if="failed" class="analysis-pending" role="alert">{{ t('tasks.loadFailed') }}</p>
        <p v-else-if="loading && !overview" class="analysis-pending" role="status">
          {{ t('history.loading') }}
        </p>

        <template v-if="overview">
          <section v-if="trends.length" class="account-card progress-card">
            <div class="progress-card-head">
              <div>
                <span class="account-kicker">{{ t('tasks.trendsKicker') }}</span>
                <h2 class="progress-card-title">{{ t('tasks.trendsTitle') }}</h2>
              </div>
            </div>
            <ProblemTrends :trends="trends" />
          </section>

          <div class="tasks-toolbar">
            <div class="segmented" role="tablist">
              <button
                :aria-selected="tab === 'active'"
                class="segmented-item"
                :class="{ 'segmented-item--active': tab === 'active' }"
                role="tab"
                type="button"
                @click="switchTab('active')"
              >
                {{ t('tasks.tabActive', { count: overview.active.length }) }}
              </button>
              <button
                :aria-selected="tab === 'archive'"
                class="segmented-item"
                :class="{ 'segmented-item--active': tab === 'archive' }"
                role="tab"
                type="button"
                @click="switchTab('archive')"
              >
                {{ t('tasks.tabArchive', { count: overview.archive.length }) }}
              </button>
            </div>
            <NuxtLink class="tasks-library-link" :to="localePath('/exercises')"
              >{{ t('tasks.library') }} →</NuxtLink
            >
          </div>

          <div v-if="shown.length" class="tasks-grid">
            <TaskCard
              v-for="task in shown"
              :key="task.id"
              :now="now"
              :task="task"
              @run="startRun"
              @update="update"
            />
          </div>
          <div v-else class="account-card tasks-empty">
            <p>{{ tab === 'active' ? t('tasks.emptyActive') : t('tasks.emptyArchive') }}</p>
            <div v-if="tab === 'active'" class="task-actions">
              <NuxtLink class="account-primary" :to="localePath('/')">{{ t('tasks.toPractice') }}</NuxtLink>
              <NuxtLink class="account-secondary" :to="localePath('/exercises')">{{
                t('tasks.library')
              }}</NuxtLink>
            </div>
          </div>
        </template>
      </template>
    </section>

    <ExerciseRunner
      v-if="running"
      :exercise-id="running.exerciseId"
      :task-id="running.id"
      @close="running = null"
      @done="attemptDone"
    />
  </div>
</template>
