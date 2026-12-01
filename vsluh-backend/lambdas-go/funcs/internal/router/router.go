package router

import (
	"context"
	"net/http"
	"strings"

	"funcs/internal/handler"

	"github.com/aws/aws-lambda-go/events"
)

// JSONHeaders — общие заголовки ответа, включая CORS (см. handler.Headers).
func JSONHeaders() map[string]string {
	return handler.Headers()
}

// Route разбирает метод и путь запроса и вызывает соответствующий хендлер.
func Route(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	path := strings.TrimSuffix(strings.TrimPrefix(req.Path, "/api"), "/")
	if path == "" {
		path = "/"
	}

	switch {
	case req.HTTPMethod == http.MethodOptions:
		return events.APIGatewayProxyResponse{StatusCode: http.StatusNoContent, Headers: JSONHeaders()}, nil

	case req.HTTPMethod == http.MethodGet && path == "/health":
		return handler.Health(ctx)

	case req.HTTPMethod == http.MethodGet && path == "/v1/topics":
		return handler.ListTopics(ctx)

	case req.HTTPMethod == http.MethodPost && path == "/v1/auth/register":
		return handler.Register(ctx, req)

	case req.HTTPMethod == http.MethodPost && path == "/v1/auth/login":
		return handler.Login(ctx, req)

	case req.HTTPMethod == http.MethodPost && path == "/v1/auth/verify":
		return handler.VerifyEmail(ctx, req)

	case req.HTTPMethod == http.MethodPost && path == "/v1/auth/verify/send":
		return handler.ResendVerifyEmail(ctx, req)

	case req.HTTPMethod == http.MethodGet && path == "/v1/auth/me":
		return handler.Me(ctx, req)

	case req.HTTPMethod == http.MethodPut && path == "/v1/auth/me":
		return handler.UpdateMe(ctx, req)

	case req.HTTPMethod == http.MethodPost && path == "/v1/credits/spend":
		return handler.SpendCredit(ctx, req)

	case req.HTTPMethod == http.MethodPost && path == "/v1/subscription":
		return handler.Subscribe(ctx, req)

	case req.HTTPMethod == http.MethodPost && path == "/v1/checks":
		return handler.CreateCheck(ctx, req)

	case req.HTTPMethod == http.MethodPost && path == "/v1/checks/segments":
		return handler.UploadSegment(ctx, req)

	case req.HTTPMethod == http.MethodPost && adviceCheckID(path) != "":
		return handler.CheckAdvice(ctx, req, adviceCheckID(path))

	case req.HTTPMethod == http.MethodPost && path == "/v1/events":
		return handler.PostEvents(ctx, req)

	case req.HTTPMethod == http.MethodGet && path == "/v1/analytics/summary":
		return handler.AnalyticsSummary(ctx, req)

	case req.HTTPMethod == http.MethodPost && path == "/v1/support":
		return handler.PostSupport(ctx, req)

	case req.HTTPMethod == http.MethodGet && path == "/v1/reviews":
		return handler.ListReviews(ctx, req)

	case req.HTTPMethod == http.MethodPost && path == "/v1/reviews":
		return handler.PostReview(ctx, req)

	case req.HTTPMethod == http.MethodGet && path == "/v1/reviews/mine":
		return handler.MyReview(ctx, req)

	case req.HTTPMethod == http.MethodDelete && strings.HasPrefix(path, "/v1/reviews/"):
		return handler.DeleteReview(ctx, req, strings.TrimPrefix(path, "/v1/reviews/"))

	case req.HTTPMethod == http.MethodGet && path == "/v1/checks":
		return handler.ListChecks(ctx, req)

	case req.HTTPMethod == http.MethodGet && strings.HasPrefix(path, "/v1/checks/"):
		return handler.GetCheck(ctx, req, strings.TrimPrefix(path, "/v1/checks/"))

	case req.HTTPMethod == http.MethodGet && path == "/v1/stats":
		return handler.GetStats(ctx, req)

	case req.HTTPMethod == http.MethodGet && path == "/v1/tasks":
		return handler.ListTasks(ctx, req)

	case req.HTTPMethod == http.MethodPost && path == "/v1/tasks":
		return handler.CreateTask(ctx, req)

	case req.HTTPMethod == http.MethodPost && subresource(path, "/v1/tasks/", "/set") != "":
		return handler.TaskSet(ctx, req, subresource(path, "/v1/tasks/", "/set"))

	case req.HTTPMethod == http.MethodPost && subresource(path, "/v1/tasks/", "/close") != "":
		return handler.CloseTask(ctx, req, subresource(path, "/v1/tasks/", "/close"))

	case req.HTTPMethod == http.MethodPost && subresource(path, "/v1/exercises/", "/attempts") != "":
		return handler.ExerciseAttempt(ctx, req, subresource(path, "/v1/exercises/", "/attempts"))

	case req.HTTPMethod == http.MethodGet && path == "/v1/leaderboard":
		return handler.Leaderboard(ctx, req)

	case req.HTTPMethod == http.MethodPost && path == "/v1/sessions":
		return handler.CreateSession(ctx, req)

	default:
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusNotFound,
			Headers:    JSONHeaders(),
			Body:       `{"error":"not found"}`,
		}, nil
	}
}

// adviceCheckID достаёт id из пути /v1/checks/{id}/advice; пусто — путь не тот.
func adviceCheckID(path string) string {
	return subresource(path, "/v1/checks/", "/advice")
}

// subresource достаёт id из пути вида prefix{id}suffix; пусто — путь не тот.
func subresource(path, prefix, suffix string) string {
	rest, ok := strings.CutPrefix(path, prefix)
	if !ok {
		return ""
	}
	id, ok := strings.CutSuffix(rest, suffix)
	if !ok || id == "" || strings.Contains(id, "/") {
		return ""
	}
	return id
}
