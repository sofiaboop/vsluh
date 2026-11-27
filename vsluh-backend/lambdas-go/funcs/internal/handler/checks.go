package handler

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"common/ai"
	"common/analysis"
	"common/auth"
	"common/domain"

	"funcs/internal/repo"
	"funcs/internal/storage"

	"github.com/aws/aws-lambda-go/events"
)

// historyPageSize — сколько проверок отдаём за один запрос истории.
const historyPageSize = 20

// audioFormats — контейнеры, которые присылает браузер. MediaRecorder в Chrome
// пишет webm, в Safari — mp4; остальное отсекаем, чтобы не платить за мусор.
var audioFormats = map[string]string{
	"webm": "audio/webm",
	"mp4":  "audio/mp4",
	"m4a":  "audio/mp4",
	"ogg":  "audio/ogg",
	"wav":  "audio/wav",
	"mp3":  "audio/mpeg",
}

type createCheckRequest struct {
	AudioBase64 string      `json:"audio_base64"`
	Format      string      `json:"format"`
	TopicID     string      `json:"topic_id"`
	TopicLabel  string      `json:"topic_label"`
	Mode        domain.Mode `json:"mode"`
	// DurationSec — фактическая длина записи: ответ часто обрывают раньше срока.
	DurationSec float64 `json:"duration_sec"`
	Language    string  `json:"language"`
}

// durationSlackSec — запас к отведённому времени: запись закрывается чуть позже
// последнего тика таймера, но не на десятки секунд.
const durationSlackSec = 5

// Бюджет запроса. API Gateway обрывает ответ на 29-й секунде, а трёхминутная
// запись распознаётся около 18 секунд — совет модели делит с ней остаток.
const (
	requestBudget   = 27 * time.Second
	adviceMaxTime   = 10 * time.Second
	adviceMinBudget = 3 * time.Second
)

