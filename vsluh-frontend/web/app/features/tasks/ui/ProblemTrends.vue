<script setup lang="ts">
import type { ProblemTrend } from '~/shared/api/tasks'
import { formatChange, formatValue, problemText } from '~/shared/lib/exercises'

/** Как меняется каждая ошибка от разбора к разбору: линия замеров и итог к первому. */
const props = defineProps<{ trends: ProblemTrend[] }>()
const { t, locale } = useI18n()

const W = 120
const H = 32

const rows = computed(() =>
  props.trends
    .filter((trend) => trend.series.length)
    .map((trend) => {
      const values = trend.series.map((p) => p.value)
      const lo = Math.min(...values, trend.target)
      const hi = Math.max(...values, trend.target)
      const span = hi - lo || 1
      const y = (v: number) => Math.round((H - 3 - ((v - lo) / span) * (H - 6)) * 10) / 10
      const x = (i: number) =>
        values.length === 1 ? W / 2 : Math.round((i / (values.length - 1)) * W * 10) / 10
      return {
        trend,
        text: problemText(trend.problem, locale.value),
        last: values.at(-1)!,
        line: values.map((v, i) => `${x(i)},${y(v)}`).join(' '),
        dot: { x: x(values.length - 1), y: y(values.at(-1)!) },
        goal: y(trend.target),
        count: values.length,
      }
    }),
)
</script>

<template>
  <ul class="trend-list">
    <li v-for="row in rows" :key="row.trend.problem" class="trend-row">
      <div class="trend-name">
        <strong>{{ row.text?.title }}</strong>
        <small>{{ t('tasks.trendChecks', row.count) }}</small>
      </div>
      <svg
        v-if="row.count > 1"
        aria-hidden="true"
        class="trend-spark"
        :viewBox="`-3 0 ${W + 6} ${H}`"
        preserveAspectRatio="none"
      >
        <line class="trend-goal" x1="0" :x2="W" :y1="row.goal" :y2="row.goal" />
        <polyline :points="row.line" />
        <circle :cx="row.dot.x" :cy="row.dot.y" r="2.6" />
      </svg>
      <span v-else aria-hidden="true" class="trend-spark" />
      <div class="trend-value">
        <strong>{{ formatValue(row.trend.problem, row.last, locale) }}</strong>
        <small>{{ row.text?.unit }}</small>
      </div>
      <span
        class="trend-change"
        :class="{
          'is-better': row.trend.changePct > 0,
          'is-worse': row.trend.changePct < 0,
          'is-met': row.trend.met,
        }"
      >
        {{
          row.trend.met
            ? t('tasks.met')
            : row.count > 1
              ? formatChange(row.trend.problem, row.trend.changePct)
              : t('tasks.firstMeasure')
        }}
      </span>
    </li>
  </ul>
</template>
