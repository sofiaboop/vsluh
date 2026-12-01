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
	"math"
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
	// Живая расшифровка: куски 0..SegmentsCount-1 уже распознаны через
	// /v1/checks/segments, остаток записи приходит финальным куском.
	SegmentsSessionID     string  `json:"segments_session_id"`
	SegmentsCount         int     `json:"segments_count"`
	FinalSegmentBase64    string  `json:"final_segment_base64"`
	FinalSegmentOffsetSec float64 `json:"final_segment_offset_sec"`
}

// durationSlackSec — запас к отведённому времени: запись закрывается чуть позже
// последнего тика таймера, но не на десятки секунд.
const durationSlackSec = 5

// transcribeTimeout — предел распознавания в разборе. API Gateway рвёт ответ
// на 29-й секунде; с запасом успеваем вернуть кредит и ответить ошибкой.
const transcribeTimeout = 26 * time.Second

// segmentTimeout — предел распознавания одного куска живой расшифровки.
const segmentTimeout = 20 * time.Second

// Совет модели запрашивается отдельно от разбора и укладывается в 25 секунд:
// одна попытка до 20 секунд и повтор, если на него остаётся время.
const (
	adviceBudget   = 25 * time.Second
	adviceTimeout  = 20 * time.Second
	adviceRetryMin = 4 * time.Second
)

