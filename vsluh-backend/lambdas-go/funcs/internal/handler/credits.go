package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"common/domain"

	"funcs/internal/repo"

	"github.com/aws/aws-lambda-go/events"
)

// balance — остатки пользователя в ответах списания и разбора.
type balance struct {
	Credits      int `json:"credits"`
	DailyLeft    int `json:"daily_left"`
	AnalysesLeft int `json:"analyses_left"`
}

func balanceOf(user domain.User, now time.Time) balance {
	return balance{
		Credits:      user.Credits,
		DailyLeft:    user.DailyLeft(now),
		AnalysesLeft: user.AnalysesLeft(now),
	}
}

// SpendCredit списывает один разбор: сначала из суточного лимита, затем из бонусных кредитов.
// Разбор доступен только своему владельцу, поэтому гостям здесь делать нечего.
func SpendCredit(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if !authReady() {
		return respondError(http.StatusServiceUnavailable, "auth is not configured")
	}

	claims, ok := claimsFromRequest(req)
	if !ok {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}

	if allowed, err := requireVerifiedEmail(ctx, claims.Email); err != nil {
		log.Printf("check verified email: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	} else if !allowed {
		return respondVerifyBlocked()
	}

	now := time.Now()
	spent, err := users.Spend(ctx, claims.Email, now)
	if err != nil {
		if errors.Is(err, repo.ErrNoCredits) {
			// 402: на сегодня разборы кончились и бонусных нет. Фронт на этот ответ
			// показывает предложение подписки и не запускает разбор.
			return respondError(http.StatusPaymentRequired, "not enough credits")
		}
		log.Printf("spend credit: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}

	return respondJSON(http.StatusOK, balanceOf(spent.User, now))
}
