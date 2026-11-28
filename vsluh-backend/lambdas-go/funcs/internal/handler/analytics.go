package handler

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"common/domain"

	"github.com/aws/aws-lambda-go/events"
)

// maxEventsBody — предел тела запроса аналитики. Пачка из 50 событий
// с параметрами укладывается с большим запасом.
const maxEventsBody = 64 << 10

// serverEventTimeout — сколько ждём запись серверного события. Аналитика
// не должна задерживать ответ пользователю.
const serverEventTimeout = 2 * time.Second

type eventInput struct {
	Name  string         `json:"name"`
	TS    float64        `json:"ts"`
	Path  string         `json:"path"`
	Props map[string]any `json:"props"`
}

type eventsRequest struct {
	AnonID    string       `json:"anon_id"`
	SessionID string       `json:"session_id"`
	Lang      string       `json:"lang"`
	Referrer  string       `json:"referrer"`
	Events    []eventInput `json:"events"`
}

// eventMeta — то, что берём не из тела, а из запроса: кто и откуда.
type eventMeta struct {
	UserEmail string
	UserName  string
	Country   string
	UA        string
}

var errInvalidEvents = errors.New("invalid events")

func metaFromRequest(req events.APIGatewayProxyRequest) eventMeta {
	meta := eventMeta{
		Country: domain.TruncateRunes(strings.ToUpper(strings.TrimSpace(headerValue(req, "CF-IPCountry"))), 8),
		UA:      domain.TruncateRunes(headerValue(req, "User-Agent"), domain.MaxUserAgent),
	}
	// Токен необязателен: битый или просроченный просто не учитываем.
	if claims, ok := authorizedClaims(req); ok {
		meta.UserEmail, meta.UserName = claims.Email, claims.Name
	}
	return meta
}

// buildEvents проверяет пачку и превращает её в записи таблицы.
func buildEvents(body eventsRequest, meta eventMeta, now time.Time) ([]domain.Event, error) {
	if len(body.Events) == 0 || len(body.Events) > domain.MaxEventsPerBatch {
		return nil, errInvalidEvents
	}
	if !domain.ValidClientID(body.AnonID) || !domain.ValidClientID(body.SessionID) {
		return nil, errInvalidEvents
	}

	out := make([]domain.Event, 0, len(body.Events))
	for _, in := range body.Events {
		if !domain.ValidEventName(in.Name) {
			return nil, errInvalidEvents
		}
		props, err := domain.SanitizeProps(in.Props)
		if err != nil {
			return nil, errInvalidEvents
		}
		e, err := newEvent(in.Name, domain.ClampEventTS(int64(in.TS), now), meta, now)
		if err != nil {
			return nil, err
		}
		e.AnonID = body.AnonID
		e.SessionID = body.SessionID
		e.Path = domain.TruncateRunes(in.Path, domain.MaxEventPath)
		e.Lang = domain.TruncateRunes(body.Lang, domain.MaxEventLang)
		e.Referrer = domain.TruncateRunes(body.Referrer, domain.MaxEventReferrer)
		e.Props = props
		out = append(out, e)
	}
	return out, nil
}

func newEvent(name string, tsMs int64, meta eventMeta, now time.Time) (domain.Event, error) {
	suffix := make([]byte, 4)
	if _, err := rand.Read(suffix); err != nil {
		return domain.Event{}, err
	}
	return domain.Event{
		Day:       domain.EventDay(tsMs),
		SortKey:   domain.EventSortKey(tsMs, hex.EncodeToString(suffix)),
		Name:      name,
		TS:        tsMs,
		UserEmail: meta.UserEmail,
		UserName:  meta.UserName,
		Country:   meta.Country,
		UA:        meta.UA,
		ExpiresAt: now.Unix() + domain.EventTTLSec,
	}, nil
}

