import library from '#exercise-library'
import { EXERCISES_AR } from '~/shared/data/exercises.ar'
import { EXERCISES_DE } from '~/shared/data/exercises.de'
import { EXERCISES_EN } from '~/shared/data/exercises.en'
import { EXERCISES_ES } from '~/shared/data/exercises.es'
import { EXERCISES_FR } from '~/shared/data/exercises.fr'
import { EXERCISES_IT } from '~/shared/data/exercises.it'
import { EXERCISES_PL } from '~/shared/data/exercises.pl'
import { EXERCISES_PT } from '~/shared/data/exercises.pt'
import { EXERCISES_RU } from '~/shared/data/exercises.ru'
import { EXERCISES_TR } from '~/shared/data/exercises.tr'

export type ProblemId = 'fillers' | 'repeats' | 'pauses' | 'pace_fast' | 'pace_slow' | 'short'

export interface ProblemRule {
  id: ProblemId
  better: 'lower' | 'higher'
  detect: number
  target: number
  min_words: number
  min_count: number
}

export interface ExerciseRule {
  id: string
  problem: ProblemId | ''
  level: number
  online: boolean
  period_days: number
  sets_total: number
  attempt_sec: number
}

export interface ProblemText {
  title: string
  description: string
  /** Единица метрики: «на 100 слов», «слов в минуту». */
  unit: string
}

export interface ExerciseText {
  title: string
  summary: string
  /** Когда это упражнение назначается. */
  when: string
  steps: string[]
  /** Короткая установка перед онлайн-попыткой; пусто у офлайн-упражнений. */
  prompt: string
}

export interface ExerciseTexts {
  problems: Record<ProblemId, ProblemText>
  exercises: Record<string, ExerciseText>
}

export interface Exercise extends ExerciseRule, ExerciseText {}

/** Правила библиотеки: тот же файл читает бэкенд (common/exercises/library.json). */
export const PROBLEMS = library.problems as ProblemRule[]
export const EXERCISE_RULES = library.exercises as ExerciseRule[]

const TEXTS: Record<string, ExerciseTexts> = {
  ar: EXERCISES_AR,
  de: EXERCISES_DE,
  en: EXERCISES_EN,
  es: EXERCISES_ES,
  fr: EXERCISES_FR,
  it: EXERCISES_IT,
  pl: EXERCISES_PL,
  pt: EXERCISES_PT,
  ru: EXERCISES_RU,
  tr: EXERCISES_TR,
}

export function exerciseTexts(locale: string): ExerciseTexts {
  return TEXTS[locale] ?? TEXTS.en ?? EXERCISES_RU
}

export function exercisesFor(locale: string): Exercise[] {
  const texts = exerciseTexts(locale)
  return EXERCISE_RULES.map((rule) => ({ ...rule, ...texts.exercises[rule.id]! }))
}

export function exerciseById(id: string, locale: string): Exercise | null {
  const rule = EXERCISE_RULES.find((e) => e.id === id)
  if (!rule) return null
  return { ...rule, ...exerciseTexts(locale).exercises[rule.id]! }
}

export function problemRule(id: string): ProblemRule | null {
  return PROBLEMS.find((p) => p.id === id) ?? null
}

export function problemText(id: string, locale: string): ProblemText | null {
  return exerciseTexts(locale).problems[id as ProblemId] ?? null
}

/** Значение метрики как показываем: темп — целым, остальное — с одним знаком. */
export function formatValue(problem: string, value: number, locale = 'ru'): string {
  const whole = problem === 'pace_fast' || problem === 'pace_slow' || problem === 'short'
  return new Intl.NumberFormat(locale, { maximumFractionDigits: whole ? 0 : 1 }).format(value)
}

/**
 * Изменение значения со знаком его движения: паразитов стало меньше на 34% — «−34%»,
 * темп вырос на 10% — «+10%». На вход — улучшение в процентах, как его считает бэкенд.
 */
export function formatChange(problem: string, improvementPct: number): string {
  const pct = Math.round(Math.abs(improvementPct))
  if (pct === 0) return '0%'
  const higher = problemRule(problem)?.better === 'higher'
  const up = higher ? improvementPct > 0 : improvementPct < 0
  return `${up ? '+' : '−'}${pct}%`
}

/** Улучшение value к baseline в процентах, как в бэкенде: положительное — лучше. */
export function improvementPct(problem: string, baseline: number, value: number): number {
  if (!baseline) return 0
  const higher = problemRule(problem)?.better === 'higher'
  return ((higher ? value - baseline : baseline - value) / baseline) * 100
}