// CreateCheck принимает запись ответа, списывает разбор и возвращает метрики.
// Совета модели в ответе нет — фронт запрашивает его отдельно (advice_pending).
// Разбор списывается до обращения к модели, но возвращается, если разбор
// не состоялся: платить за нашу ошибку пользователь не должен.
func CreateCheck(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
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

	var finalSegment []byte
	if body.SegmentsSessionID != "" {
		if !domain.ValidSegmentSession(body.SegmentsSessionID) {
			return respondError(http.StatusUnprocessableEntity, "invalid segments session")
		}
		if body.SegmentsCount < 0 || body.SegmentsCount > domain.MaxSegments {
			return respondError(http.StatusUnprocessableEntity, "invalid segments count")
		}
		if !validOffset(body.FinalSegmentOffsetSec) {
			return respondError(http.StatusUnprocessableEntity, "invalid offset")
		}
		if body.FinalSegmentBase64 != "" {
			finalSegment, err = base64.StdEncoding.DecodeString(stripDataURI(body.FinalSegmentBase64))
			if err != nil {
				return respondError(http.StatusBadRequest, "invalid audio payload")
			}
			if len(finalSegment) > domain.MaxSegmentBytes {
				return respondError(http.StatusRequestEntityTooLarge, "audio is too large")
			}
		}
	}

	if allowed, err := requireVerifiedEmail(ctx, claims.Email); err != nil {
		log.Printf("check verified email: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	} else if !allowed {
		return respondVerifyBlocked()
	}

	now := time.Now()
	spent, err := users.Spend(ctx, claims.Email, now)
	if err != nil {
		if errors.Is(err, repo.ErrNoCredits) {
			return respondError(http.StatusPaymentRequired, "not enough credits")
		}
		log.Printf("spend credit: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}

	check, err := buildCheck(ctx, claims.Sub, claims.Email, body, audio, finalSegment, contentType)
	if err != nil {
		// Разбор не состоялся — возвращаем списанное и сообщаем, что произошло.
		restored, refundErr := users.Refund(ctx, claims.Email, spent)
		if refundErr != nil {
			log.Printf("refund credit: %v", refundErr)
			restored = spent.User
		}
		left := balanceOf(restored, time.Now())
		if errors.Is(err, ai.ErrNoSpeech) {
			return respondJSON(http.StatusUnprocessableEntity, map[string]any{
				"error":         "no speech recognized",
				"credits":       left.Credits,
				"daily_left":    left.DailyLeft,
				"analyses_left": left.AnalysesLeft,
			})
		}
		log.Printf("build check: %v", err)
		// Не 502: такой ответ Cloudflare подменяет своей страницей без CORS,
		// и браузер видит обрыв сети вместо ошибки разбора.
		return respondJSON(http.StatusServiceUnavailable, map[string]any{
			"error":         "analysis failed",
			"credits":       left.Credits,
			"daily_left":    left.DailyLeft,
			"analyses_left": left.AnalysesLeft,
		})
	}

	if err := checks.Save(ctx, check); err != nil {
		log.Printf("save check: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}

	trackServer(ctx, req, "check_done", spent.User, map[string]any{
		"mode":     string(check.Mode),
		"topic_id": check.TopicID,
		"words":    float64(check.Metrics.WordCount),
		"live":     body.SegmentsSessionID != "",
	})

	countAttempt(ctx, claims.Email, now)
	plan := assignTasks(ctx, check)

	check.AudioURL = audioLink(ctx, check.AudioKey)
	markAdvice(&check)
	left := balanceOf(spent.User, now)
	return respondJSON(http.StatusCreated, map[string]any{
		"check":         check,
		"credits":       left.Credits,
		"daily_left":    left.DailyLeft,
		"analyses_left": left.AnalysesLeft,
		"tasks":         plan,
	})
}

// validOffset — сдвиг куска от начала записи: неотрицательное конечное число.
func validOffset(sec float64) bool {
	return sec >= 0 && !math.IsInf(sec, 0) && !math.IsNaN(sec)
}

// markAdvice отмечает, что совет ещё будет: модель настроена, а текста нет.
func markAdvice(check *domain.Check) {
	check.AdvicePending = check.Advice == "" && models.LLMReady()
}

// buildCheck распознаёт запись, считает метрики и кладёт аудио в хранилище.
func buildCheck(ctx context.Context, userID, email string, body createCheckRequest, audio, finalSegment []byte, contentType string) (domain.Check, error) {
	language := body.Language
	if language == "" {
		language = "ru"
	}
	format := strings.ToLower(body.Format)

	id, err := newCheckID()
	if err != nil {
		return domain.Check{}, fmt.Errorf("new check id: %w", err)
	}
	audioKey := storage.Key(userID, id, format)

	// Запись кладём в S3 параллельно с распознаванием: одно другого не ждёт.
	stored := make(chan error, 1)
	go func() { stored <- audioStore.Put(ctx, audioKey, contentType, audio) }()

	asrCtx, cancel := context.WithTimeout(ctx, transcribeTimeout)
	text, words, err := transcribeCheck(asrCtx, email, body, audio, finalSegment, format, language)
	cancel()
	if err != nil {
		<-stored
		return domain.Check{}, err
	}

	// Длину записи считает клиент, поэтому держим её в границах режима:
	// нулевая или завышенная длительность исказила бы темп и долю молчания.
	_, planned := body.Mode.Durations()
	duration := body.DurationSec
	if duration <= 0 || duration > float64(planned)+durationSlackSec {
		duration = float64(planned)
	}

	metrics := analysis.Build(text, words, duration)

	now := time.Now()
	check := domain.Check{
		ID:         id,
		UserEmail:  email,
		CreatedAt:  now.Unix(),
		SortKey:    repo.SortKey(now.UnixMilli(), id),
		TopicID:    body.TopicID,
		TopicLabel: body.TopicLabel,
		Mode:       body.Mode,
		Transcript: text,
		Metrics:    metrics,
		Tips:       analysis.Tips(metrics),
		AudioKey:   audioKey,
		Language:   language,
	}

	if err := <-stored; err != nil {
		return domain.Check{}, err
	}
	return check, nil
}

// transcribeCheck берёт расшифровку из живых кусков, если они все на месте,
// иначе распознаёт запись целиком, как раньше.
func transcribeCheck(ctx context.Context, email string, body createCheckRequest, audio, finalSegment []byte, format, language string) (string, []analysis.Word, error) {
	if body.SegmentsSessionID != "" && segmentsReady() {
		text, words, ok, err := transcribeFromSegments(ctx, email, body, finalSegment, language)
		switch {
		case errors.Is(err, ai.ErrNoSpeech):
			return "", nil, err
		case err != nil:
			log.Printf("live segments fallback: %v", err)
		case !ok:
			log.Printf("live segments fallback: missing segments of %d", body.SegmentsCount)
		default:
			return text, words, nil
		}
	}

	transcript, err := models.Transcribe(ctx, audio, format, language)
	if err != nil {
		return "", nil, err
	}
	words := make([]analysis.Word, 0, len(transcript.Words))
	for _, w := range transcript.Words {
		words = append(words, analysis.Word{Text: w.Text, Begin: w.Begin, End: w.End})
	}
	return transcript.Text, words, nil
}

// transcribeFromSegments читает сохранённые куски и параллельно распознаёт
// финальный. ok=false — какого-то куска нет и нужна полная расшифровка.
func transcribeFromSegments(ctx context.Context, email string, body createCheckRequest, finalSegment []byte, language string) (string, []analysis.Word, bool, error) {
	type finalResult struct {
		segment *domain.Segment
		err     error
	}
	finalCh := make(chan finalResult, 1)
	go func() {
		if len(finalSegment) == 0 {
			finalCh <- finalResult{}
			return
		}
		tr, err := models.Transcribe(ctx, finalSegment, "wav", language)
		if errors.Is(err, ai.ErrNoSpeech) {
			finalCh <- finalResult{}
			return
		}
		if err != nil {
			finalCh <- finalResult{err: fmt.Errorf("final segment: %w", err)}
			return
		}
		seg := segmentFromTranscript(tr)
		seg.Index = body.SegmentsCount
		seg.OffsetSec = body.FinalSegmentOffsetSec
		finalCh <- finalResult{segment: &seg}
	}()

	stored, loadErr := segments.Load(ctx, domain.SegmentSessionKey(email, body.SegmentsSessionID), body.SegmentsCount)
	final := <-finalCh
	if loadErr != nil {
		return "", nil, false, loadErr
	}
	if final.err != nil {
		return "", nil, false, final.err
	}

	text, merged, ok := domain.MergeSegments(stored, body.SegmentsCount, final.segment)
	if !ok {
		return "", nil, false, nil
	}
	if len(merged) == 0 || strings.TrimSpace(text) == "" {
		return "", nil, true, ai.ErrNoSpeech
	}
	words := make([]analysis.Word, 0, len(merged))
	for _, w := range merged {
		words = append(words, analysis.Word{Text: w.Text, Begin: w.Begin, End: w.End})
	}
	return text, words, true, nil
}

func segmentFromTranscript(tr ai.Transcript) domain.Segment {
	words := make([]domain.SegmentWord, 0, len(tr.Words))
	for _, w := range tr.Words {
		words = append(words, domain.SegmentWord{Text: w.Text, Begin: w.Begin, End: w.End})
	}
	return domain.Segment{Text: tr.Text, Words: words}
}

type segmentRequest struct {
	SessionID   string  `json:"session_id"`
	Index       int     `json:"index"`
	OffsetSec   float64 `json:"offset_sec"`
	Format      string  `json:"format"`
	AudioBase64 string  `json:"audio_base64"`
	Language    string  `json:"language"`
}

// UploadSegment распознаёт кусок записи, пока пользователь ещё говорит.
// Разбор здесь не списывается — только проверяется, что ему есть из чего списаться.
func UploadSegment(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if !authReady() {
		return respondError(http.StatusServiceUnavailable, "auth is not configured")
	}
	if !segmentsReady() {
		return respondError(http.StatusServiceUnavailable, "live transcription is not configured")
	}

	claims, ok := claimsFromRequest(req)
	if !ok {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}

	var body segmentRequest
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return respondError(http.StatusBadRequest, "invalid json body")
	}
	if !domain.ValidSegmentSession(body.SessionID) {
		return respondError(http.StatusUnprocessableEntity, "invalid session id")
	}
	if body.Index < 0 || body.Index >= domain.MaxSegments {
		return respondError(http.StatusUnprocessableEntity, "invalid index")
	}
	if !validOffset(body.OffsetSec) {
		return respondError(http.StatusUnprocessableEntity, "invalid offset")
	}
	if strings.ToLower(body.Format) != "wav" {
		return respondError(http.StatusUnprocessableEntity, "unsupported audio format")
	}

	audio, err := base64.StdEncoding.DecodeString(stripDataURI(body.AudioBase64))
	if err != nil || len(audio) == 0 {
		return respondError(http.StatusBadRequest, "invalid audio payload")
	}
	if len(audio) > domain.MaxSegmentBytes {
		return respondError(http.StatusRequestEntityTooLarge, "audio is too large")
	}

	user, found, err := users.ByEmail(ctx, claims.Email)
	if err != nil {
		log.Printf("lookup user: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	if !found {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}
	now := time.Now()
	if user.AnalysesLeft(now) <= 0 {
		return respondError(http.StatusPaymentRequired, "not enough credits")
	}

	language := body.Language
	if language == "" {
		language = "ru"
	}
	asrCtx, cancel := context.WithTimeout(ctx, segmentTimeout)
	tr, err := models.Transcribe(asrCtx, audio, "wav", language)
	cancel()
	// Тишина в куске — обычное дело: человек задумался. Кусок сохраняем пустым.
	if err != nil && !errors.Is(err, ai.ErrNoSpeech) {
		log.Printf("transcribe segment: %v", err)
		return respondError(http.StatusServiceUnavailable, "transcription failed")
	}

	seg := segmentFromTranscript(tr)
	seg.SessionKey = domain.SegmentSessionKey(claims.Email, body.SessionID)
	seg.Index = body.Index
	seg.OffsetSec = body.OffsetSec
	seg.ExpiresAt = now.Unix() + domain.SegmentTTLSec
	if err := segments.Save(ctx, seg); err != nil {
		log.Printf("save segment: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}

	return respondJSON(http.StatusOK, map[string]any{"index": seg.Index, "text": seg.Text})
}

type adviceRequest struct {
	Language string `json:"language"`
}

// CheckAdvice пишет совет текстовой модели к уже сохранённому разбору.
// Готовый совет отдаётся из базы; модель не настроена — пустой совет,
// и фронт остаётся на подсказках по правилам.
func CheckAdvice(ctx context.Context, req events.APIGatewayProxyRequest, id string) (events.APIGatewayProxyResponse, error) {
	claims, ok := authorizedClaims(req)
	if !ok {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}
	if !checksReady() {
		return respondError(http.StatusServiceUnavailable, "analysis is not configured")
	}

	// Тело необязательно: язык из него нужен только разборам, сохранённым до
	// появления поля language.
	var body adviceRequest
	if strings.TrimSpace(req.Body) != "" {
		if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
			return respondError(http.StatusBadRequest, "invalid json body")
		}
	}

	check, found, err := checks.ByID(ctx, claims.Email, id)
	if err != nil {
		log.Printf("get check: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	if !found {
		return respondError(http.StatusNotFound, "check not found")
	}
	if check.Advice != "" || !models.LLMReady() {
		return respondJSON(http.StatusOK, map[string]string{"advice": check.Advice})
	}

	language := check.Language
	if language == "" {
		language = body.Language
	}
	if language == "" {
		language = "ru"
	}

	text, err := adviseWithRetry(ctx, advicePrompt(check, language), time.Now().Add(adviceBudget))
	if err != nil {
		log.Printf("advice: %v", err)
		return respondError(http.StatusServiceUnavailable, "advice unavailable")
	}
	if err := checks.SetAdvice(ctx, claims.Email, check.SortKey, text); err != nil {
		// Совет уже написан — отдаём его, даже если не удалось сохранить.
		log.Printf("save advice: %v", err)
	}
	return respondJSON(http.StatusOK, map[string]string{"advice": text})
}

// adviseWithRetry просит совет у модели и один раз повторяет при временной
// ошибке, если до deadline остаётся время на вторую попытку.
func adviseWithRetry(ctx context.Context, prompt string, deadline time.Time) (string, error) {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		left := time.Until(deadline)
		if attempt > 0 && left < adviceRetryMin {
			break
		}
		attemptCtx, cancel := context.WithTimeout(ctx, min(adviceTimeout, left))
		text, err := models.Advise(attemptCtx, prompt)
		cancel()
		if err == nil && text != "" {
			return text, nil
		}
		if err == nil {
			err = errors.New("model returned empty advice")
		}
		lastErr = err
		if !ai.IsTransient(err) {
			break
		}
	}
	return "", lastErr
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
		markAdvice(&items[i])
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
	markAdvice(&check)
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
