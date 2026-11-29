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
	"sort"
	"strings"
	"sync"
	"time"

	"common/ai"
	"common/analysis"
	"common/domain"
	"common/exercises"

	"github.com/aws/aws-lambda-go/events"
)

// exerciseDailyLimit — бесплатных онлайн-попыток упражнений в сутки. Распознавание
// стоит денег, поэтому совсем без предела нельзя, но домашку он не ограничивает.
const exerciseDailyLimit = 20

// exerciseMinWords — меньше этого попытку не засчитываем: мерить не на чем.
const exerciseMinWords = 15

// archiveLimit — сколько закрытых заданий показываем в архиве.
const archiveLimit = 50

// trendChecks — по скольким последним разборам строится динамика проблем.
const trendChecks = 60

func newTaskID(now time.Time) string {
	buf := make([]byte, 4)
	_, _ = rand.Read(buf)
	return fmt.Sprintf("%013d-%s", now.UnixMilli(), hex.EncodeToString(buf))
}

// assignTasks применяет свежий разбор к центру заданий. Ошибка здесь не должна
// ломать разбор: человек уже получил метрики, задания догонят в следующий раз.
func assignTasks(ctx context.Context, check domain.Check) *exercises.Plan {
	if !tasksReady() {
		return nil
	}
	list, err := tasks.List(ctx, check.UserEmail)
	if err != nil {
		log.Printf("assign tasks: %v", err)
		return nil
	}
	now := time.Unix(check.CreatedAt, 0)
	_, planned := check.Mode.Durations()
	plan := exercises.Apply(now, check.UserEmail, list, check.Metrics, planned, check.ID, func() string { return newTaskID(now) })
	for _, t := range plan.Changed {
		if err := tasks.Put(ctx, t); err != nil {
			log.Printf("save task: %v", err)
			return nil
		}
	}
	return &plan
}

// countAttempt прибавляет попытку в рейтинг. Сбой счётчика — не повод ронять ответ.
func countAttempt(ctx context.Context, email string, now time.Time) {
	if err := users.CountAttempt(ctx, email, now); err != nil {
		log.Printf("count attempt: %v", err)
	}
}

