package domain

import (
	"errors"
	"time"
)

// FreeDailyChecks — бесплатные разборы в сутки без подписки. Сутки считаем по UTC.
const FreeDailyChecks = 1

// Plan — тариф подписки: сколько разборов в сутки и на сколько дней.
type Plan struct {
	DailyChecks int
	Days        int
}

// Plans — справочник тарифов. Ключ — идентификатор, который присылает фронт.
var Plans = map[string]Plan{
	"basic": {DailyChecks: 5, Days: 30},
}

// PaymentMethods — способы оплаты, которые показывает фронт. Платежей пока нет:
// подписка включается в тестовом режиме, способ только запоминаем.
var PaymentMethods = map[string]bool{
	"card_ru":        true,
	"telegram_stars": true,
	"card_foreign":   true,
}

// ErrPlanActive — подписка уже действует, второй раз её не включаем.
var ErrPlanActive = errors.New("subscription already active")

// SpendSource — откуда списан разбор: из суточного лимита или из бонусных кредитов.
// Возврат при неудачном разборе идёт туда же, откуда списали.
type SpendSource string

const (
	SpendNone    SpendSource = ""
	SpendDaily   SpendSource = "daily"
	SpendCredits SpendSource = "credits"
)

// QuotaDay — ключ суток лимита, YYYY-MM-DD по UTC.
func QuotaDay(now time.Time) string {
	return now.UTC().Format("2006-01-02")
}

// FormatPlanUntil пишет срок подписки в UTC: строки одной ширины сравниваются
// в DynamoDB лексикографически так же, как время.
func FormatPlanUntil(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

// ActivePlan возвращает действующий тариф. Неизвестный тариф или истёкший
// срок — подписки нет.
func (u User) ActivePlan(now time.Time) (Plan, bool) {
	plan, ok := Plans[u.Plan]
	if !ok || u.PlanUntil == "" {
		return Plan{}, false
	}
	until, err := time.Parse(time.RFC3339, u.PlanUntil)
	if err != nil || !until.After(now) {
		return Plan{}, false
	}
	return plan, true
}

// DailyLimit — сколько разборов положено на сегодня.
func (u User) DailyLimit(now time.Time) int {
	if plan, ok := u.ActivePlan(now); ok {
		return plan.DailyChecks
	}
	return FreeDailyChecks
}

// DailyUsed — сколько разборов уже списано сегодня. Счётчик прошлых суток
// не действует: лимит обнуляется сменой даты, а не отдельной записью.
func (u User) DailyUsed(now time.Time) int {
	if u.QuotaDay != QuotaDay(now) {
		return 0
	}
	return u.QuotaUsed
}

// DailyLeft — остаток суточного лимита.
func (u User) DailyLeft(now time.Time) int {
	left := u.DailyLimit(now) - u.DailyUsed(now)
	if left < 0 {
		return 0
	}
	return left
}

// AnalysesLeft — всего доступных разборов: остаток дня плюс бонусные кредиты.
func (u User) AnalysesLeft(now time.Time) int {
	credits := u.Credits
	if credits < 0 {
		credits = 0
	}
	return u.DailyLeft(now) + credits
}

// NextSpendSource решает, откуда списать следующий разбор: сначала суточный
// лимит, потом бонусные кредиты. Атомарность держат условия записи в репозитории,
// здесь — только порядок.
func (u User) NextSpendSource(now time.Time) SpendSource {
	switch {
	case u.DailyLeft(now) > 0:
		return SpendDaily
	case u.Credits >= 1:
		return SpendCredits
	default:
		return SpendNone
	}
}

// PlanView — подписка в ответе API. Без действующей подписки поле равно null.
type PlanView struct {
	ID            string `json:"id"`
	DailyChecks   int    `json:"daily_checks"`
	Until         string `json:"until"`
	PaymentMethod string `json:"payment_method"`
}

// Profile — пользователь в ответе API: запись плюс посчитанные на момент
// запроса остатки. Хеш пароля и сырые счётчики лимита наружу не уходят.
type Profile struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	CreatedAt    int64     `json:"created_at"`
	Credits      int       `json:"credits"`
	DailyLimit   int       `json:"daily_limit"`
	DailyLeft    int       `json:"daily_left"`
	AnalysesLeft int       `json:"analyses_left"`
	Plan         *PlanView `json:"plan"`
	// ExerciseLimit и ExercisesLeft — онлайн-подходы упражнений на сегодня.
	ExerciseLimit int  `json:"exercise_limit"`
	ExercisesLeft int  `json:"exercises_left"`
	BoardHidden   bool `json:"board_hidden"`
	// EmailVerified — адрес подтверждён. ConfirmEmail — показать баннер «Подтверди почту»:
	// не подтверждён и письма вообще отправляются (решает хендлер). VerifyDeadline — срок (unix), 0 — нет.
	EmailVerified  bool  `json:"email_verified"`
	ConfirmEmail   bool  `json:"confirm_email"`
	VerifyDeadline int64 `json:"verify_deadline,omitempty"`
}

// ExerciseDailyLimit — бесплатных онлайн-подходов упражнений в сутки (UTC).
// Распознавание платное, а без лимита упражнение превращается в бесплатный разбор.
const ExerciseDailyLimit = 10

// ExercisesLeft — сколько онлайн-подходов осталось на сегодня.
func (u User) ExercisesLeft(now time.Time) int {
	if u.ExerciseDay != QuotaDay(now) {
		return ExerciseDailyLimit
	}
	return max(ExerciseDailyLimit-u.ExerciseUsed, 0)
}

// Profile собирает ответ API для пользователя.
func (u User) Profile(now time.Time) Profile {
	p := Profile{
		ID:            u.ID,
		Email:         u.Email,
		Name:          u.Name,
		CreatedAt:     u.CreatedAt,
		Credits:       u.Credits,
		DailyLimit:    u.DailyLimit(now),
		DailyLeft:     u.DailyLeft(now),
		AnalysesLeft:  u.AnalysesLeft(now),
		ExerciseLimit: ExerciseDailyLimit,
		ExercisesLeft: u.ExercisesLeft(now),
		BoardHidden:   u.BoardHidden,
		EmailVerified: u.EmailVerified,
	}
	if plan, ok := u.ActivePlan(now); ok {
		p.Plan = &PlanView{
			ID:            u.Plan,
			DailyChecks:   plan.DailyChecks,
			Until:         u.PlanUntil,
			PaymentMethod: u.PlanPayment,
		}
	}
	return p
}
