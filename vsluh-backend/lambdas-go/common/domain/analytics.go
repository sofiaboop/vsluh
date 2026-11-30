package domain

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Ограничения продуктовой аналитики. Фронт шлёт события пачками, бэк
// отсекает мусор и не даёт раздуть запись.
const (
	MaxEventsPerBatch = 50
	MaxEventProps     = 20
	MaxPropString     = 200
	MaxEventPath      = 200
	MaxEventReferrer  = 300
	MaxEventLang      = 16
	MaxUserAgent      = 300
	// EventTTLSec — события живут чуть больше года: хватает на сравнение год к году.
	EventTTLSec = 400 * 24 * 60 * 60
	// EventClockSkew — насколько время события может разойтись с серверным.
	// Дальше — часы клиента врут, ставим серверное время.
	EventClockSkew = 24 * time.Hour
	// MaxAnalyticsDays — самый длинный период сводки.
	MaxAnalyticsDays = 31
)

var (
	eventNameRe = regexp.MustCompile(`^[a-z0-9_]{1,48}$`)
	clientIDRe  = regexp.MustCompile(`^[A-Za-z0-9-]{8,64}$`)
	propKeyRe   = regexp.MustCompile(`^[a-z0-9_]{1,40}$`)
)

var (
	ErrTooManyProps   = errors.New("too many props")
	ErrInvalidPropKey = errors.New("invalid prop key")
)

// Event — одно событие аналитики. Партиция — сутки по UTC, внутри — время.
type Event struct {
	Day       string         `dynamodbav:"day"`
	SortKey   string         `dynamodbav:"sk"`
	Name      string         `dynamodbav:"name"`
	TS        int64          `dynamodbav:"ts"`
	AnonID    string         `dynamodbav:"anon_id,omitempty"`
	SessionID string         `dynamodbav:"session_id,omitempty"`
	UserEmail string         `dynamodbav:"user_email,omitempty"`
	UserName  string         `dynamodbav:"user_name,omitempty"`
	Path      string         `dynamodbav:"path,omitempty"`
	Lang      string         `dynamodbav:"lang,omitempty"`
	Referrer  string         `dynamodbav:"referrer,omitempty"`
	Country   string         `dynamodbav:"country,omitempty"`
	UA        string         `dynamodbav:"ua,omitempty"`
	Props     map[string]any `dynamodbav:"props,omitempty"`
	ExpiresAt int64          `dynamodbav:"expires_at"`
}

// ValidEventName проверяет имя события.
func ValidEventName(name string) bool { return eventNameRe.MatchString(name) }

// ValidClientID проверяет anon_id и session_id, которые генерирует фронт.
func ValidClientID(id string) bool { return clientIDRe.MatchString(id) }

// EventDay — партиция события: сутки по UTC.
func EventDay(tsMs int64) string {
	return time.UnixMilli(tsMs).UTC().Format("2006-01-02")
}

// EventSortKey — ключ сортировки: время фиксированной ширины и случайный хвост,
// чтобы события одной миллисекунды не затирали друг друга.
func EventSortKey(tsMs int64, suffix string) string {
	return fmt.Sprintf("%013d#%s", tsMs, suffix)
}

// ClampEventTS оставляет время клиента, если оно в пределах суток от серверного.
func ClampEventTS(tsMs int64, now time.Time) int64 {
	nowMs := now.UnixMilli()
	skew := EventClockSkew.Milliseconds()
	if tsMs < nowMs-skew || tsMs > nowMs+skew {
		return nowMs
	}
	return tsMs
}

// TruncateRunes обрезает строку по символам, а не по байтам: иначе
// кириллица разрежется посередине буквы.
func TruncateRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}