// ListTasks отдаёт центр заданий: активные, архив и динамику проблем.
func ListTasks(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	claims, ok := authorizedClaims(req)
	if !ok {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}
	if !tasksReady() {
		return respondError(http.StatusServiceUnavailable, "tasks are not configured")
	}

	list, err := tasks.List(ctx, claims.Email)
	if err != nil {
		log.Printf("list tasks: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	active, archive := []domain.Task{}, []domain.Task{}
	for _, t := range list {
		if t.Status == domain.TaskActive {
			active = append(active, t)
		} else if len(archive) < archiveLimit {
			archive = append(archive, t)
		}
	}
	sort.SliceStable(archive, func(i, j int) bool { return archive[i].ClosedAt > archive[j].ClosedAt })

	recent, _, err := checks.List(ctx, claims.Email, trendChecks, "")
	if err != nil {
		log.Printf("list tasks checks: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}

	return respondJSON(http.StatusOK, map[string]any{
		"active":   active,
		"archive":  archive,
		"problems": exercises.Trends(list, recent),
		"now":      time.Now().Unix(),
	})
}

type createTaskRequest struct {
	ExerciseID string `json:"exercise_id"`
}

// CreateTask добавляет упражнение из библиотеки в задания по желанию пользователя.
// База — последний разбор, если в нём проблему можно измерить.
func CreateTask(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	claims, ok := authorizedClaims(req)
	if !ok {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}
	if !tasksReady() {
		return respondError(http.StatusServiceUnavailable, "tasks are not configured")
	}
	var body createTaskRequest
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return respondError(http.StatusBadRequest, "invalid json body")
	}
	exercise, found := exercises.ByID(body.ExerciseID)
	if !found {
		return respondError(http.StatusUnprocessableEntity, "unknown exercise")
	}

	list, err := tasks.List(ctx, claims.Email)
	if err != nil {
		log.Printf("create task: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	for _, t := range list {
		if t.Status == domain.TaskActive && t.ExerciseID == exercise.ID {
			return respondError(http.StatusConflict, domain.ErrTaskDuplicate.Error())
		}
	}

	baseline, hasBaseline := 0.0, false
	if p, ok := exercises.ProblemByID(exercise.Problem); ok {
		if last, _, err := checks.List(ctx, claims.Email, 1, ""); err == nil && len(last) == 1 {
			_, planned := last[0].Mode.Durations()
			baseline, hasBaseline = exercises.Measure(p, last[0].Metrics, planned)
		}
	}

	now := time.Now()
	task := exercises.NewTask(claims.Email, exercise, domain.TaskSourceManual, baseline, hasBaseline, now,
		func() string { return newTaskID(now) })
	if err := tasks.Put(ctx, task); err != nil {
		log.Printf("create task: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	return respondJSON(http.StatusCreated, map[string]any{"task": task})
}

// TaskSet засчитывает подход офлайн-упражнения.
func TaskSet(ctx context.Context, req events.APIGatewayProxyRequest, id string) (events.APIGatewayProxyResponse, error) {
	return updateTask(ctx, req, id, func(t *domain.Task, _ time.Time) error {
		if t.Status != domain.TaskActive {
			return domain.ErrTaskClosed
		}
		t.AddSet()
		return nil
	})
}

type closeTaskRequest struct {
	Outcome string `json:"outcome"`
}

// CloseTask закрывает задание: «сделал» или «не сделал». Закрытое уходит в архив.
func CloseTask(ctx context.Context, req events.APIGatewayProxyRequest, id string) (events.APIGatewayProxyResponse, error) {
	var body closeTaskRequest
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return respondError(http.StatusBadRequest, "invalid json body")
	}
	return updateTask(ctx, req, id, func(t *domain.Task, now time.Time) error {
		if err := t.CanClose(body.Outcome, now.Unix()); err != nil {
			return err
		}
		t.Status = body.Outcome
		t.ClosedAt = now.Unix()
		return nil
	})
}

func updateTask(ctx context.Context, req events.APIGatewayProxyRequest, id string, change func(*domain.Task, time.Time) error) (events.APIGatewayProxyResponse, error) {
	claims, ok := authorizedClaims(req)
	if !ok {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}
	if !tasksReady() {
		return respondError(http.StatusServiceUnavailable, "tasks are not configured")
	}
	task, err := tasks.Get(ctx, claims.Email, id)
	if errors.Is(err, domain.ErrTaskNotFound) {
		return respondError(http.StatusNotFound, err.Error())
	}
	if err != nil {
		log.Printf("get task: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}

	now := time.Now()
	if err := change(&task, now); err != nil {
		switch {
		case errors.Is(err, domain.ErrUnknownOutcome):
			return respondError(http.StatusUnprocessableEntity, err.Error())
		default:
			return respondError(http.StatusConflict, err.Error())
		}
	}
	if err := tasks.Put(ctx, task); err != nil {
		log.Printf("update task: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	return respondJSON(http.StatusOK, map[string]any{"task": task})
}

type attemptRequest struct {
	AudioBase64 string  `json:"audio_base64"`
	Format      string  `json:"format"`
	Language    string  `json:"language"`
	DurationSec float64 `json:"duration_sec"`
	TaskID      string  `json:"task_id"`
}

// attemptResult — оценка попытки: значение метрики, цель и сравнение с базой.
type attemptResult struct {
	Value     float64 `json:"value"`
	Target    float64 `json:"target"`
	Baseline  float64 `json:"baseline"`
	HasBase   bool    `json:"has_baseline"`
	ChangePct int     `json:"change_pct"`
	Score     int     `json:"score"`
	Passed    bool    `json:"passed"`
}

// ExerciseAttempt принимает онлайн-попытку упражнения: распознаёт запись,
// меряет метрику проблемы и сравнивает с целью и с базой задания.
func ExerciseAttempt(ctx context.Context, req events.APIGatewayProxyRequest, exerciseID string) (events.APIGatewayProxyResponse, error) {
	claims, ok := authorizedClaims(req)
	if !ok {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}
	if !checksReady() || !tasksReady() {
		return respondError(http.StatusServiceUnavailable, "exercises are not configured")
	}
	exercise, found := exercises.ByID(exerciseID)
	problem, measurable := exercises.ProblemByID(exercise.Problem)
	if !found || !exercise.Online || !measurable {
		return respondError(http.StatusNotFound, "exercise not found")
	}

	var body attemptRequest
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return respondError(http.StatusBadRequest, "invalid json body")
	}
	format := strings.ToLower(body.Format)
	if _, ok := audioFormats[format]; !ok {
		return respondError(http.StatusUnprocessableEntity, "unsupported audio format")
	}
	audio, err := base64.StdEncoding.DecodeString(stripDataURI(body.AudioBase64))
	if err != nil || len(audio) == 0 {
		return respondError(http.StatusBadRequest, "invalid audio payload")
	}
	if len(audio) > domain.MaxAudioBytes {
		return respondError(http.StatusRequestEntityTooLarge, "audio is too large")
	}

	var task *domain.Task
	if body.TaskID != "" {
		t, err := tasks.Get(ctx, claims.Email, body.TaskID)
		if errors.Is(err, domain.ErrTaskNotFound) || (err == nil && t.ExerciseID != exercise.ID) {
			return respondError(http.StatusNotFound, domain.ErrTaskNotFound.Error())
		}
		if err != nil {
			log.Printf("attempt task: %v", err)
			return respondError(http.StatusInternalServerError, "internal server error")
		}
		if t.Status != domain.TaskActive {
			return respondError(http.StatusConflict, domain.ErrTaskClosed.Error())
		}
		task = &t
	}

	now := time.Now()
	allowed, err := users.SpendExercise(ctx, claims.Email, exerciseDailyLimit, now)
	if err != nil {
		log.Printf("spend exercise: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	if !allowed {
		return respondError(http.StatusTooManyRequests, "daily exercise limit reached")
	}
	refund := func() {
		if err := users.RefundExercise(ctx, claims.Email, now); err != nil {
			log.Printf("refund exercise: %v", err)
		}
	}

	language := body.Language
	if language == "" {
		language = "ru"
	}
	asrCtx, cancel := context.WithTimeout(ctx, transcribeTimeout)
	transcript, err := models.Transcribe(asrCtx, audio, format, language)
	cancel()
	if err != nil {
		refund()
		if errors.Is(err, ai.ErrNoSpeech) {
			return respondError(http.StatusUnprocessableEntity, "no speech recognized")
		}
		log.Printf("exercise transcribe: %v", err)
		return respondError(http.StatusServiceUnavailable, "speech recognition failed")
	}

	words := make([]analysis.Word, 0, len(transcript.Words))
	for _, w := range transcript.Words {
		words = append(words, analysis.Word{Text: w.Text, Begin: w.Begin, End: w.End})
	}
	duration := body.DurationSec
	if duration <= 0 || duration > float64(exercise.AttemptSec)+durationSlackSec {
		duration = float64(exercise.AttemptSec)
	}
	metrics := analysis.Build(transcript.Text, words, duration)
	if metrics.WordCount < exerciseMinWords && problem.ID != "short" {
		refund()
		return respondError(http.StatusUnprocessableEntity, "too few words")
	}

	// Короткий ответ мерим как минутный: упражнение и длится минуту.
	measured := problem
	measured.MinWords = 0
	value, _ := exercises.Measure(measured, metrics, max(exercise.AttemptSec, 60))
	result := attemptResult{
		Value:  value,
		Target: problem.Target,
		Score:  exercises.Score(problem, value),
		Passed: exercises.Meets(problem, value),
	}
	if task != nil && task.HasBaseline {
		result.Baseline, result.HasBase = task.Baseline, true
		result.ChangePct = int(exercises.Improvement(problem, task.Baseline, value) * 100)
	}

	if task != nil {
		task.AddAttempt(domain.TaskAttempt{At: now.Unix(), Value: value, Score: result.Score, Passed: result.Passed})
		if err := tasks.Put(ctx, *task); err != nil {
			log.Printf("save attempt: %v", err)
			return respondError(http.StatusInternalServerError, "internal server error")
		}
	}
	countAttempt(ctx, claims.Email, now)

	user, _, _ := users.ByEmail(ctx, claims.Email)
	trackServer(ctx, req, "exercise_attempt_done", user, map[string]any{
		"exercise_id": exercise.ID,
		"score":       float64(result.Score),
		"passed":      result.Passed,
		"with_task":   task != nil,
	})

	return respondJSON(http.StatusOK, map[string]any{
		"result":     result,
		"metrics":    metrics,
		"transcript": transcript.Text,
		"task":       task,
	})
}

// boardTTL — как долго держим скан пользователей. Рейтинг публичный и его
// открывают без входа: не сканируем таблицу на каждый заход.
const boardTTL = 30 * time.Second

var boardCache struct {
	sync.Mutex
	at    time.Time
	users []domain.BoardUser
}

func boardUsers(ctx context.Context, now time.Time) ([]domain.BoardUser, error) {
	boardCache.Lock()
	defer boardCache.Unlock()
	if boardCache.users != nil && now.Sub(boardCache.at) < boardTTL {
		return boardCache.users, nil
	}
	list, err := users.Board(ctx)
	if err != nil {
		return nil, err
	}
	boardCache.users, boardCache.at = list, now
	return list, nil
}

// Leaderboard — публичный рейтинг по числу попыток. С токеном добавляет место
// зрителя и его соседей. Свежая попытка зрителя видна сразу: его строку
// подставляем из таблицы поверх закэшированного скана.
func Leaderboard(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if !authReady() {
		return respondError(http.StatusServiceUnavailable, "auth is not configured")
	}
	period := req.QueryStringParameters["period"]
	if period != domain.BoardToday {
		period = domain.BoardAll
	}

	now := time.Now()
	list, err := boardUsers(ctx, now)
	if err != nil {
		log.Printf("leaderboard: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}

	me := ""
	if claims, ok := claimsFromRequest(req); ok {
		me = claims.Email
		if user, found, err := users.ByEmail(ctx, me); err == nil && found {
			list = withFresh(list, user)
		}
	}

	return respondJSON(http.StatusOK, map[string]any{
		"board": domain.BuildBoard(list, period, domain.QuotaDay(now), me),
	})
}

func withFresh(list []domain.BoardUser, user domain.User) []domain.BoardUser {
	fresh := domain.BoardUser{
		Email:         user.Email,
		Name:          user.Name,
		CreatedAt:     user.CreatedAt,
		AttemptsTotal: user.AttemptsTotal,
		AttemptsDay:   user.AttemptsDay,
		AttemptsToday: user.AttemptsToday,
	}
	out := make([]domain.BoardUser, 0, len(list)+1)
	replaced := false
	for _, u := range list {
		if u.Email == user.Email {
			out = append(out, fresh)
			replaced = true
			continue
		}
		out = append(out, u)
	}
	if !replaced {
		out = append(out, fresh)
	}
	return out
}
