package exercises

import (
	"time"

	"common/domain"
)

// Правила центра заданий:
//   - на одну проблему — одно активное задание, сколько бы разборов её ни показали;
//   - каждый следующий разбор дописывает замер во все активные задания по проблеме;
//   - если после трёх замеров метрика не стала лучше базы хотя бы на 10%,
//     добавляем следующее упражнение той же проблемы, но не больше двух активных.
const (
	escalateAfter       = 3
	escalateMinImprove  = 0.10
	maxActivePerProblem = 2
	// maxNewPerCheck — больше двух новых заданий за раз — уже не план, а список упрёков.
	maxNewPerCheck = 2
)

// Progress — как изменилась метрика задания в этом разборе.
type Progress struct {
	TaskID     string  `json:"task_id"`
	ExerciseID string  `json:"exercise_id"`
	Problem    string  `json:"problem"`
	Baseline   float64 `json:"baseline"`
	Value      float64 `json:"value"`
	Target     float64 `json:"target"`
	// ChangePct — улучшение к базе в процентах, отрицательное — стало хуже.
	ChangePct int  `json:"change_pct"`
	Met       bool `json:"met"`
}

// Plan — итог разбора для центра заданий.
type Plan struct {
	// Changed — задания, которые надо сохранить: и обновлённые, и новые.
	Changed  []domain.Task `json:"-"`
	Created  []domain.Task `json:"created"`
	Progress []Progress    `json:"progress"`
}

// NewID выдаёт идентификатор задания.
type NewID func() string

// Apply применяет разбор к заданиям пользователя. tasks — все его задания,
// включая архив: по ним выбирается следующий уровень упражнения.
func Apply(now time.Time, email string, tasks []domain.Task, m domain.Metrics, plannedSec int, checkID string, newID NewID) Plan {
	plan := Plan{Created: []domain.Task{}, Progress: []Progress{}}
	at := now.Unix()

	active := map[string][]int{}
	for i, t := range tasks {
		if t.Status == domain.TaskActive && t.Problem != "" {
			active[t.Problem] = append(active[t.Problem], i)
		}
	}

	// Замеры по активным заданиям и добавка, если не помогает.
	var escalations []domain.Task
	for _, p := range lib.Problems {
		idx := active[p.ID]
		if len(idx) == 0 {
			continue
		}
		value, ok := Measure(p, m, plannedSec)
		if !ok {
			continue
		}
		for _, i := range idx {
			t := &tasks[i]
			t.AddMeasurement(domain.TaskMeasurement{At: at, CheckID: checkID, Value: value})
			if !t.HasBaseline {
				t.Baseline, t.HasBaseline = value, true
			}
			plan.Changed = append(plan.Changed, *t)
			plan.Progress = append(plan.Progress, progressOf(p, *t, value))
		}

		first := &tasks[idx[0]]
		if len(idx) < maxActivePerProblem && needsEscalation(p, *first) {
			if next, ok := nextExercise(p.ID, tasks, first.Level); ok {
				first.Escalated = true
				plan.Changed[indexOf(plan.Changed, first.ID)] = *first
				escalations = append(escalations, newTask(email, next, domain.TaskSourceEscalation, value, true, now, newID))
			}
		}
	}

	// Новые проблемы: задание только там, где активного ещё нет.
	created := 0
	for _, d := range Detect(m, plannedSec) {
		if len(active[d.Problem.ID]) > 0 || created >= maxNewPerCheck {
			continue
		}
		next, ok := nextExercise(d.Problem.ID, tasks, -1)
		if !ok {
			continue
		}
		plan.Created = append(plan.Created, newTask(email, next, domain.TaskSourceAuto, d.Value, true, now, newID))
		created++
	}
	plan.Created = append(plan.Created, escalations...)
	plan.Changed = append(plan.Changed, plan.Created...)
	return plan
}

func indexOf(tasks []domain.Task, id string) int {
	for i := len(tasks) - 1; i >= 0; i-- {
		if tasks[i].ID == id {
			return i
		}
	}
	return -1
}

func progressOf(p Problem, t domain.Task, value float64) Progress {
	return Progress{
		TaskID:     t.ID,
		ExerciseID: t.ExerciseID,
		Problem:    p.ID,
		Baseline:   t.Baseline,
		Value:      value,
		Target:     p.Target,
		ChangePct:  int(Improvement(p, t.Baseline, value) * 100),
		Met:        Meets(p, value),
	}
}

