import { ApiError } from '~/shared/api/apiInstance'
import { fetchMe, loginUser, registerUser, type AuthUser } from '~/shared/api/auth'
import { track } from '~/shared/lib/analytics'
import { clearAuthToken, getAuthToken, setAuthToken } from '~/shared/lib/authToken'

export type AuthMode = 'login' | 'register'

export interface AuthFormPayload {
  name?: string
  email: string
  password: string
}

/** Ключ строки в i18n (`auth.errors.*`), а не готовый текст: язык выбирается в рантайме. */
function errorKey(error: unknown): string {
  if (!(error instanceof ApiError)) return 'auth.errors.network'
  switch (error.status) {
    case 401:
      return 'auth.errors.invalidCredentials'
    case 409:
      return 'auth.errors.emailTaken'
    case 422:
      return 'auth.errors.invalidInput'
    case 503:
      return 'auth.errors.unavailable'
    default:
      return 'auth.errors.network'
  }
}

export function useAuth() {
  const localePath = useLocalePath()
  const i18n = useNuxtApp().$i18n
  const lang = () => i18n.locale.value
  const user = useState<AuthUser | null>('auth-user', () => null)
  const dialogMode = useState<AuthMode | null>('auth-dialog', () => null)
  const pending = useState('auth-pending', () => false)
  const errorKeyRef = useState<string | null>('auth-error', () => null)
  // Сколько кредитов подарили при регистрации. Число запоминаем отдельно от баланса:
  // поздравление должно говорить про подарок, а не про текущий остаток.
  const giftCredits = useState<number | null>('auth-gift', () => null)
  // Пока сессия поднимается по сохранённому токену, пользователь ещё не гость:
  // экраны обязаны показывать ожидание, а не предложение войти.
  const sessionRestoring = useState('auth-restoring', () => false)

  const isAuthenticated = computed(() => user.value !== null)
  const userName = computed(() => user.value?.name ?? '')
  const credits = computed(() => user.value?.credits ?? 0)
  /** Сколько разборов доступно прямо сейчас: остаток дневной нормы плюс бонусные. */
  const analysesLeft = computed(() => user.value?.analysesLeft ?? 0)
  const plan = computed(() => {
    const current = user.value?.plan
    return current && current.until > Date.now() ? current : null
  })

  function openAuth(mode: AuthMode) {
    errorKeyRef.value = null
    dialogMode.value = mode
    track('auth_open', { mode })
  }

  function closeAuth() {
    errorKeyRef.value = null
    dialogMode.value = null
  }

  /** Возвращает true, если вход удался: диалогу этого хватает, чтобы закрыться. */
  async function submitAuth(payload: AuthFormPayload): Promise<boolean> {
    if (pending.value) return false

    pending.value = true
    errorKeyRef.value = null
    try {
      const session =
        dialogMode.value === 'register'
          ? await registerUser({
              name: payload.name?.trim() ?? '',
              email: payload.email.trim(),
              password: payload.password,
              lang: lang(),
            })
          : await loginUser({ email: payload.email.trim(), password: payload.password, lang: lang() })

      setAuthToken(session.token)
      const registered = dialogMode.value === 'register'
      user.value = session.user
      dialogMode.value = null
      giftCredits.value = registered && session.user.credits > 0 ? session.user.credits : null
      track(registered ? 'register_submit' : 'login_submit')
      return true
    } catch (error) {
      errorKeyRef.value = errorKey(error)
      return false
    } finally {
      pending.value = false
    }
  }

  /**
   * Восстанавливает сессию по сохранённому токену. Токен может быть просрочен
   * или подписан прежним секретом — тогда просто забываем его.
   */
  async function restoreSession(): Promise<void> {
    if (!getAuthToken() || user.value) return
    sessionRestoring.value = true
    try {
      user.value = await fetchMe(lang())
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) {
        clearAuthToken()
      }
      user.value = null
    } finally {
      sessionRestoring.value = false
    }
  }

  /** Остатки после списания разбора: профиль перечитывать ради двух чисел не нужно. */
  function setBalance(balance: { credits: number; dailyLeft?: number; analysesLeft?: number }) {
    if (!user.value) return
    const dailyLeft = balance.dailyLeft ?? user.value.dailyLeft
    user.value = {
      ...user.value,
      credits: balance.credits,
      dailyLeft,
      analysesLeft: balance.analysesLeft ?? dailyLeft + balance.credits,
    }
  }

  function setUser(value: AuthUser) {
    user.value = value
  }

  /** Перечитывает профиль: дневная норма обнуляется в полночь по UTC. */
  async function refreshUser() {
    if (!user.value) return
    try {
      user.value = await fetchMe()
    } catch {
      // старые цифры лучше пустоты: перечитаем на следующем заходе
    }
  }

  function closeGift() {
    giftCredits.value = null
  }

  /** Кнопка с остатком разборов и «Купить» ведут на страницу тарифа. */
  async function openBuy(source = 'unknown') {
    track('subscription_click', { source })
    await navigateTo(localePath('/subscription'))
  }

  function logout() {
    clearAuthToken()
    user.value = null
    dialogMode.value = null
    errorKeyRef.value = null
    giftCredits.value = null
    track('logout')
  }

  return {
    user,
    isAuthenticated,
    sessionRestoring,
    userName,
    credits,
    analysesLeft,
    plan,
    giftCredits,
    dialogMode,
    pending,
    errorKey: errorKeyRef,
    openAuth,
    closeAuth,
    submitAuth,
    setBalance,
    setUser,
    refreshUser,
    closeGift,
    openBuy,
    restoreSession,
    logout,
  }
}
