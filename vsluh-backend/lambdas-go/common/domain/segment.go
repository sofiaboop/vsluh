package domain

import (
	"regexp"
	"strings"
)

// Ограничения живой расшифровки. Фронт режет речь на WAV-куски по 10–14 секунд
// (16 кГц, моно, PCM16 — это около 640 КБ), пока пользователь говорит.
const (
	MaxSegmentBytes = 2 << 20
	MaxSegments     = 64
	// SegmentTTLSec — сколько куски живут в таблице: они нужны только до разбора.
	SegmentTTLSec = 24 * 60 * 60
)

// segmentSessionRe — идентификатор записи, которым фронт связывает куски с разбором.
var segmentSessionRe = regexp.MustCompile(`^[A-Za-z0-9-]{8,64}$`)

// ValidSegmentSession проверяет идентификатор записи кусков.
func ValidSegmentSession(id string) bool {
	return segmentSessionRe.MatchString(id)
}

// SegmentWord — слово куска. Тайминги в секундах от начала куска.
type SegmentWord struct {
	Text  string  `json:"text"  dynamodbav:"text"`
	Begin float64 `json:"begin" dynamodbav:"begin"`
	End   float64 `json:"end"   dynamodbav:"end"`
}

// Segment — расшифровка одного куска записи.
type Segment struct {
	SessionKey string        `dynamodbav:"session_key"`
	Index      int           `dynamodbav:"idx"`
	OffsetSec  float64       `dynamodbav:"offset_sec"`
	Text       string        `dynamodbav:"text"`
	Words      []SegmentWord `dynamodbav:"words"`
	ExpiresAt  int64         `dynamodbav:"expires_at"`
}

// SegmentSessionKey — ключ партиции кусков. Почта в ключе не даёт прочитать
// чужие куски, даже зная идентификатор записи.
func SegmentSessionKey(email, sessionID string) string {
	return email + "#" + sessionID
}

// MergeSegments склеивает куски 0..count-1 и финальный кусок (если он есть)
// в одну расшифровку: тексты через пробел по порядку, тайминги слов сдвинуты
// на начало своего куска. ok=false — какого-то из кусков 0..count-1 нет,
// и разбирать нужно всю запись целиком.
func MergeSegments(stored []Segment, count int, final *Segment) (text string, words []SegmentWord, ok bool) {
	byIndex := make(map[int]Segment, len(stored))
	for _, s := range stored {
		if s.Index >= 0 && s.Index < count {
			byIndex[s.Index] = s
		}
	}
	if len(byIndex) != count {
		return "", nil, false
	}

	ordered := make([]Segment, 0, count+1)
	for i := 0; i < count; i++ {
		ordered = append(ordered, byIndex[i])
	}
	if final != nil {
		ordered = append(ordered, *final)
	}

	parts := make([]string, 0, len(ordered))
	words = []SegmentWord{}
	for _, s := range ordered {
		if t := strings.TrimSpace(s.Text); t != "" {
			parts = append(parts, t)
		}
		for _, w := range s.Words {
			words = append(words, SegmentWord{Text: w.Text, Begin: w.Begin + s.OffsetSec, End: w.End + s.OffsetSec})
		}
	}
	return strings.Join(parts, " "), words, true
}
