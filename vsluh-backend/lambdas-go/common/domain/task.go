package domain

import "errors"

// Статусы задания. Активное висит в центре заданий, пока пользователь
// не ответит, сделал ли он его; закрытое уезжает в архив.
const (
	TaskActive  = "active"
	TaskDone    = "done"
	TaskNotDone = "not_done"
)

// Откуда задание взялось: назначено по разбору, добавлено вдогонку, когда
// первое не помогло, или взято пользователем из библиотеки самостоятельно.
const (
	TaskSourceAuto       = "auto"
	TaskSourceEscalation = "escalation"
	TaskSourceManual     = "manual"
)

// MaxTaskHistory — сколько последних замеров и попыток держим в задании.
const MaxTaskHistory = 20

var (
	ErrTaskNotFound   = errors.New("task not found")
	ErrTaskClosed     = errors.New("task is closed")
	ErrTaskNotDue     = errors.New("task is not finished yet")
	ErrTaskDuplicate  = errors.New("exercise is already active")
	ErrUnknownOutcome = errors.New("unknown outcome")
)

// TaskMeasurement — значение метрики проблемы в очередном разборе.
type TaskMeasurement struct {
	At      int64   `json:"at"       dynamodbav:"at"`
	CheckID string  `json:"check_id" dynamodbav:"check_id"`
	Value   float64 `json:"value"    dynamodbav:"value"`
}

// TaskAttempt — сданная онлайн-попытка упражнения.
type TaskAttempt struct {
	At     int64   `json:"at"     dynamodbav:"at"`
	Value  float64 `json:"value"  dynamodbav:"value"`
	Score  int     `json:"score"  dynamodbav:"score"`
	Passed bool    `json:"passed" dynamodbav:"passed"`
}

// Task — упражнение, назначенное пользователю. Время — unix-секунды.
type Task struct {
	UserEmail  string `json:"-"           dynamodbav:"user_email"`
	ID         string `json:"id"          dynamodbav:"task_id"`
	ExerciseID string `json:"exercise_id" dynamodbav:"exercise_id"`
	// Problem пустой у общих упражнений вроде разминки: мерить там нечего.
	Problem    string `json:"problem"     dynamodbav:"problem"`
	Level      int    `json:"level"       dynamodbav:"level"`
	Status     string `json:"status"      dynamodbav:"status"`
	Source     string `json:"source"      dynamodbav:"source"`
	AssignedAt int64  `json:"assigned_at" dynamodbav:"assigned_at"`
	DueAt      int64  `json:"due_at"      dynamodbav:"due_at"`
	ClosedAt   int64  `json:"closed_at,omitempty" dynamodbav:"closed_at,omitempty"`
	SetsTotal  int    `json:"sets_total"  dynamodbav:"sets_total"`
	SetsDone   int    `json:"sets_done"   dynamodbav:"sets_done"`
	// Baseline — значение метрики в разборе, по которому задание назначено.
	// HasBaseline=false у взятых вручную, пока не было ни одного разбора.
	Baseline    float64 `json:"baseline"     dynamodbav:"baseline"`
	HasBaseline bool    `json:"has_baseline" dynamodbav:"has_baseline"`
	// Escalated — по этому заданию уже добавлено следующее: второй раз не добавляем.
	Escalated    bool              `json:"escalated"    dynamodbav:"escalated"`
	Measurements []TaskMeasurement `json:"measurements" dynamodbav:"measurements"`
	Attempts     []TaskAttempt     `json:"attempts"     dynamodbav:"attempts"`
}

// Overdue — срок вышел, задание ждёт ответа «сделал или нет».
func (t Task) Overdue(now int64) bool {
	return t.Status == TaskActive && now >= t.DueAt
}

// CanClose проверяет, можно ли закрыть задание с таким итогом. «Сделал» —
// когда все подходы засчитаны или срок вышел; «не сделал» — в любой момент.
func (t Task) CanClose(outcome string, now int64) error {
	if t.Status != TaskActive {
		return ErrTaskClosed
	}
	switch outcome {
	case TaskDone:
		if t.SetsDone < t.SetsTotal && !t.Overdue(now) {
			return ErrTaskNotDue
		}
		return nil
	case TaskNotDone:
		return nil
	default:
		return ErrUnknownOutcome
	}
}

// AddMeasurement дописывает замер, держа только последние MaxTaskHistory.
func (t *Task) AddMeasurement(m TaskMeasurement) {
	t.Measurements = append(t.Measurements, m)
	if len(t.Measurements) > MaxTaskHistory {
		t.Measurements = t.Measurements[len(t.Measurements)-MaxTaskHistory:]
	}
}

// AddAttempt дописывает попытку и засчитывает подход, не выходя за план.
func (t *Task) AddAttempt(a TaskAttempt) {
	t.Attempts = append(t.Attempts, a)
	if len(t.Attempts) > MaxTaskHistory {
		t.Attempts = t.Attempts[len(t.Attempts)-MaxTaskHistory:]
	}
	t.AddSet()
}

// AddSet засчитывает подход; лишние сверх плана не копятся.
func (t *Task) AddSet() bool {
	if t.SetsDone >= t.SetsTotal {
		return false
	}
	t.SetsDone++
	return true
}
