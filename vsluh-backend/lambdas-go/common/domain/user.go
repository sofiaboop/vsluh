package domain

import (
	"errors"
	"regexp"
	"strings"
)

// MinPasswordLen дублирует ограничение формы на фронте (см. L1, правило 2).
const MinPasswordLen = 6

// MaxNameLen ограничивает отображаемое имя, чтобы оно помещалось в интерфейс.
const MaxNameLen = 64

// MaxProfileNameLen — предел имени при правке профиля. Тот же предел держит форма на фронте.
const MaxProfileNameLen = 60

// SignupCredits — подарок за регистрацию: два разбора сверх ежедневного бесплатного.
const SignupCredits = 2

var (
	ErrInvalidEmail    = errors.New("invalid email")
	ErrInvalidPassword = errors.New("password is too short")
	ErrInvalidName     = errors.New("invalid name")
	ErrNameRequired    = errors.New("name is required")
	ErrNameTooLong     = errors.New("name is too long")
)

// emailRe — намеренно нестрогая проверка формы адреса: отсечь опечатки до отправки
// письма, а не валидировать RFC 5322. Владение адресом доказывает ссылка из письма.
var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@.]+(\.[^\s@.]+)+$`)

// User — учётная запись пользователя. Хеш пароля наружу не отдаётся никогда.
// В ответы API уходит не сама запись, а Profile с посчитанными остатками.
type User struct {
	ID           string `json:"id"         dynamodbav:"user_id"`
	Email        string `json:"email"      dynamodbav:"email"`
	Name         string `json:"name"       dynamodbav:"name"`
	PasswordHash string `json:"-"          dynamodbav:"password_hash"`
	CreatedAt    int64  `json:"created_at" dynamodbav:"created_at"`
	// Credits — бонусные разборы сверх суточного лимита. У записей, созданных
	// до появления баланса, атрибута нет, и DynamoDB вернёт ноль — это верное поведение.
	Credits int `json:"credits" dynamodbav:"credits"`
	// Plan, PlanUntil, PlanPayment — подписка: тариф, срок (RFC3339, UTC) и способ оплаты.
	Plan        string `json:"-" dynamodbav:"plan,omitempty"`
	PlanUntil   string `json:"-" dynamodbav:"plan_until,omitempty"`
	PlanPayment string `json:"-" dynamodbav:"plan_payment,omitempty"`
	// QuotaDay и QuotaUsed — суточный лимит: за какие сутки (UTC) и сколько списано.
	QuotaDay  string `json:"-" dynamodbav:"quota_day,omitempty"`
	QuotaUsed int    `json:"-" dynamodbav:"quota_used,omitempty"`
	// Счётчики рейтинга: попытки за всё время и за сутки AttemptsDay (UTC).
	// Попытка — разбор ответа или сданное онлайн-упражнение.
	AttemptsTotal int    `json:"-" dynamodbav:"attempts_total,omitempty"`
	AttemptsDay   string `json:"-" dynamodbav:"attempts_day,omitempty"`
	AttemptsToday int    `json:"-" dynamodbav:"attempts_today,omitempty"`
	// ExerciseDay и ExerciseUsed — суточный лимит бесплатных онлайн-упражнений.
	ExerciseDay  string `json:"-" dynamodbav:"exercise_day,omitempty"`
	ExerciseUsed int    `json:"-" dynamodbav:"exercise_used,omitempty"`
	// BoardHidden — участник попросил не показывать его в публичном рейтинге.
	BoardHidden bool `json:"-" dynamodbav:"board_hidden,omitempty"`
	// EmailVerified — владелец открыл ссылку из письма. VerifyAskedAt — когда письмо
	// ушло впервые (от него считается срок), VerifySentAt — последняя отправка (unix).
	EmailVerified bool  `json:"-" dynamodbav:"email_verified,omitempty"`
	VerifyAskedAt int64 `json:"-" dynamodbav:"verify_asked_at,omitempty"`
	VerifySentAt  int64 `json:"-" dynamodbav:"verify_sent_at,omitempty"`
	// Lang — язык интерфейса при последнем входе: на нём пишем письма.
	Lang string `json:"-" dynamodbav:"lang,omitempty"`
}

// NormalizeEmail приводит адрес к ключу таблицы: регистр и пробелы не различаем.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// NormalizeName убирает лишние пробелы вокруг имени.
func NormalizeName(name string) string {
	return strings.TrimSpace(name)
}

// ValidateEmail проверяет уже нормализованный адрес.
func ValidateEmail(email string) error {
	if len(email) > 254 || !emailRe.MatchString(email) {
		return ErrInvalidEmail
	}
	return nil
}

// ValidatePassword проверяет длину пароля. bcrypt режет всё после 72 байт,
// поэтому длинные пароли отклоняем явно, а не молча обрезаем.
func ValidatePassword(password string) error {
	if len([]rune(password)) < MinPasswordLen || len(password) > 72 {
		return ErrInvalidPassword
	}
	return nil
}

// ValidateName проверяет отображаемое имя.
func ValidateName(name string) error {
	if name == "" || len([]rune(name)) > MaxNameLen {
		return ErrInvalidName
	}
	return nil
}

// ValidateProfileName проверяет уже нормализованное имя при правке профиля.
// Тексты ошибок совпадают с ответами API.
func ValidateProfileName(name string) error {
	switch {
	case name == "":
		return ErrNameRequired
	case len([]rune(name)) > MaxProfileNameLen:
		return ErrNameTooLong
	}
	return nil
}
