package router

import (
	"context"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

func TestAdviceCheckID(t *testing.T) {
	cases := map[string]string{
		"/v1/checks/abc/advice": "abc",
		"/v1/checks//advice":    "",
		"/v1/checks/a/b/advice": "",
		"/v1/checks/abc":        "",
		"/v1/checks/segments":   "",
		"/v1/other/abc/advice":  "",
	}
	for path, want := range cases {
		if got := adviceCheckID(path); got != want {
			t.Errorf("%s: %q, want %q", path, got, want)
		}
	}
}

// Новые ручки должны доходить до хендлеров, а не падать в 404.
func TestNewRoutesAreWired(t *testing.T) {
	routes := []struct{ method, path string }{
		{http.MethodPut, "/v1/auth/me"},
		{http.MethodPost, "/v1/auth/verify"},
		{http.MethodPost, "/v1/auth/verify/send"},
		{http.MethodPost, "/v1/subscription"},
		{http.MethodPost, "/v1/checks/segments"},
		{http.MethodPost, "/v1/checks/abc/advice"},
		{http.MethodPost, "/v1/events"},
		{http.MethodGet, "/v1/analytics/summary"},
		{http.MethodPost, "/v1/support"},
		{http.MethodGet, "/v1/reviews"},
		{http.MethodPost, "/v1/reviews"},
		{http.MethodGet, "/v1/reviews/mine"},
		{http.MethodDelete, "/v1/reviews/r1"},
		{http.MethodGet, "/v1/tasks"},
		{http.MethodPost, "/v1/tasks"},
		{http.MethodPost, "/v1/tasks/t1/set"},
		{http.MethodPost, "/v1/tasks/t1/close"},
		{http.MethodPost, "/v1/exercises/pause-instead/attempts"},
		{http.MethodGet, "/v1/leaderboard"},
	}
	for _, r := range routes {
		resp, err := Route(context.Background(), events.APIGatewayProxyRequest{HTTPMethod: r.method, Path: r.path})
		if err != nil {
			t.Fatalf("%s %s: %v", r.method, r.path, err)
		}
		if resp.StatusCode == http.StatusNotFound {
			t.Errorf("%s %s: маршрут не найден", r.method, r.path)
		}
	}
}
