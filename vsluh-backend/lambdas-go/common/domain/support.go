package domain

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Ограничения формы «Напиши нам». Те же правила проверяет фронт.
const (
	MaxSupportMessage = 2000
	MaxSupportName    = 80
)

var telegramRe = regexp.MustCompile(`^@?[A-Za-z0-9_]{3,32}$`)

// Тексты ошибок совпадают с ответами API.
var (
	ErrSupportMessageRequired = errors.New("message is required")
	ErrSupportMessageTooLong  = errors.New("message is too long")
	ErrSupportContactRequired = errors.New("contact is required")
	ErrSupportInvalidEmail    = errors.New("invalid email")
	ErrSupportInvalidTelegram = errors.New("invalid telegram")
	ErrSupportNameTooLong     = errors.New("name is too long")
)

// SupportMessage — обращение из формы обратной связи.
type SupportMessage struct {
	Name     string `json:"name"`
	Telegram string `json:"telegram"`
	Email    string `json:"email"`
	Message  string `json:"message"`
	Path     string `json:"path"`
}

// Normalize убирает пробелы по краям и приводит почту к нижнему регистру.
func (m SupportMessage) Normalize() SupportMessage {
	return SupportMessage{
		Name:     strings.TrimSpace(m.Name),
		Telegram: strings.TrimSpace(m.Telegram),
		Email:    NormalizeEmail(m.Email),
		Message:  strings.TrimSpace(m.Message),
		Path:     TruncateRunes(strings.TrimSpace(m.Path), MaxEventPath),
	}
}

// Validate проверяет уже нормализованное обращение: нужен текст и хотя бы
// один способ ответить.
func (m SupportMessage) Validate() error {
	switch {
	case m.Message == "":
		return ErrSupportMessageRequired
	case utf8.RuneCountInString(m.Message) > MaxSupportMessage:
		return ErrSupportMessageTooLong
	case m.Email == "" && m.Telegram == "":
		return ErrSupportContactRequired
	case m.Email != "" && ValidateEmail(m.Email) != nil:
		return ErrSupportInvalidEmail
	case m.Telegram != "" && !telegramRe.MatchString(m.Telegram):
		return ErrSupportInvalidTelegram
	case utf8.RuneCountInString(m.Name) > MaxSupportName:
		return ErrSupportNameTooLong
	}
	return nil
}
