package handler

import (
	"context"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

func configureReviews(t *testing.T) {
	t.Helper()
	configureChecks(t)
	reviewsTable = "reviews"
	t.Cleanup(func() { reviewsTable = "" })
}

func TestPostReviewRejections(t *testing.T) {
	configureReviews(t)

	cases := []struct {
		name    string
		headers map[string]string
		body    string
		want    int
	}{
		{"no token", nil, `{"check_id":"c1","stars":5}`, http.StatusUnauthorized},
		{"broken json", authHeader(t), `{`, http.StatusBadRequest},
		{"stars missing", authHeader(t), `{"check_id":"c1"}`, http.StatusUnprocessableEntity},
		{"stars over five", authHeader(t), `{"check_id":"c1","stars":6}`, http.StatusUnprocessableEntity},
		{"no check", authHeader(t), `{"stars":3}`, http.StatusUnprocessableEntity},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := PostReview(context.Background(), events.APIGatewayProxyRequest{Headers: tc.headers, Body: tc.body})
			if err != nil {
				t.Fatalf("PostReview: %v", err)
			}
			if resp.StatusCode != tc.want {
				t.Fatalf("status = %d, want %d (%s)", resp.StatusCode, tc.want, resp.Body)
			}
		})
	}
}

func TestReviewsNeedTable(t *testing.T) {
	configureChecks(t)

	resp, _ := ListReviews(context.Background(), events.APIGatewayProxyRequest{})
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("ListReviews status = %d", resp.StatusCode)
	}
	resp, _ = PostReview(context.Background(), events.APIGatewayProxyRequest{Headers: authHeader(t), Body: `{"check_id":"c1","stars":5}`})
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("PostReview status = %d", resp.StatusCode)
	}
}

func TestMyReviewValidatesCheckID(t *testing.T) {
	configureReviews(t)

	resp, _ := MyReview(context.Background(), events.APIGatewayProxyRequest{Headers: authHeader(t)})
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}
