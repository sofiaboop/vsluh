package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
)

func validBatch() eventsRequest {
	return eventsRequest{
		AnonID:    "anon-1234",
		SessionID: "sess-5678",
		Lang:      "ru",
		Events:    []eventInput{{Name: "page_view", TS: 1, Path: "/", Props: map[string]any{"k": "v"}}},
	}
}

func TestBuildEvents(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	meta := eventMeta{UserEmail: "a@b.co", Country: "RU"}

	items, err := buildEvents(validBatch(), meta, now)
	if err != nil || len(items) != 1 {
		t.Fatalf("корректная пачка: %v", err)
	}
	e := items[0]
	// ts=1 — часы клиента врут, ставится серверное время.
	if e.TS != now.UnixMilli() || e.Day != "2026-11-28" || e.UserEmail != "a@b.co" || e.Country != "RU" {
		t.Fatalf("событие: %+v", e)
	}
	if len(e.SortKey) != 13+1+8 || e.ExpiresAt <= now.Unix() {
		t.Fatalf("ключ и TTL: %q %d", e.SortKey, e.ExpiresAt)
	}

	bad := map[string]func(*eventsRequest){
		"no_events": func(b *eventsRequest) { b.Events = nil },
		"too_many":  func(b *eventsRequest) { b.Events = make([]eventInput, 51) },
		"bad_name":  func(b *eventsRequest) { b.Events[0].Name = "Page View" },
		"bad_anon":  func(b *eventsRequest) { b.AnonID = "x" },
		"bad_sess":  func(b *eventsRequest) { b.SessionID = "" },
		"bad_prop":  func(b *eventsRequest) { b.Events[0].Props = map[string]any{"Bad": 1.0} },
	}
	for name, mutate := range bad {
		b := validBatch()
		mutate(&b)
		if _, err := buildEvents(b, meta, now); err == nil {
			t.Errorf("%s: пачка должна отклоняться", name)
		}
	}
}

func TestPostEventsLimits(t *testing.T) {
	eventsTable = "events"
	t.Cleanup(func() { eventsTable = "" })

	resp, _ := PostEvents(context.Background(), events.APIGatewayProxyRequest{Body: strings.Repeat(" ", maxEventsBody+1)})
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("большое тело: %d", resp.StatusCode)
	}
	b := validBatch()
	b.Events[0].Name = "BAD"
	body, _ := json.Marshal(b)
	resp, _ = PostEvents(context.Background(), events.APIGatewayProxyRequest{Body: string(body)})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("неверная пачка: %d", resp.StatusCode)
	}
}

func TestPostSupportValidates(t *testing.T) {
	eventsTable = "events"
	t.Cleanup(func() { eventsTable = "" })

	resp, _ := PostSupport(context.Background(), events.APIGatewayProxyRequest{Body: `{"message":"Привет"}`})
	if resp.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(resp.Body, "contact is required") {
		t.Fatalf("без контакта: %d %s", resp.StatusCode, resp.Body)
	}
}

func TestAnalyticsSummaryKey(t *testing.T) {
	eventsTable = "events"
	t.Cleanup(func() { eventsTable, analyticsKey = "", "" })

	analyticsKey = ""
	resp, _ := AnalyticsSummary(context.Background(), events.APIGatewayProxyRequest{})
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("ключ не настроен: %d", resp.StatusCode)
	}

	analyticsKey = "secret"
	resp, _ = AnalyticsSummary(context.Background(), events.APIGatewayProxyRequest{QueryStringParameters: map[string]string{"key": "wrong"}})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("неверный ключ: %d", resp.StatusCode)
	}
	resp, _ = AnalyticsSummary(context.Background(), events.APIGatewayProxyRequest{QueryStringParameters: map[string]string{
		"key": "secret", "from": "2026-01-01", "to": "2026-03-01",
	}})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("период длиннее 31 дня: %d", resp.StatusCode)
	}
}

func TestSummaryDaysDefaultsToToday(t *testing.T) {
	now := time.Date(2026, 11, 28, 23, 0, 0, 0, time.UTC)
	days, err := summaryDays("", "", now)
	if err != nil || len(days) != 1 || days[0] != "2026-11-28" {
		t.Fatalf("по умолчанию сегодня: %v %v", days, err)
	}
	if _, err := summaryDays("bad", "", now); err == nil {
		t.Fatal("неверная дата должна отклоняться")
	}
}