func respondNoContent() (events.APIGatewayProxyResponse, error) {
	return events.APIGatewayProxyResponse{StatusCode: http.StatusNoContent, Headers: Headers()}, nil
}

// PostEvents принимает пачку событий продуктовой аналитики. Вход не нужен.
func PostEvents(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if !eventsReady() {
		return respondError(http.StatusServiceUnavailable, "analytics is not configured")
	}
	if len(req.Body) > maxEventsBody {
		return respondError(http.StatusRequestEntityTooLarge, "payload is too large")
	}

	var body eventsRequest
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return respondError(http.StatusBadRequest, "invalid json body")
	}

	now := time.Now()
	items, err := buildEvents(body, metaFromRequest(req), now)
	if err != nil {
		if errors.Is(err, errInvalidEvents) {
			return respondError(http.StatusBadRequest, "invalid events")
		}
		log.Printf("build events: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}

	if err := analytics.Put(ctx, items); err != nil {
		log.Printf("put events: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	return respondNoContent()
}

// trackServer пишет событие, которое знает только бэк: регистрация, вход,
// разбор, подписка. Ошибка лишь логируется — запрос пользователя важнее.
func trackServer(ctx context.Context, req events.APIGatewayProxyRequest, name string, user domain.User, props map[string]any) {
	if !eventsReady() {
		return
	}
	now := time.Now()
	meta := metaFromRequest(req)
	meta.UserEmail, meta.UserName = user.Email, user.Name

	e, err := newEvent(name, now.UnixMilli(), meta, now)
	if err != nil {
		log.Printf("track %s: %v", name, err)
		return
	}
	e.Props = props

	ctx, cancel := context.WithTimeout(ctx, serverEventTimeout)
	defer cancel()
	if err := analytics.Put(ctx, []domain.Event{e}); err != nil {
		log.Printf("track %s: %v", name, err)
	}
}

// AnalyticsSummary отдаёт сводку для дашборда. Вход по ключу из параметра
// стека AnalyticsKey, а не по токену пользователя.
func AnalyticsSummary(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if analyticsKey == "" || !eventsReady() {
		return respondError(http.StatusServiceUnavailable, "analytics is not configured")
	}
	key := req.QueryStringParameters["key"]
	if subtle.ConstantTimeCompare([]byte(key), []byte(analyticsKey)) != 1 {
		return respondError(http.StatusUnauthorized, "invalid key")
	}

	now := time.Now().UTC()
	days, err := summaryDays(req.QueryStringParameters["from"], req.QueryStringParameters["to"], now)
	if err != nil {
		return respondError(http.StatusBadRequest, err.Error())
	}

	// Сутки — независимые партиции, читаем их параллельно.
	perDay := make([][]domain.Event, len(days))
	errs := make([]error, len(days))
	limit := make(chan struct{}, 8)
	var wg sync.WaitGroup
	for i, day := range days {
		wg.Add(1)
		go func() {
			defer wg.Done()
			limit <- struct{}{}
			defer func() { <-limit }()
			perDay[i], errs[i] = analytics.Day(ctx, day)
		}()
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		log.Printf("analytics summary: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}

	var all []domain.Event
	for _, items := range perDay {
		all = append(all, items...)
	}
	return respondJSON(http.StatusOK, domain.Summarize(all, days, now))
}

// summaryDays разбирает период сводки. По умолчанию — сегодня (UTC).
func summaryDays(fromRaw, toRaw string, now time.Time) ([]string, error) {
	today := now.UTC().Truncate(24 * time.Hour)
	to, from := today, today
	var err error
	if toRaw != "" {
		if to, err = time.Parse("2006-01-02", toRaw); err != nil {
			return nil, errors.New("invalid to")
		}
	}
	if fromRaw != "" {
		if from, err = time.Parse("2006-01-02", fromRaw); err != nil {
			return nil, errors.New("invalid from")
		}
	} else {
		from = to
	}
	return domain.AnalyticsDays(from, to)
}
