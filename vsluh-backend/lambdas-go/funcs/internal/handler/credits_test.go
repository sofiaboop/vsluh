package handler

import (
	"context"
	"net/http"
	"testing"
	"time"

	"common/domain"

	"github.com/aws/aws-lambda-go/events"
)

// Списание — операция владельца баланса: без секрета она недоступна,
// а с настроенным auth, но без токена, отвечает 401 и не трогает DynamoDB.
func TestSpendCreditRequiresAuth(t *testing.T) {
	jwtSecret = nil
	usersTable = ""

	resp, err := SpendCredit(context.Background(), events.APIGatewayProxyRequest{})
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", resp.StatusCode)
	}

	jwtSecret = []byte("test-secret")
	usersTable = "users"
	t.Cleanup(func() { jwtSecret, usersTable = nil, "" })

	resp, err = SpendCredit(context.Background(), events.APIGatewayProxyRequest{})
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", resp.StatusCode)
	}
}

func TestValidateSubscription(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	body := subscriptionRequest{Plan: "basic", PaymentMethod: "card_ru"}

	if status, _ := validateSubscription(domain.User{}, body, now); status != 0 {
		t.Fatalf("без подписки включение разрешено, а получили %d", status)
	}
	active := domain.User{Plan: "basic", PlanUntil: domain.FormatPlanUntil(now.Add(time.Hour))}
	if status, msg := validateSubscription(active, body, now); status != http.StatusConflict || msg != "subscription already active" {
		t.Fatalf("действующая подписка: %d %q", status, msg)
	}
	expired := domain.User{Plan: "basic", PlanUntil: domain.FormatPlanUntil(now.Add(-time.Hour))}
	if status, _ := validateSubscription(expired, body, now); status != 0 {
		t.Fatalf("истёкшую подписку можно продлить, а получили %d", status)
	}
	if status, msg := validateSubscription(domain.User{}, subscriptionRequest{Plan: "gold", PaymentMethod: "card_ru"}, now); status != http.StatusUnprocessableEntity || msg != "unknown plan" {
		t.Fatalf("неизвестный тариф: %d %q", status, msg)
	}
	if status, msg := validateSubscription(domain.User{}, subscriptionRequest{Plan: "basic", PaymentMethod: "cash"}, now); status != http.StatusUnprocessableEntity || msg != "unsupported payment method" {
		t.Fatalf("неизвестный способ оплаты: %d %q", status, msg)
	}
}
