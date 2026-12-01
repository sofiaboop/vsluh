package domain

import "time"

const (
	// VerifyResendGap — не чаще одного письма за это время на вход.
	VerifyResendGap = 10 * time.Minute
	// VerifyReminderGap — напоминание при открытии сайта, если письма давно не было.
	VerifyReminderGap = 24 * time.Hour
	// VerifyGrace — сколько аккаунт живёт без подтверждения с первого письма.
	VerifyGrace = 24 * time.Hour
	// VerifyLinkTTL — срок жизни ссылки из письма.
	VerifyLinkTTL = 7 * 24 * time.Hour
)

// VerifyReason — повод отправить письмо подтверждения.
type VerifyReason string

const (
	VerifyOnRegister VerifyReason = "register"
	VerifyOnLogin    VerifyReason = "login"
	VerifyOnVisit    VerifyReason = "visit"
)

// ShouldSendVerify решает, пора ли слать письмо. Регистрация — всегда,
// вход — не чаще VerifyResendGap, визит — только если письма не было
// или последнее ушло больше суток назад.
func (u User) ShouldSendVerify(now time.Time, reason VerifyReason) bool {
	if u.EmailVerified {
		return false
	}
	since := now.Sub(time.Unix(u.VerifySentAt, 0))
	switch reason {
	case VerifyOnRegister:
		return true
	case VerifyOnLogin:
		return u.VerifySentAt == 0 || since >= VerifyResendGap
	default:
		return u.VerifySentAt == 0 || since >= VerifyReminderGap
	}
}

// VerifyDeadline — до какого момента (unix) аккаунт работает без подтверждения.
// Ноль — письмо ещё не уходило, срок не начался.
func (u User) VerifyDeadline() int64 {
	if u.EmailVerified || u.VerifyAskedAt == 0 {
		return 0
	}
	return u.VerifyAskedAt + int64(VerifyGrace/time.Second)
}

// VerifyOverdue — срок на подтверждение вышел.
func (u User) VerifyOverdue(now time.Time) bool {
	deadline := u.VerifyDeadline()
	return deadline != 0 && now.Unix() >= deadline
}

// MailLangs — языки писем; совпадают с локалями сайта.
var MailLangs = map[string]bool{
	"ru": true, "en": true, "es": true, "pt": true, "fr": true,
	"de": true, "it": true, "pl": true, "tr": true, "ar": true,
}

// NormalizeLang оставляет только поддержанный язык, иначе пусто.
func NormalizeLang(lang string) string {
	if MailLangs[lang] {
		return lang
	}
	return ""
}
