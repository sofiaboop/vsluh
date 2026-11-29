package domain

import (
	"errors"
	"math"
	"strings"
	"unicode/utf8"
)

// Ограничения отзыва. Те же правила проверяет форма на фронте.
const (
	MinReviewStars   = 0
	MaxReviewStars   = 5
	MaxReviewText    = 1000
	MaxReviewName    = 40
	MaxReviewCheckID = 64
	MaxReviewLocale  = 8
)

// Тексты ошибок совпадают с ответами API.
var (
	ErrReviewStarsRange    = errors.New("stars must be between 0 and 5")
	ErrReviewTextTooLong   = errors.New("text is too long")
	ErrReviewCheckRequired = errors.New("check_id is required")
	ErrReviewCheckInvalid  = errors.New("invalid check_id")
	ErrReviewAlreadyExists = errors.New("review already exists")
	ErrReviewCheckNotFound = errors.New("check not found")
	ErrReviewNotFound      = errors.New("review not found")
)

// ReviewInput — тело POST /v1/reviews. Stars — указатель: ноль звёзд
// допустим, а пропущенное поле — нет.
type ReviewInput struct {
	CheckID string `json:"check_id"`
	Stars   *int   `json:"stars"`
	Text    string `json:"text"`
	Locale  string `json:"locale"`
}

// Review — опубликованный отзыв. Почта автора хранится, но наружу не уходит.
type Review struct {
	ID        string `json:"id"         dynamodbav:"review_id"`
	Name      string `json:"name"       dynamodbav:"name"`
	Stars     int    `json:"stars"      dynamodbav:"stars"`
	Text      string `json:"text"       dynamodbav:"text,omitempty"`
	Locale    string `json:"locale"     dynamodbav:"locale,omitempty"`
	CreatedAt int64  `json:"created_at" dynamodbav:"created_at"`
	CheckID   string `json:"-"          dynamodbav:"check_id"`
	Email     string `json:"-"          dynamodbav:"user_email"`
}

// ReviewStats — сводка по всем отзывам: сколько, средняя оценка и раскладка по звёздам.
type ReviewStats struct {
	Count   int     `json:"count"`
	Average float64 `json:"average"`
	// Breakdown[i] — число отзывов с i звёздами.
	Breakdown [MaxReviewStars + 1]int `json:"breakdown"`
}

// Normalize обрезает пробелы, сжимает пустые строки в тексте и ограничивает локаль.
func (in ReviewInput) Normalize() ReviewInput {
	text := strings.ReplaceAll(strings.TrimSpace(in.Text), "\r\n", "\n")
	for strings.Contains(text, "\n\n\n") {
		text = strings.ReplaceAll(text, "\n\n\n", "\n\n")
	}
	return ReviewInput{
		CheckID: strings.TrimSpace(in.CheckID),
		Stars:   in.Stars,
		Text:    text,
		Locale:  TruncateRunes(strings.ToLower(strings.TrimSpace(in.Locale)), MaxReviewLocale),
	}
}

// Validate проверяет уже нормализованный отзыв.
func (in ReviewInput) Validate() error {
	switch {
	case in.CheckID == "":
		return ErrReviewCheckRequired
	case len(in.CheckID) > MaxReviewCheckID || strings.ContainsAny(in.CheckID, "#/ "):
		return ErrReviewCheckInvalid
	case in.Stars == nil || *in.Stars < MinReviewStars || *in.Stars > MaxReviewStars:
		return ErrReviewStarsRange
	case utf8.RuneCountInString(in.Text) > MaxReviewText:
		return ErrReviewTextTooLong
	}
	return nil
}

// ReviewName показывает только имя без фамилии: отзыв публичный.
func ReviewName(full string) string {
	fields := strings.Fields(full)
	if len(fields) == 0 {
		return ""
	}
	return TruncateRunes(fields[0], MaxReviewName)
}

// NewReviewStats собирает сводку из счётчиков, которые хранит таблица.
func NewReviewStats(breakdown [MaxReviewStars + 1]int) ReviewStats {
	stats := ReviewStats{Breakdown: breakdown}
	sum := 0
	for stars, n := range breakdown {
		stats.Count += n
		sum += stars * n
	}
	if stats.Count > 0 {
		// Одна цифра после запятой — столько показывает страница отзывов.
		stats.Average = math.Round(float64(sum)/float64(stats.Count)*10) / 10
	}
	return stats
}
