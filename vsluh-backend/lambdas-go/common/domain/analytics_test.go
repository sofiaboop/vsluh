package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestEventValidation(t *testing.T) {
	if !ValidEventName("page_view") || ValidEventName("PageView") || ValidEventName("") || ValidEventName(strings.Repeat("a", 49)) {
		t.Fatal("правило имени события")
	}
	if !ValidClientID("a1b2c3d4-e5") || ValidClientID("short") {
		t.Fatal("правило anon_id/session_id")
	}
}

func TestSanitizeProps(t *testing.T) {
	got, err := SanitizeProps(map[string]any{
		"method": "card_ru",
		"count":  3.0,
		"ok":     true,
		"long":   strings.Repeat("я", 250),
		"nested": map[string]any{"a": 1},
		"list":   []any{1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 || got["method"] != "card_ru" || got["count"] != 3.0 || got["ok"] != true {
		t.Fatalf("props = %+v", got)
	}
	if n := len([]rune(got["long"].(string))); n != MaxPropString {
		t.Fatalf("длина строки %d, want %d", n, MaxPropString)
	}

	if _, err := SanitizeProps(map[string]any{"Bad-Key": "x"}); !errors.Is(err, ErrInvalidPropKey) {
		t.Fatalf("неверный ключ: %v", err)
	}
	many := map[string]any{}
	for i := 0; i <= MaxEventProps; i++ {
		many[strings.Repeat("k", i+1)] = "v"
	}
	if _, err := SanitizeProps(many); !errors.Is(err, ErrTooManyProps) {
		t.Fatalf("лишние ключи: %v", err)
	}
}

func TestClampEventTS(t *testing.T) {
	now := time.UnixMilli(1795898321933)
	if got := ClampEventTS(now.Add(-time.Hour).UnixMilli(), now); got != now.Add(-time.Hour).UnixMilli() {
		t.Fatalf("время в пределах суток изменилось: %d", got)
	}
	for _, ts := range []int64{0, now.Add(-25 * time.Hour).UnixMilli(), now.Add(25 * time.Hour).UnixMilli()} {
		if got := ClampEventTS(ts, now); got != now.UnixMilli() {
			t.Errorf("ts %d: got %d, want серверное", ts, got)
		}
	}
}

func TestAnalyticsDays(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	days, err := AnalyticsDays(from, from.AddDate(0, 0, 30))
	if err != nil || len(days) != 31 || days[30] != "2026-12-01" {
		t.Fatalf("31 день: %v %v", days, err)
	}
	if _, err := AnalyticsDays(from, from.AddDate(0, 0, 31)); err == nil {
		t.Fatal("32 дня должны отклоняться")
	}
	if _, err := AnalyticsDays(from, from.AddDate(0, 0, -1)); err == nil {
		t.Fatal("конец раньше начала")
	}
}

func TestSummarize(t *testing.T) {
	ev := func(day string, ts int64, name, anon, email string, props map[string]any) Event {
		return Event{Day: day, TS: ts, SortKey: EventSortKey(ts, "00000000"), Name: name, AnonID: anon, UserEmail: email,
			Lang: "ru", Country: "RU", Props: props}
	}
	items := []Event{
		ev("2026-11-27", 1, "page_view", "anon-aaaaaa1", "", nil),
		ev("2026-11-27", 2, "page_view", "anon-aaaaaa1", "", nil),
		ev("2026-11-28", 3, "page_view", "anon-bbbbbb2", "", nil),
		ev("2026-11-28", 4, "payment_method_select", "anon-bbbbbb2", "", map[string]any{"method": "card_ru"}),
		ev("2026-11-28", 5, "payment_method_select", "anon-bbbbbb2", "", map[string]any{"method": "card_ru"}),
		ev("2026-11-28", 6, "check_done", "", "a@b.co", nil),
		ev("2026-11-28", 7, "support_message", "", "", map[string]any{"name": "Аня", "email": "x@y.co", "message": "Привет"}),
	}
	s := Summarize(items, []string{"2026-11-27", "2026-11-28"}, time.Unix(0, 0))

	if s.From != "2026-11-27" || s.To != "2026-11-28" || s.Visitors != 2 || s.Users != 1 || s.EventsTotal != 7 {
		t.Fatalf("итоги: %+v", s)
	}
	if s.ByName["page_view"] != 3 || s.ByDay[0].Visitors != 1 || s.ByDay[0].Events != 2 || s.ByDay[1].Events != 5 {
		t.Fatalf("by_name/by_day: %+v %+v", s.ByName, s.ByDay)
	}
	practice := s.Funnels["practice"]
	// a@b.co получил разбор, но страниц за период не открывал: строгая воронка его не берёт.
	if practice[0].Step != "page_view" || practice[0].Visitors != 2 || practice[5].Step != "check_done" || practice[5].Visitors != 0 {
		t.Fatalf("воронка practice: %+v", practice)
	}
	if len(s.Funnels["subscription"]) != 6 || len(s.Funnels["auth"]) != 3 || s.Funnels["auth"][2].Step != "auth_success" {
		t.Fatalf("шаги воронок: %+v", s.Funnels)
	}
	if s.PaymentMethods["card_ru"] != 1 || s.PaymentMethods["telegram_stars"] != 0 {
		t.Fatalf("способы оплаты: %+v", s.PaymentMethods)
	}
	if s.Languages["ru"] != 3 || s.Countries["RU"] != 3 {
		t.Fatalf("языки/страны по участникам: %+v %+v", s.Languages, s.Countries)
	}
	if len(s.SupportMessages) != 1 || s.SupportMessages[0].Message != "Привет" || s.SupportMessages[0].Email != "x@y.co" {
		t.Fatalf("обращения: %+v", s.SupportMessages)
	}
	if len(s.Recent) != 7 || s.Recent[0].TS != 7 || s.Recent[1].Who != "a@b.co" || s.Recent[6].Who != "anon:anon-a" {
		t.Fatalf("лента: %+v", s.Recent)
	}
	if s.Recent[6].Props == nil {
		t.Fatal("props в ленте не должны быть null")
	}
}

func TestSummarizeStitchesGuestToAccount(t *testing.T) {
	ev := func(ts int64, name, anon, email string) Event {
		return Event{Day: "2026-11-30", TS: ts, SortKey: EventSortKey(ts, "00000000"), Name: name, AnonID: anon, UserEmail: email}
	}
	items := []Event{
		// Гость открыл вход и зарегистрировался: регистрация пишется сервером без anon_id.
		ev(1, "auth_open", "anon-guest01", ""),
		ev(2, "register_submit", "anon-guest01", ""),
		ev(3, "register_done", "", "new@b.co"),
		ev(4, "page_view", "anon-guest01", "new@b.co"),
		// Второй вошёл паролем.
		ev(5, "auth_open", "anon-guest02", ""),
		ev(6, "login_submit", "anon-guest02", ""),
		ev(7, "login_done", "", "old@b.co"),
		ev(8, "page_view", "anon-guest02", "old@b.co"),
		// Третий открыл и ушёл.
		ev(9, "auth_open", "anon-guest03", ""),
		// Вход по сохранённой сессии — не попытка входа.
		ev(10, "page_view", "anon-guest04", "auto@b.co"),
	}
	sum := Summarize(items, []string{"2026-11-30"}, time.Unix(0, 0))
	// 4 браузера, 3 аккаунта; гости 01 и 02 — те же люди, что new@ и old@.
	if sum.Visitors != 4 || sum.Users != 3 || sum.People != 4 || sum.PeopleByName["page_view"] != 3 || sum.ByName["page_view"] != 3 {
		t.Fatalf("люди: %+v", sum)
	}
	auth := sum.Funnels["auth"]
	want := []FunnelStep{{"auth_open", 3}, {"auth_submit", 2}, {"auth_success", 2}}
	for i, step := range want {
		if auth[i] != step {
			t.Fatalf("воронка входа: %+v", auth)
		}
	}
}

func TestSummarizeSources(t *testing.T) {
	pv := func(ts int64, anon, referrer string, props map[string]any) Event {
		return Event{Day: "2026-11-28", TS: ts, SortKey: EventSortKey(ts, "00000000"), Name: "page_view", AnonID: anon, Referrer: referrer, Props: props}
	}
	s := Summarize([]Event{
		pv(1, "anon-direct1", "", nil),
		pv(2, "anon-direct1", "https://vsluh.club/profile", nil),
		pv(3, "anon-google1", "", nil),
		pv(4, "anon-google1", "https://www.Google.com/search?q=x", nil),
		pv(5, "anon-google1", "https://t.me/later", nil),
		pv(6, "anon-utmtag1", "https://t.me/channel", map[string]any{"utm_source": " Telegram_Ads "}),
		pv(7, "anon-devsub1", "https://dev.vsluh.club/", nil),
		{Day: "2026-11-28", TS: 8, SortKey: EventSortKey(8, "00000000"), Name: "check_done", AnonID: "anon-other01", Referrer: "https://ya.ru/"},
	}, []string{"2026-11-28"}, time.Unix(0, 0))

	want := map[string]int{"direct": 2, "google.com": 1, "telegram_ads": 1}
	if len(s.Sources) != len(want) {
		t.Fatalf("источники: %+v", s.Sources)
	}
	for k, v := range want {
		if s.Sources[k] != v {
			t.Fatalf("источники: %+v", s.Sources)
		}
	}
}
