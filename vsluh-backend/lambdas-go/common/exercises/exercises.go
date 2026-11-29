// Package exercises — библиотека упражнений и правила, по которым они
// назначаются. Пороговые значения и состав библиотеки лежат в library.json:
// тот же файл читает фронт, поэтому расхождения между ними быть не может.
package exercises

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"sort"

	"common/domain"
)

//go:embed library.json
var raw []byte

// Направление, в котором метрика становится лучше.
const (
	Lower  = "lower"
	Higher = "higher"
)

// Problem — измеримая проблема речи и её пороги.
type Problem struct {
	ID     string  `json:"id"`
	Better string  `json:"better"`
	Detect float64 `json:"detect"`
	Target float64 `json:"target"`
	// MinWords — ниже этого объёма метрику не считаем: на десятке слов
	// одно «ну» превращается в десять процентов.
	MinWords int `json:"min_words"`
	// MinCount — сколько раз событие должно случиться, чтобы назначить упражнение:
	// единичную оговорку не наказываем.
	MinCount int `json:"min_count"`
}

// Exercise — упражнение библиотеки. Тексты живут на фронте, здесь только правила.
type Exercise struct {
	ID         string `json:"id"`
	Problem    string `json:"problem"`
	Level      int    `json:"level"`
	Online     bool   `json:"online"`
	PeriodDays int    `json:"period_days"`
	SetsTotal  int    `json:"sets_total"`
	AttemptSec int    `json:"attempt_sec"`
}

type library struct {
	Problems  []Problem  `json:"problems"`
	Exercises []Exercise `json:"exercises"`
}

var lib = mustLoad(raw)

func mustLoad(data []byte) library {
	var l library
	if err := json.Unmarshal(data, &l); err != nil {
		panic(fmt.Sprintf("exercises: library.json: %v", err))
	}
	return l
}

// Problems возвращает проблемы в порядке приоритета назначения.
func Problems() []Problem { return lib.Problems }

// All возвращает всю библиотеку.
func All() []Exercise { return lib.Exercises }

// ProblemByID ищет проблему.
func ProblemByID(id string) (Problem, bool) {
	for _, p := range lib.Problems {
		if p.ID == id {
			return p, true
		}
	}
	return Problem{}, false
}

// ByID ищет упражнение.
func ByID(id string) (Exercise, bool) {
	for _, e := range lib.Exercises {
		if e.ID == id {
			return e, true
		}
	}
	return Exercise{}, false
}

// ForProblem отдаёт упражнения проблемы по возрастанию уровня.
func ForProblem(problem string) []Exercise {
	var out []Exercise
	for _, e := range lib.Exercises {
		if e.Problem == problem && problem != "" {
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Level < out[j].Level })
	return out
}

// minPauseWindowSec — короче этого паузы в минуту считать не на чем.
const minPauseWindowSec = 20

// fullAnswerSec — короткий ответ ищем только там, где на него давали минуту.
const fullAnswerSec = 60

// Measure считает метрику проблемы по разбору. plannedSec — сколько времени
// отводилось на ответ. ok=false — данных мало, замер не засчитываем.
func Measure(p Problem, m domain.Metrics, plannedSec int) (float64, bool) {
	if m.WordCount < p.MinWords {
		return 0, false
	}
	switch p.ID {
	case "fillers":
		return round1(float64(m.FillerCount) * 100 / float64(m.WordCount)), true
	case "repeats":
		return round1(float64(m.RepeatCount) * 100 / float64(m.WordCount)), true
	case "pauses":
		if m.DurationSec < minPauseWindowSec {
			return 0, false
		}
		return round1(float64(m.LongPauses) * 60 / m.DurationSec), true
	case "pace_fast", "pace_slow":
		if m.WordsPerMin <= 0 {
			return 0, false
		}
		return float64(m.WordsPerMin), true
	case "short":
		if plannedSec < fullAnswerSec {
			return 0, false
		}
		if m.WordCount == 0 {
			return 0, true
		}
		return round1(m.SpeechSec), true
	}
	return 0, false
}

// count — абсолютное число событий проблемы, для порога MinCount.
func count(p Problem, m domain.Metrics) int {
	switch p.ID {
	case "fillers":
		return m.FillerCount
	case "repeats":
		return m.RepeatCount
	case "pauses":
		return m.LongPauses
	}
	return math.MaxInt
}

// worse сообщает, хуже ли a, чем b, для направления проблемы.
func worse(p Problem, a, b float64) bool {
	if p.Better == Higher {
		return a < b
	}
	return a > b
}

// Detected — найденная в разборе проблема и её значение.
type Detected struct {
	Problem Problem
	Value   float64
}

// Detect находит проблемы разбора, по которым есть основания дать упражнение.
func Detect(m domain.Metrics, plannedSec int) []Detected {
	var out []Detected
	for _, p := range lib.Problems {
		value, ok := Measure(p, m, plannedSec)
		if !ok || count(p, m) < p.MinCount {
			continue
		}
		if worse(p, value, p.Detect) || (p.Better == Lower && value == p.Detect) {
			out = append(out, Detected{Problem: p, Value: value})
		}
	}
	return out
}

// Meets — достигнута ли цель упражнения.
func Meets(p Problem, value float64) bool {
	return !worse(p, value, p.Target)
}

// Improvement — относительное улучшение value к baseline: 0.1 — на 10% лучше,
// отрицательное — хуже. С нулевой базой сравнивать не с чем.
func Improvement(p Problem, baseline, value float64) float64 {
	if baseline == 0 {
		return 0
	}
	if p.Better == Higher {
		return (value - baseline) / baseline
	}
	return (baseline - value) / baseline
}

// Score переводит значение в оценку 0–100: цель достигнута — 100,
// дальше пропорционально расстоянию до цели.
func Score(p Problem, value float64) int {
	if Meets(p, value) {
		return 100
	}
	var ratio float64
	if p.Better == Higher {
		ratio = value / p.Target
	} else if value > 0 {
		ratio = p.Target / value
	}
	return int(math.Round(math.Max(0, math.Min(1, ratio)) * 100))
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}