// SanitizeProps проверяет параметры события. Ключей больше лимита или ключ
// неверной формы — ошибка всей пачки; значения других типов, кроме строки,
// числа и булева, молча выбрасываются, длинные строки обрезаются.
func SanitizeProps(in map[string]any) (map[string]any, error) {
	if len(in) > MaxEventProps {
		return nil, ErrTooManyProps
	}
	out := make(map[string]any, len(in))
	for key, value := range in {
		if !propKeyRe.MatchString(key) {
			return nil, ErrInvalidPropKey
		}
		switch v := value.(type) {
		case string:
			out[key] = TruncateRunes(v, MaxPropString)
		case float64, bool:
			out[key] = v
		}
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

// AnalyticsDays перечисляет сутки периода включительно. Ошибка — если конец
// раньше начала или период длиннее MaxAnalyticsDays.
func AnalyticsDays(from, to time.Time) ([]string, error) {
	if to.Before(from) {
		return nil, errors.New("invalid range")
	}
	days := []string{}
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		days = append(days, d.Format("2006-01-02"))
		if len(days) > MaxAnalyticsDays {
			return nil, errors.New("range is too long")
		}
	}
	return days, nil
}

// funnelStep — шаг воронки: засчитывается любым из событий Any.
type funnelStep struct {
	ID  string
	Any []string
}

func steps(names ...string) []funnelStep {
	out := make([]funnelStep, len(names))
	for i, n := range names {
		out[i] = funnelStep{ID: n, Any: []string{n}}
	}
	return out
}

// Воронки сводки. Шаг считает людей, которые за период сделали этот шаг
// и все шаги выше (порядок внутри периода не проверяем), поэтому нижний шаг
// никогда не больше верхнего. Регистрация сразу пускает в аккаунт, поэтому
// «попал в аккаунт» — это регистрация или вход паролем, а не только вход.
var funnels = map[string][]funnelStep{
	"subscription": steps("profile_open", "subscription_click", "plan_select", "payment_method_select", "subscription_continue", "subscription_activated"),
	"practice":     steps("page_view", "topics_continue", "wheel_start", "speak_start", "speak_finish", "check_done"),
	"auth": {
		{ID: "auth_open", Any: []string{"auth_open"}},
		{ID: "auth_submit", Any: []string{"register_submit", "login_submit"}},
		{ID: "auth_success", Any: []string{"register_done", "login_done"}},
	},
	"reviews": steps("analysis_ready", "review_open", "review_star", "review_submit"),
	// К упражнениям приходят и из разбора, и из меню — вход любой из этих дверей.
	"exercises": {
		{ID: "exercises_seen", Any: []string{"analysis_tasks_shown", "tasks_open", "exercises_open", "exercise_open"}},
		{ID: "exercise_attempt_start", Any: []string{"exercise_attempt_start"}},
		{ID: "exercise_attempt_done", Any: []string{"exercise_attempt_done"}},
	},
}

const (
	maxSupportInSummary = 50
	maxRecentInSummary  = 150
)

// DayCount — точка графика по суткам.
type DayCount struct {
	Day      string `json:"day"`
	Visitors int    `json:"visitors"`
	Events   int    `json:"events"`
}

// FunnelStep — шаг воронки.
type FunnelStep struct {
	Step     string `json:"step"`
	Visitors int    `json:"visitors"`
}

// SupportView — обращение «Напиши нам» в сводке.
type SupportView struct {
	TS       int64  `json:"ts"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Telegram string `json:"telegram"`
	Message  string `json:"message"`
	Path     string `json:"path"`
}

// RecentEvent — событие в ленте последних.
type RecentEvent struct {
	TS      int64          `json:"ts"`
	Name    string         `json:"name"`
	Who     string         `json:"who"`
	Path    string         `json:"path"`
	Props   map[string]any `json:"props"`
	Country string         `json:"country"`
}

// Summary — сводка для живого дашборда.
type Summary struct {
	From            string                  `json:"from"`
	To              string                  `json:"to"`
	GeneratedAt     string                  `json:"generated_at"`
	Visitors        int                     `json:"visitors"`
	Users           int                     `json:"users"`
	People          int                     `json:"people"`
	EventsTotal     int                     `json:"events_total"`
	ByName          map[string]int          `json:"by_name"`
	PeopleByName    map[string]int          `json:"people_by_name"`
	ByDay           []DayCount              `json:"by_day"`
	Funnels         map[string][]FunnelStep `json:"funnels"`
	PaymentMethods  map[string]int          `json:"payment_methods"`
	Languages       map[string]int          `json:"languages"`
	Countries       map[string]int          `json:"countries"`
	Sources         map[string]int          `json:"sources"`
	SupportMessages []SupportView           `json:"support_messages"`
	Recent          []RecentEvent           `json:"recent"`
}

// actor — кого считаем человеком. Гость — по anon_id браузера; как только
// в этом браузере появилось событие с почтой, все его гостевые события
// относятся к аккаунту. Иначе один человек до и после входа считался бы дважды,
// а серверные события (регистрация, разбор) — без anon_id — не сходились бы
// с гостевыми шагами воронки.
func (e Event) actor(accounts map[string]string) string {
	if e.UserEmail != "" {
		return "u:" + e.UserEmail
	}
	if email := accounts[e.AnonID]; email != "" {
		return "u:" + email
	}
	if e.AnonID != "" {
		return "a:" + e.AnonID
	}
	return ""
}

func (e Event) who() string {
	if e.UserEmail != "" {
		return e.UserEmail
	}
	anon := e.AnonID
	if len(anon) > 6 {
		anon = anon[:6]
	}
	return "anon:" + anon
}

// SourceDirect — заход без метки и без внешнего реферера.
const SourceDirect = "direct"

// eventSource — откуда пришёл посетитель: метка utm_source (или ref) важнее
// реферера, переходы внутри своего домена — прямой заход.
func eventSource(e Event) string {
	for _, key := range []string{"utm_source", "ref"} {
		if v := strings.ToLower(strings.TrimSpace(propString(e.Props, key))); v != "" {
			return TruncateRunes(v, 60)
		}
	}
	ref, err := url.Parse(e.Referrer)
	if err != nil {
		return SourceDirect
	}
	host := strings.TrimPrefix(strings.ToLower(ref.Hostname()), "www.")
	if host == "" || host == "vsluh.club" || strings.HasSuffix(host, ".vsluh.club") {
		return SourceDirect
	}
	return host
}

func propString(props map[string]any, key string) string {
	s, _ := props[key].(string)
	return s
}

// uniqueCounter считает уникальных участников по ключу.
type uniqueCounter map[string]map[string]struct{}

func (u uniqueCounter) add(key, who string) {
	if key == "" || who == "" {
		return
	}
	if u[key] == nil {
		u[key] = map[string]struct{}{}
	}
	u[key][who] = struct{}{}
}

func (u uniqueCounter) counts(into map[string]int) map[string]int {
	for key, set := range u {
		into[key] = len(set)
	}
	return into
}

// Summarize сворачивает события периода в сводку. days — сутки периода по порядку.
func Summarize(events []Event, days []string, now time.Time) Summary {
	s := Summary{
		GeneratedAt:     now.UTC().Format(time.RFC3339),
		ByName:          map[string]int{},
		PeopleByName:    map[string]int{},
		ByDay:           make([]DayCount, 0, len(days)),
		Funnels:         map[string][]FunnelStep{},
		SupportMessages: []SupportView{},
		Recent:          []RecentEvent{},
	}
	if len(days) > 0 {
		s.From, s.To = days[0], days[len(days)-1]
	}

	visitors := map[string]struct{}{}
	users := map[string]struct{}{}
	people := map[string]struct{}{}
	byName := uniqueCounter{}
	dayVisitors := uniqueCounter{}
	dayEvents := map[string]int{}
	methods := uniqueCounter{}
	langs := uniqueCounter{}
	countries := uniqueCounter{}
	// Первый внешний источник посетителя за период; без такого — прямой заход.
	type touch struct {
		ts  int64
		src string
	}
	firstTouch := map[string]touch{}

	// Браузер → аккаунт: последний вход в этом браузере за период.
	accounts := map[string]string{}
	seenAt := map[string]int64{}
	for _, e := range events {
		if e.AnonID == "" || e.UserEmail == "" {
			continue
		}
		if at, ok := seenAt[e.AnonID]; !ok || e.TS >= at {
			accounts[e.AnonID], seenAt[e.AnonID] = e.UserEmail, e.TS
		}
	}

	for _, e := range events {
		s.EventsTotal++
		s.ByName[e.Name]++
		dayEvents[e.Day]++
		if e.AnonID != "" {
			visitors[e.AnonID] = struct{}{}
			dayVisitors.add(e.Day, e.AnonID)
		}
		if e.UserEmail != "" {
			users[e.UserEmail] = struct{}{}
		}
		actor := e.actor(accounts)
		if actor != "" {
			people[actor] = struct{}{}
		}
		byName.add(e.Name, actor)
		langs.add(e.Lang, actor)
		countries.add(e.Country, actor)
		if e.Name == "payment_method_select" {
			methods.add(propString(e.Props, "method"), actor)
		}
		if e.Name == "page_view" && e.AnonID != "" {
			src := eventSource(e)
			cur, seen := firstTouch[e.AnonID]
			switch {
			case !seen:
				firstTouch[e.AnonID] = touch{e.TS, src}
			case src != SourceDirect && (cur.src == SourceDirect || e.TS < cur.ts):
				firstTouch[e.AnonID] = touch{e.TS, src}
			}
		}
	}
	s.Visitors = len(visitors)
	s.Users = len(users)
	s.People = len(people)
	byName.counts(s.PeopleByName)

	for _, day := range days {
		s.ByDay = append(s.ByDay, DayCount{Day: day, Visitors: len(dayVisitors[day]), Events: dayEvents[day]})
	}
	for name, def := range funnels {
		out := make([]FunnelStep, 0, len(def))
		var passed map[string]struct{}
		for i, step := range def {
			did := map[string]struct{}{}
			for _, ev := range step.Any {
				for who := range byName[ev] {
					if i == 0 {
						did[who] = struct{}{}
					} else if _, ok := passed[who]; ok {
						did[who] = struct{}{}
					}
				}
			}
			passed = did
			out = append(out, FunnelStep{Step: step.ID, Visitors: len(did)})
		}
		s.Funnels[name] = out
	}
	s.PaymentMethods = methods.counts(map[string]int{"card_ru": 0, "telegram_stars": 0, "card_foreign": 0})
	s.Languages = langs.counts(map[string]int{})
	s.Countries = countries.counts(map[string]int{})
	s.Sources = map[string]int{}
	for _, t := range firstTouch {
		s.Sources[t.src]++
	}

	latest := make([]Event, len(events))
	copy(latest, events)
	sort.SliceStable(latest, func(i, j int) bool { return latest[i].SortKey > latest[j].SortKey })
	for _, e := range latest {
		if e.Name == "support_message" && len(s.SupportMessages) < maxSupportInSummary {
			s.SupportMessages = append(s.SupportMessages, SupportView{
				TS:       e.TS,
				Name:     propString(e.Props, "name"),
				Email:    propString(e.Props, "email"),
				Telegram: propString(e.Props, "telegram"),
				Message:  propString(e.Props, "message"),
				Path:     e.Path,
			})
		}
		if len(s.Recent) < maxRecentInSummary {
			props := e.Props
			if props == nil {
				props = map[string]any{}
			}
			s.Recent = append(s.Recent, RecentEvent{TS: e.TS, Name: e.Name, Who: e.who(), Path: e.Path, Props: props, Country: e.Country})
		}
	}
	return s
}
