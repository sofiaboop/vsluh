package exercises

import (
	"fmt"
	"testing"
	"time"

	"common/domain"
)

func ids() NewID {
	n := 0
	return func() string { n++; return fmt.Sprintf("t%d", n) }
}

// fillersMetrics — минутный ответ на 100 слов с заданным числом паразитов.
func fillersMetrics(fillers int) domain.Metrics {
	return domain.Metrics{DurationSec: 60, SpeechSec: 55, WordCount: 100, WordsPerMin: 130, FillerCount: fillers}
}

func TestLibraryIsConsistent(t *testing.T) {
	seen := map[string]bool{}
	for _, e := range All() {
		if seen[e.ID] {
			t.Fatalf("упражнение %s повторяется", e.ID)
		}
		seen[e.ID] = true
		if e.SetsTotal <= 0 || e.PeriodDays <= 0 {
			t.Fatalf("%s: нет плана подходов или срока", e.ID)
		}
		if e.Online != (e.AttemptSec > 0) {
			t.Fatalf("%s: онлайн-упражнению нужна длина попытки, офлайн — нет", e.ID)
		}
		if e.Problem != "" {
			if _, ok := ProblemByID(e.Problem); !ok {
				t.Fatalf("%s: неизвестная проблема %s", e.ID, e.Problem)
			}
		}
	}
	for _, p := range Problems() {
		if len(ForProblem(p.ID)) == 0 {
			t.Fatalf("у проблемы %s нет упражнений", p.ID)
		}
		if worse(p, p.Target, p.Detect) {
			t.Fatalf("%s: цель хуже порога назначения", p.ID)
		}
	}
}

func TestDetectIgnoresSmallSamplesAndSingleSlips(t *testing.T) {
	short := domain.Metrics{DurationSec: 20, WordCount: 12, FillerCount: 4, WordsPerMin: 200}
	for _, d := range Detect(short, 60) {
		if d.Problem.ID != "short" {
			t.Fatalf("на 12 словах нашли %s", d.Problem.ID)
		}
	}
	// Два паразита на 40 слов — 5 на сотню, но это ещё не привычка.
	m := domain.Metrics{DurationSec: 60, SpeechSec: 50, WordCount: 40, WordsPerMin: 120, FillerCount: 2}
	if got := Detect(m, 60); len(got) != 0 {
		t.Fatalf("единичные паразиты дали задание: %+v", got)
	}
}

func TestApplyAssignsOneTaskPerProblem(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	next := ids()

	first := Apply(now, "a@b.c", nil, fillersMetrics(8), 60, "c1", next)
	if len(first.Created) != 1 || first.Created[0].ExerciseID != "pause-instead" {
		t.Fatalf("ожидали одно задание pause-instead, получили %+v", first.Created)
	}
	task := first.Created[0]
	if task.Baseline != 8 || !task.HasBaseline || task.DueAt != now.Add(5*24*time.Hour).Unix() {
		t.Fatalf("задание собрано неверно: %+v", task)
	}

	// Тот же разбор ещё раз: второго задания на ту же проблему нет, есть замер.
	second := Apply(now.Add(time.Hour), "a@b.c", []domain.Task{task}, fillersMetrics(6), 60, "c2", next)
	if len(second.Created) != 0 {
		t.Fatalf("задание задублировалось: %+v", second.Created)
	}
	if len(second.Progress) != 1 || second.Progress[0].ChangePct != 25 {
		t.Fatalf("прогресс 8→6 должен быть +25%%: %+v", second.Progress)
	}
	if len(second.Changed) != 1 || len(second.Changed[0].Measurements) != 1 {
		t.Fatalf("замер не дописан: %+v", second.Changed)
	}
}

func TestApplyEscalatesWhenNoImprovement(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	next := ids()
	tasks := Apply(now, "a@b.c", nil, fillersMetrics(8), 60, "c0", next).Created

	var plan Plan
	for i := 1; i <= 3; i++ {
		plan = Apply(now.Add(time.Duration(i)*time.Hour), "a@b.c", tasks, fillersMetrics(8), 60, fmt.Sprintf("c%d", i), next)
		tasks = merge(tasks, plan.Changed)
		if i < 3 && len(plan.Created) != 0 {
			t.Fatalf("добавили упражнение раньше трёх замеров: %+v", plan.Created)
		}
	}
	if len(plan.Created) != 1 || plan.Created[0].ExerciseID != "banned-word" || plan.Created[0].Source != domain.TaskSourceEscalation {
		t.Fatalf("ожидали добавку banned-word, получили %+v", plan.Created)
	}

	// Добавка одна: на следующих разборах третьего задания нет.
	plan = Apply(now.Add(5*time.Hour), "a@b.c", tasks, fillersMetrics(8), 60, "c5", next)
	if len(plan.Created) != 0 {
		t.Fatalf("лишняя добавка: %+v", plan.Created)
	}
	if len(plan.Progress) != 2 {
		t.Fatalf("замер должен попасть в оба задания: %+v", plan.Progress)
	}
}

func TestApplyNoEscalationWhenImproving(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	next := ids()
	tasks := Apply(now, "a@b.c", nil, fillersMetrics(8), 60, "c0", next).Created
	for i, f := range []int{7, 6, 5} {
		plan := Apply(now.Add(time.Duration(i+1)*time.Hour), "a@b.c", tasks, fillersMetrics(f), 60, "c", next)
		if len(plan.Created) != 0 {
			t.Fatalf("при улучшении добавили упражнение: %+v", plan.Created)
		}
		tasks = merge(tasks, plan.Changed)
	}
}

func TestApplyRotatesLevelAfterClosedTask(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	closed := domain.Task{ID: "old", ExerciseID: "pause-instead", Problem: "fillers", Status: domain.TaskDone}
	plan := Apply(now, "a@b.c", []domain.Task{closed}, fillersMetrics(8), 60, "c", ids())
	if len(plan.Created) != 1 || plan.Created[0].ExerciseID != "banned-word" {
		t.Fatalf("после закрытого задания ждём следующий уровень: %+v", plan.Created)
	}
}

func TestScore(t *testing.T) {
	fillers, _ := ProblemByID("fillers")
	if Score(fillers, 1) != 100 || Score(fillers, 4) != 50 || Score(fillers, 0) != 100 {
		t.Fatalf("оценка паразитов посчитана неверно")
	}
	short, _ := ProblemByID("short")
	if Score(short, 45) != 100 || Score(short, 22.5) != 50 {
		t.Fatalf("оценка длины посчитана неверно")
	}
}

func TestCloseRules(t *testing.T) {
	task := domain.Task{Status: domain.TaskActive, SetsTotal: 3, SetsDone: 1, DueAt: 100}
	if task.CanClose(domain.TaskDone, 50) == nil {
		t.Fatal("закрыли как сделанное до срока и без подходов")
	}
	if task.CanClose(domain.TaskNotDone, 50) != nil || task.CanClose(domain.TaskDone, 100) != nil {
		t.Fatal("должны разрешить пропуск и закрытие после срока")
	}
	task.SetsDone = 3
	if task.CanClose(domain.TaskDone, 50) != nil || task.AddSet() {
		t.Fatal("все подходы сделаны — закрыть можно, лишний подход не засчитывается")
	}
}

func merge(tasks, changed []domain.Task) []domain.Task {
	out := append([]domain.Task{}, tasks...)
	for _, c := range changed {
		found := false
		for i := range out {
			if out[i].ID == c.ID {
				out[i], found = c, true
			}
		}
		if !found {
			out = append(out, c)
		}
	}
	return out
}
