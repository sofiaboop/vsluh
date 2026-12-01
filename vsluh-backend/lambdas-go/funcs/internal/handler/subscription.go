package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"common/domain"

	"github.com/aws/aws-lambda-go/events"
)

type subscriptionRequest struct {
	Plan          string `json:"plan"`
	PaymentMethod string `json:"payment_method"`
}

// validateSubscription проверяет тело запроса и текущую подписку.
// Возвращает статус и текст ошибки; ноль — можно включать.
func validateSubscription(user domain.User, body subscriptionRequest, now time.Time) (int, string) {
	if _, ok := domain.Plans[body.Plan]; !ok {
		return http.StatusUnprocessableEntity, "unknown plan"
	}
	if !domain.PaymentMethods[body.PaymentMethod] {
		return http.StatusUnprocessableEntity, "unsupported payment method"
	}
	if _, active := user.ActivePlan(now); active {
		return http.StatusConflict, domain.ErrPlanActive.Error()
	}
	return 0, ""
}

func respondPlanActive(user domain.User) (events.APIGatewayProxyResponse, error) {
	return respondJSON(http.StatusConflict, map[string]any{
		"error": domain.ErrPlanActive.Error(),
		"until": user.PlanUntil,
	})
}

// Subscribe включает подписку. Платежей пока нет — тестовый режим: тариф
// включается сразу, способ оплаты только запоминаем.
func Subscribe(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if !authReady() {
		return respondError(http.StatusServiceUnavailable, "auth is not configured")
	}

	claims, ok := claimsFromRequest(req)
	if !ok {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}

	var body subscriptionRequest
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return respondError(http.StatusBadRequest, "invalid json body")
	}

	user, found, err := users.ByEmail(ctx, claims.Email)
	if err != nil {
		log.Printf("lookup user: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	if !found {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}

	now := time.Now()
	if status, message := validateSubscription(user, body, now); status != 0 {
		if status == http.StatusConflict {
			return respondPlanActive(user)
		}
		return respondError(status, message)
	}

	plan := domain.Plans[body.Plan]
	updated, err := users.ActivatePlan(ctx, claims.Email, body.Plan, body.PaymentMethod, now.AddDate(0, 0, plan.Days), now)
	if err != nil {
		if errors.Is(err, domain.ErrPlanActive) {
			// Параллельный запрос успел включить подписку раньше.
			current, _, lookupErr := users.ByEmail(ctx, claims.Email)
			if lookupErr != nil {
				log.Printf("lookup user: %v", lookupErr)
			}
			return respondPlanActive(current)
		}
		log.Printf("activate plan: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}

	trackServer(ctx, req, "subscription_activated", updated, map[string]any{
		"plan":           body.Plan,
		"payment_method": body.PaymentMethod,
	})
	return respondJSON(http.StatusOK, map[string]any{"user": profileOf(updated, now)})
}