// needsEscalation — три замера после назначения, а среднее по ним не лучше базы на 10%.
func needsEscalation(p Problem, t domain.Task) bool {
	if t.Escalated || !t.HasBaseline || len(t.Measurements) < escalateAfter {
		return false
	}
	last := t.Measurements[len(t.Measurements)-escalateAfter:]
	sum := 0.0
	for _, m := range last {
		sum += m.Value
	}
	avg := sum / escalateAfter
	if Meets(p, avg) {
		return false
	}
	return Improvement(p, t.Baseline, avg) < escalateMinImprove
}

// nextExercise выбирает упражнение проблемы, которое сейчас не активно.
// Начинаем с уровня после after; для первого задания after=-1, и тогда уровень
// зависит от того, сколько заданий по проблеме уже было: по кругу, а не одно и то же.
func nextExercise(problem string, tasks []domain.Task, after int) (Exercise, bool) {
	list := ForProblem(problem)
	if len(list) == 0 {
		return Exercise{}, false
	}
	busy := map[string]bool{}
	past := 0
	for _, t := range tasks {
		if t.Problem != problem {
			continue
		}
		past++
		if t.Status == domain.TaskActive {
			busy[t.ExerciseID] = true
		}
	}
	start := after + 1
	if after < 0 {
		start = past
	}
	for i := 0; i < len(list); i++ {
		e := list[(start+i)%len(list)]
		if !busy[e.ID] {
			return e, true
		}
	}
	return Exercise{}, false
}

// NewTask заводит задание по упражнению библиотеки.
func NewTask(email string, e Exercise, source string, baseline float64, hasBaseline bool, now time.Time, newID NewID) domain.Task {
	return newTask(email, e, source, baseline, hasBaseline, now, newID)
}

func newTask(email string, e Exercise, source string, baseline float64, hasBaseline bool, now time.Time, newID NewID) domain.Task {
	return domain.Task{
		UserEmail:    email,
		ID:           newID(),
		ExerciseID:   e.ID,
		Problem:      e.Problem,
		Level:        e.Level,
		Status:       domain.TaskActive,
		Source:       source,
		AssignedAt:   now.Unix(),
		DueAt:        now.Add(time.Duration(e.PeriodDays) * 24 * time.Hour).Unix(),
		SetsTotal:    e.SetsTotal,
		Baseline:     baseline,
		HasBaseline:  hasBaseline,
		Measurements: []domain.TaskMeasurement{},
		Attempts:     []domain.TaskAttempt{},
	}
}

// SeriesPoint — значение метрики проблемы в одном разборе.
type SeriesPoint struct {
	At    int64   `json:"at"`
	Value float64 `json:"value"`
}

// Trend — динамика проблемы по разборам для страницы заданий.
type Trend struct {
	Problem string        `json:"problem"`
	Better  string        `json:"better"`
	Target  float64       `json:"target"`
	Series  []SeriesPoint `json:"series"`
	// ChangePct — среднее трёх последних замеров к первому, в процентах улучшения.
	ChangePct int  `json:"change_pct"`
	Met       bool `json:"met"`
	Active    bool `json:"active"`
}

// MaxTrendPoints — сколько последних разборов показываем на графике проблемы.
const MaxTrendPoints = 20

// Trends строит динамику по проблемам, которые когда-либо назначались.
// checks — от новых к старым, как их отдаёт хранилище.
func Trends(tasks []domain.Task, checks []domain.Check) []Trend {
	seen := map[string]bool{}
	active := map[string]bool{}
	for _, t := range tasks {
		if t.Problem == "" {
			continue
		}
		seen[t.Problem] = true
		if t.Status == domain.TaskActive {
			active[t.Problem] = true
		}
	}

	out := []Trend{}
	for _, p := range lib.Problems {
		if !seen[p.ID] {
			continue
		}
		tr := Trend{Problem: p.ID, Better: p.Better, Target: p.Target, Series: []SeriesPoint{}, Active: active[p.ID]}
		for i := len(checks) - 1; i >= 0; i-- {
			c := checks[i]
			_, planned := c.Mode.Durations()
			if v, ok := Measure(p, c.Metrics, planned); ok {
				tr.Series = append(tr.Series, SeriesPoint{At: c.CreatedAt, Value: v})
			}
		}
		if len(tr.Series) > MaxTrendPoints {
			tr.Series = tr.Series[len(tr.Series)-MaxTrendPoints:]
		}
		if n := len(tr.Series); n > 0 {
			k := min(n, escalateAfter)
			sum := 0.0
			for _, s := range tr.Series[n-k:] {
				sum += s.Value
			}
			avg := sum / float64(k)
			if n > 1 {
				tr.ChangePct = int(Improvement(p, tr.Series[0].Value, avg) * 100)
			}
			tr.Met = Meets(p, tr.Series[n-1].Value)
		}
		out = append(out, tr)
	}
	return out
}