// CreateCheck принимает запись ответа, списывает кредит и возвращает разбор.
// Кредит списывается до обращения к модели, но возвращается, если разбор
// не состоялся: платить за нашу ошибку пользователь не должен.
func CreateCheck(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	deadline := time.Now().Add(requestBudget)
	if !authReady() {
		return respondError(http.StatusServiceUnavailable, "auth is not configured")
	}
	if !checksReady() {
		return respondError(http.StatusServiceUnavailable, "analysis is not configured")
	}

	claims, ok := claimsFromRequest(req)
	if !ok {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}

	var body createCheckRequest
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return respondError(http.StatusBadRequest, "invalid json body")
	}

	contentType, supported := audioFormats[strings.ToLower(body.Format)]
	if !supported {
		return respondError(http.StatusUnprocessableEntity, "unsupported audio format")
	}
	if !body.Mode.Valid() {
		return respondError(http.StatusUnprocessableEntity, "unsupported mode")
	}

	audio, err := base64.StdEncoding.DecodeString(stripDataURI(body.AudioBase64))
	if err != nil || len(audio) == 0 {
		return respondError(http.StatusBadRequest, "invalid audio payload")
	}
	if len(audio) > domain.MaxAudioBytes {
		return respondError(http.StatusRequestEntityTooLarge, "audio is too large")
	}

	credits, err := users.SpendCredit(ctx, claims.Email)
	if err != nil {
		if errors.Is(err, repo.ErrNoCredits) {
			return respondError(http.StatusPaymentRequired, "not enough credits")
		}
		log.Printf("spend credit: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}

	check, err := buildCheck(ctx, deadline, claims.Sub, claims.Email, body, audio, contentType)
	if err != nil {
		// Разбор не состоялся — возвращаем кредит и сообщаем, что произошло.
		restored, refundErr := users.RefundCredit(ctx, claims.Email)
		if refundErr != nil {
			log.Printf("refund credit: %v", refundErr)
			restored = credits
		}
		if errors.Is(err, ai.ErrNoSpeech) {
			return respondJSON(http.StatusUnprocessableEntity, map[string]any{
				"error":   "no speech recognized",
				"credits": restored,
			})
		}
		log.Printf("build check: %v", err)
		return respondJSON(http.StatusBadGateway, map[string]any{
			"error":   "analysis failed",
			"credits": restored,
		})
	}

	if err := checks.Save(ctx, check); err != nil {
		log.Printf("save check: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}

	check.AudioURL = audioLink(ctx, check.AudioKey)
	return respondJSON(http.StatusCreated, map[string]any{"check": check, "credits": credits})
}

// buildCheck распознаёт запись, считает метрики и кладёт аудио в хранилище.
func buildCheck(ctx context.Context, deadline time.Time, userID, email string, body createCheckRequest, audio []byte, contentType string) (domain.Check, error) {
	language := body.Language
	if language == "" {
		language = "ru"
	}

	format := strings.ToLower(body.Format)
	asrCtx, cancel := context.WithDeadline(ctx, deadline)
	transcript, err := models.Transcribe(asrCtx, audio, format, language)
	cancel()
	if err != nil {
		return domain.Check{}, err
	}

	words := make([]analysis.Word, 0, len(transcript.Words))
	for _, w := range transcript.Words {
		words = append(words, analysis.Word{Text: w.Text, Begin: w.Begin, End: w.End})
	}

	// Длину записи считает клиент, поэтому держим её в границах режима:
	// нулевая или завышенная длительность исказила бы темп и долю молчания.
	_, planned := body.Mode.Durations()
	duration := body.DurationSec
	if duration <= 0 || duration > float64(planned)+durationSlackSec {
		duration = float64(planned)
	}

	metrics := analysis.Build(transcript.Text, words, duration)

	id, err := newCheckID()
	if err != nil {
		return domain.Check{}, fmt.Errorf("new check id: %w", err)
	}

	now := time.Now()
	check := domain.Check{
		ID:         id,
		UserEmail:  email,
		CreatedAt:  now.Unix(),
		SortKey:    repo.SortKey(now.UnixMilli(), id),
		TopicID:    body.TopicID,
		TopicLabel: body.TopicLabel,
		Mode:       body.Mode,
		Transcript: transcript.Text,
		Metrics:    metrics,
		Tips:       analysis.Tips(metrics),
		AudioKey:   storage.Key(userID, id, format),
	}

	// Совет и загрузка записи друг от друга не зависят — идут параллельно.
	adviceCh := make(chan string, 1)
	go func() { adviceCh <- advice(ctx, deadline, check, language) }()

	if err := audioStore.Put(ctx, check.AudioKey, contentType, audio); err != nil {
		return domain.Check{}, err
	}

	check.Advice = <-adviceCh
	return check, nil
}

// advice просит текстовую модель прокомментировать ответ. Доступа к модели
// может не быть — тогда разбор остаётся на метриках и подсказках по правилам.
// Если до конца бюджета запроса осталось мало, совет пропускаем: разбор без него
// лучше, чем оборванный по таймауту ответ.
func advice(ctx context.Context, deadline time.Time, check domain.Check, language string) string {
	if !models.LLMReady() {
		return ""
	}

	budget := time.Until(deadline)
	if budget < adviceMinBudget {
		log.Printf("advice skipped: only %s left", budget.Round(time.Millisecond))
		return ""
	}
	if budget > adviceMaxTime {
		budget = adviceMaxTime
	}
	ctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()

	text, err := models.Advise(ctx, advicePrompt(check, language))
	if err != nil {
		log.Printf("advice skipped: %v", err)
		return ""
	}
	return text
}

// adviceLanguages — языки интерфейса: совет приходит на том же языке, что и экран.
var adviceLanguages = map[string]string{
	"ru": "русский", "en": "английский", "de": "немецкий", "fr": "французский",
	"es": "испанский", "it": "итальянский", "pt": "португальский", "pl": "польский",
	"tr": "турецкий", "ar": "арабский",
}

func advicePrompt(check domain.Check, language string) string {
	var b strings.Builder
	name, ok := adviceLanguages[language]
	if !ok {
		name = adviceLanguages["ru"]
	}
	b.WriteString("Язык ответа: " + name + "\n")
	if check.TopicLabel != "" {
		b.WriteString("Тема: " + check.TopicLabel + "\n")
	}
	b.WriteString("Расшифровка: " + check.Transcript + "\n")
	b.WriteString("Измерения: ")
	b.WriteString("слов " + strconv.Itoa(check.Metrics.WordCount))
	b.WriteString(", темп " + strconv.Itoa(check.Metrics.WordsPerMin) + " слов в минуту")
	b.WriteString(", слов-паразитов " + strconv.Itoa(check.Metrics.FillerCount))
	b.WriteString(", повторов " + strconv.Itoa(check.Metrics.RepeatCount))
	b.WriteString(", длинных пауз " + strconv.Itoa(check.Metrics.LongPauses))
	b.WriteString(", записи " + strconv.FormatFloat(check.Metrics.DurationSec, 'f', -1, 64) + " секунд")
	b.WriteString(", из них молчания " + strconv.FormatFloat(check.Metrics.SilenceSec, 'f', -1, 64))
	if len(check.Metrics.FillerWords) > 0 {
		b.WriteString("\nЧаще всего звучало: ")
		for i, f := range check.Metrics.FillerWords {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(f.Word + " ×" + strconv.Itoa(f.Count))
		}
	}
	return b.String()
}

// ListChecks отдаёт историю проверок пользователя.
func ListChecks(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	claims, ok := authorizedClaims(req)
	if !ok {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}
	if !checksReady() {
		return respondError(http.StatusServiceUnavailable, "analysis is not configured")
	}

	items, next, err := checks.List(ctx, claims.Email, historyPageSize, req.QueryStringParameters["cursor"])
	if err != nil {
		log.Printf("list checks: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	if items == nil {
		items = []domain.Check{}
	}
	// Карточка истории проигрывает запись прямо в списке, поэтому ссылку
	// подписываем сразу: подпись локальная, похода в S3 она не стоит.
	for i := range items {
		items[i].AudioURL = audioLink(ctx, items[i].AudioKey)
	}

	return respondJSON(http.StatusOK, map[string]any{"checks": items, "next_cursor": next})
}

// GetCheck отдаёт одну проверку вместе со ссылкой на запись.
func GetCheck(ctx context.Context, req events.APIGatewayProxyRequest, id string) (events.APIGatewayProxyResponse, error) {
	claims, ok := authorizedClaims(req)
	if !ok {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}
	if !checksReady() {
		return respondError(http.StatusServiceUnavailable, "analysis is not configured")
	}

	check, found, err := checks.ByID(ctx, claims.Email, id)
	if err != nil {
		log.Printf("get check: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	if !found {
		return respondError(http.StatusNotFound, "check not found")
	}

	check.AudioURL = audioLink(ctx, check.AudioKey)
	return respondJSON(http.StatusOK, map[string]any{"check": check})
}

// GetStats считает агрегаты личного кабинета.
func GetStats(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	claims, ok := authorizedClaims(req)
	if !ok {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}
	if !checksReady() {
		return respondError(http.StatusServiceUnavailable, "analysis is not configured")
	}

	items, err := checks.Recent(ctx, claims.Email)
	if err != nil {
		log.Printf("stats: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}

	return respondJSON(http.StatusOK, map[string]any{"stats": analysis.Aggregate(items, time.Now())})
}

// authorizedClaims проверяет и настройку входа, и сам токен.
func authorizedClaims(req events.APIGatewayProxyRequest) (auth.Claims, bool) {
	if !authReady() {
		return auth.Claims{}, false
	}
	return claimsFromRequest(req)
}

func audioLink(ctx context.Context, key string) string {
	url, err := audioStore.Link(ctx, key)
	if err != nil {
		log.Printf("audio link: %v", err)
		return ""
	}
	return url
}

// stripDataURI отрезает префикс data-URI, если фронт прислал его целиком.
func stripDataURI(payload string) string {
	if idx := strings.Index(payload, "base64,"); idx >= 0 {
		return payload[idx+len("base64,"):]
	}
	return payload
}

func newCheckID() (string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
