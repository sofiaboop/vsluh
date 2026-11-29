import { apiFetch } from '~/shared/api/apiInstance'
import { toMetrics, type CheckMetrics, type MetricsPayload } from '~/shared/api/checks'

export type TaskStatus = 'active' | 'done' | 'not_done'

export interface TaskMeasurement {
  at: number
  checkId: string
  value: number
}

export interface TaskAttempt {
  at: number
  value: number
  score: number
  passed: boolean
}

export interface Task {
  id: string
  exerciseId: string
  problem: string
  level: number
  status: TaskStatus
  source: 'auto' | 'escalation' | 'manual'
  assignedAt: number
  dueAt: number
  closedAt: number
  setsTotal: number
  setsDone: number
  baseline: number
  hasBaseline: boolean
  /** Усиленное: прошлое упражнение не дало улучшения. */
  escalated: boolean
  measurements: TaskMeasurement[]
  attempts: TaskAttempt[]
}

export interface TaskProgress {
  taskId: string
  exerciseId: string
  problem: string
  baseline: number
  value: number
  target: number
  /** Улучшение к базе в процентах; отрицательное — стало хуже. */
  changePct: number
  met: boolean
}

/** Что разбор поменял в заданиях: новые и прогресс по активным. */
export interface TaskPlan {
  created: Task[]
  progress: TaskProgress[]
}

export interface ProblemTrend {
  problem: string
  better: 'lower' | 'higher'
  target: number
  series: { at: number; value: number }[]
  changePct: number
  met: boolean
  active: boolean
}

export interface TasksOverview {
  active: Task[]
  archive: Task[]
  problems: ProblemTrend[]
  /** Время сервера, unix-секунды: просрочку считаем по нему, а не по часам телефона. */
  now: number
}

interface TaskPayload {
  id: string
  exercise_id: string
  problem: string
  level: number
  status: TaskStatus
  source: Task['source']
  assigned_at: number
  due_at: number
  closed_at?: number
  sets_total: number
  sets_done: number
  baseline: number
  has_baseline: boolean
  escalated?: boolean
  measurements: { at: number; check_id: string; value: number }[] | null
  attempts: TaskAttempt[] | null
}

interface ProgressPayload {
  task_id: string
  exercise_id: string
  problem: string
  baseline: number
  value: number
  target: number
  change_pct: number
  met: boolean
}

export interface TaskPlanPayload {
  created: TaskPayload[] | null
  progress: ProgressPayload[] | null
}

export function toTask(p: TaskPayload): Task {
  return {
    id: p.id,
    exerciseId: p.exercise_id,
    problem: p.problem,
    level: p.level,
    status: p.status,
    source: p.source,
    assignedAt: p.assigned_at,
    dueAt: p.due_at,
    closedAt: p.closed_at ?? 0,
    setsTotal: p.sets_total,
    setsDone: p.sets_done,
    baseline: p.baseline,
    hasBaseline: p.has_baseline,
    escalated: p.escalated ?? false,
    measurements: (p.measurements ?? []).map((m) => ({ at: m.at, checkId: m.check_id, value: m.value })),
    attempts: p.attempts ?? [],
  }
}

export function toTaskPlan(p: TaskPlanPayload): TaskPlan {
  return {
    created: (p.created ?? []).map(toTask),
    progress: (p.progress ?? []).map((x) => ({
      taskId: x.task_id,
      exerciseId: x.exercise_id,
      problem: x.problem,
      baseline: x.baseline,
      value: x.value,
      target: x.target,
      changePct: x.change_pct,
      met: x.met,
    })),
  }
}

export async function fetchTasks(): Promise<TasksOverview> {
  const p = await apiFetch<{
    active: TaskPayload[] | null
    archive: TaskPayload[] | null
    problems: (Omit<ProblemTrend, 'changePct'> & { change_pct: number })[] | null
    now: number
  }>('/v1/tasks')
  return {
    active: (p.active ?? []).map(toTask),
    archive: (p.archive ?? []).map(toTask),
    problems: (p.problems ?? []).map((x) => ({
      problem: x.problem,
      better: x.better,
      target: x.target,
      series: x.series ?? [],
      changePct: x.change_pct,
      met: x.met,
      active: x.active,
    })),
    now: p.now,
  }
}

export async function createTask(exerciseId: string): Promise<Task> {
  const p = await apiFetch<{ task: TaskPayload }>('/v1/tasks', {
    method: 'POST',
    body: JSON.stringify({ exercise_id: exerciseId }),
  })
  return toTask(p.task)
}

export async function addTaskSet(id: string): Promise<Task> {
  const p = await apiFetch<{ task: TaskPayload }>(`/v1/tasks/${encodeURIComponent(id)}/set`, {
    method: 'POST',
  })
  return toTask(p.task)
}

export async function closeTask(id: string, outcome: 'done' | 'not_done'): Promise<Task> {
  const p = await apiFetch<{ task: TaskPayload }>(`/v1/tasks/${encodeURIComponent(id)}/close`, {
    method: 'POST',
    body: JSON.stringify({ outcome }),
  })
  return toTask(p.task)
}

export interface AttemptResult {
  value: number
  target: number
  baseline: number
  hasBaseline: boolean
  changePct: number
  score: number
  passed: boolean
}

export async function submitAttempt(input: {
  exerciseId: string
  audioBase64: string
  format: string
  language: string
  durationSec: number
  taskId?: string
}): Promise<{
  result: AttemptResult
  metrics: CheckMetrics
  transcript: string
  task: Task | null
  exercisesLeft: number | null
}> {
  const p = await apiFetch<{
    result: Omit<AttemptResult, 'hasBaseline' | 'changePct'> & { has_baseline: boolean; change_pct: number }
    metrics: MetricsPayload
    transcript: string
    task: TaskPayload | null
    exercises_left?: number
  }>(`/v1/exercises/${encodeURIComponent(input.exerciseId)}/attempts`, {
    method: 'POST',
    body: JSON.stringify({
      audio_base64: input.audioBase64,
      format: input.format,
      language: input.language,
      duration_sec: input.durationSec,
      task_id: input.taskId ?? '',
    }),
  })
  return {
    result: {
      value: p.result.value,
      target: p.result.target,
      baseline: p.result.baseline,
      hasBaseline: p.result.has_baseline,
      changePct: p.result.change_pct,
      score: p.result.score,
      passed: p.result.passed,
    },
    metrics: toMetrics(p.metrics),
    transcript: p.transcript,
    task: p.task ? toTask(p.task) : null,
    exercisesLeft: p.exercises_left ?? null,
  }
}

export interface BoardRow {
  place: number
  name: string
  initials: string
  attempts: number
  me: boolean
}

export interface Board {
  period: 'all' | 'today'
  total: number
  top: BoardRow[]
  around: BoardRow[]
  me: BoardRow | null
  /** Зритель скрыл себя из рейтинга в профиле. */
  hidden: boolean
}

export async function fetchLeaderboard(period: 'all' | 'today'): Promise<Board> {
  const p = await apiFetch<{ board: Board }>(`/v1/leaderboard?period=${period}`)
  return { ...p.board, top: p.board.top ?? [], around: p.board.around ?? [], hidden: p.board.hidden ?? false }
}
