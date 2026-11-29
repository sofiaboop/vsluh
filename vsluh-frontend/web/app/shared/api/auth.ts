import { apiFetch } from '~/shared/api/apiInstance'

export type PaymentMethod = 'card_ru' | 'telegram_stars' | 'card_foreign'

export interface ActivePlan {
  id: string
  dailyChecks: number
  /** До какого момента действует тариф, мс. */
  until: number
  paymentMethod: string
}

/** Профиль пользователя. На границе API snake_case превращается в camelCase (L1, правило 3). */
export interface AuthUser {
  id: string
  email: string
  name: string
  createdAt: number
  /** Бонусные разборы сверх дневной нормы: подарок за регистрацию. */
  credits: number
  /** Дневная норма: бесплатная или по тарифу. */
  dailyLimit: number
  dailyLeft: number
  /** Всего доступно прямо сейчас: остаток нормы плюс бонусные. */
  analysesLeft: number
  plan: ActivePlan | null
  /** Онлайн-подходы упражнений: дневная норма и остаток на сегодня. */
  exerciseLimit: number
  exercisesLeft: number
  /** Участник скрыл себя из публичного рейтинга. */
  boardHidden: boolean
}

export interface AuthSession {
  token: string
  user: AuthUser
}

interface PlanPayload {
  id: string
  daily_checks: number
  until: string
  payment_method: string
}

export interface UserPayload {
  id: string
  email: string
  name: string
  created_at: number
  credits: number
  daily_limit?: number
  daily_left?: number
  analyses_left?: number
  plan?: PlanPayload | null
  exercise_limit?: number
  exercises_left?: number
  board_hidden?: boolean
}

interface SessionPayload {
  token: string
  user: UserPayload
}

export function toUser(payload: UserPayload): AuthUser {
  const dailyLeft = payload.daily_left ?? 0
  return {
    id: payload.id,
    email: payload.email,
    name: payload.name,
    createdAt: payload.created_at,
    credits: payload.credits,
    dailyLimit: payload.daily_limit ?? 1,
    dailyLeft,
    analysesLeft: payload.analyses_left ?? dailyLeft + payload.credits,
    plan: payload.plan
      ? {
          id: payload.plan.id,
          dailyChecks: payload.plan.daily_checks,
          until: Date.parse(payload.plan.until),
          paymentMethod: payload.plan.payment_method,
        }
      : null,
    exerciseLimit: payload.exercise_limit ?? 10,
    exercisesLeft: payload.exercises_left ?? payload.exercise_limit ?? 10,
    boardHidden: payload.board_hidden ?? false,
  }
}

export async function registerUser(input: {
  name: string
  email: string
  password: string
}): Promise<AuthSession> {
  const payload = await apiFetch<SessionPayload>('/v1/auth/register', {
    method: 'POST',
    body: JSON.stringify({ name: input.name, email: input.email, password: input.password }),
  })
  return { token: payload.token, user: toUser(payload.user) }
}

export async function loginUser(input: { email: string; password: string }): Promise<AuthSession> {
  const payload = await apiFetch<SessionPayload>('/v1/auth/login', {
    method: 'POST',
    body: JSON.stringify({ email: input.email, password: input.password }),
  })
  return { token: payload.token, user: toUser(payload.user) }
}

export async function fetchMe(): Promise<AuthUser> {
  const payload = await apiFetch<{ user: UserPayload }>('/v1/auth/me')
  return toUser(payload.user)
}

/**
 * Подключает тариф. В тестовом режиме оплаты нет — месяц дарится.
 * 409 с датой окончания значит, что тариф уже действует.
 */
export async function subscribe(plan: string, paymentMethod: PaymentMethod): Promise<AuthUser> {
  const payload = await apiFetch<{ user: UserPayload }>('/v1/subscription', {
    method: 'POST',
    body: JSON.stringify({ plan, payment_method: paymentMethod }),
  })
  return toUser(payload.user)
}

export async function sendSupport(input: {
  name: string
  telegram: string
  email: string
  message: string
  path: string
}): Promise<void> {
  await apiFetch<void>('/v1/support', { method: 'POST', body: JSON.stringify(input) })
}

export async function updateProfile(input: { name?: string; boardHidden?: boolean }): Promise<AuthUser> {
  const payload = await apiFetch<{ user: UserPayload }>('/v1/auth/me', {
    method: 'PUT',
    body: JSON.stringify({ name: input.name, board_hidden: input.boardHidden }),
  })
  return toUser(payload.user)
}
