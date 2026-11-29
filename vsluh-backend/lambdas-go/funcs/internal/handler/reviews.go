package handler

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"common/domain"

	"github.com/aws/aws-lambda-go/events"
)

// reviewsPageSize — сколько отзывов отдаём за один запрос ленты.
const reviewsPageSize = 20

// maxReviewBody — с запасом на 1000 символов кириллицы в UTF-8 и JSON-экранирование.
const maxReviewBody = 8 << 10

// PostReview публикует отзыв на свой разбор: звёзды 0–5 и необязательный текст.
// Один разбор — один отзыв, повтор отвечает 409.
func PostReview(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	claims, ok := authorizedClaims(req)
	if !ok {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}
	if !reviewsReady() {
		return respondError(http.StatusServiceUnavailable, "reviews are not configured")
	}
	if len(req.Body) > maxReviewBody {
		return respondError(http.StatusRequestEntityTooLarge, "payload is too large")
	}

	var body domain.ReviewInput
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return respondError(http.StatusBadRequest, "invalid json body")
	}
	in := body.Normalize()
	if err := in.Validate(); err != nil {
		return respondError(http.StatusUnprocessableEntity, err.Error())
	}

	if _, found, err := checks.ByID(ctx, claims.Email, in.CheckID); err != nil {
		log.Printf("review check: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	} else if !found {
		return respondError(http.StatusNotFound, domain.ErrReviewCheckNotFound.Error())
	}

	// Имя берём из профиля, а не из токена: его могли поменять после входа.
	name := claims.Name
	if user, found, err := users.ByEmail(ctx, claims.Email); err != nil {
		log.Printf("review user: %v", err)
	} else if found {
		name = user.Name
	}

	id, err := newCheckID()
	if err != nil {
		log.Printf("review id: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	now := time.Now()
	review := domain.Review{
		ID:        id,
		Name:      domain.ReviewName(name),
		Stars:     *in.Stars,
		Text:      in.Text,
		Locale:    in.Locale,
		CreatedAt: now.UnixMilli(),
		CheckID:   in.CheckID,
		Email:     claims.Email,
	}
	if err := reviews.Create(ctx, review); errors.Is(err, domain.ErrReviewAlreadyExists) {
		return respondError(http.StatusConflict, err.Error())
	} else if err != nil {
		log.Printf("create review: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}

	trackReview(ctx, req, review, now)
	return respondJSON(http.StatusCreated, map[string]any{"review": review})
}

// trackReview кладёт отзыв в аналитику: заказчик видит его в живой сводке.
// Сбой аналитики отзыв не отменяет.
func trackReview(ctx context.Context, req events.APIGatewayProxyRequest, review domain.Review, now time.Time) {
	if !eventsReady() {
		return
	}
	e, err := newEvent("review_created", now.UnixMilli(), metaFromRequest(req), now)
	if err != nil {
		log.Printf("review event: %v", err)
		return
	}
	e.Props = map[string]any{"stars": review.Stars, "with_text": review.Text != ""}
	if err := analytics.Put(ctx, []domain.Event{e}); err != nil {
		log.Printf("put review event: %v", err)
	}
}

// ListReviews — публичная лента отзывов со сводкой. Вход не нужен.
func ListReviews(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if !reviewsReady() {
		return respondError(http.StatusServiceUnavailable, "reviews are not configured")
	}

	items, next, err := reviews.List(ctx, reviewsPageSize, req.QueryStringParameters["cursor"])
	if err != nil {
		log.Printf("list reviews: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	stats, err := reviews.Stats(ctx)
	if err != nil {
		log.Printf("review stats: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	return respondJSON(http.StatusOK, map[string]any{"reviews": items, "next_cursor": next, "stats": stats})
}

// MyReview отвечает, оставлен ли уже отзыв на разбор: форма не показывается повторно.
func MyReview(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	claims, ok := authorizedClaims(req)
	if !ok {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}
	if !reviewsReady() {
		return respondError(http.StatusServiceUnavailable, "reviews are not configured")
	}
	checkID := req.QueryStringParameters["check_id"]
	if err := (domain.ReviewInput{CheckID: checkID, Stars: new(int)}).Normalize().Validate(); err != nil {
		return respondError(http.StatusUnprocessableEntity, err.Error())
	}

	exists, err := reviews.Exists(ctx, claims.Email, checkID)
	if err != nil {
		log.Printf("review exists: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	return respondJSON(http.StatusOK, map[string]any{"reviewed": exists})
}

// reviewIDPattern — id отзыва из newCheckID и запас под будущие форматы.
var reviewIDPattern = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)

// DeleteReview — модерация из дашборда: DELETE /v1/reviews/{id}?key=…&created_at=…
// Вход по ключу аналитики, как у сводки. created_at (мс) из ленты — часть ключа записи.
func DeleteReview(ctx context.Context, req events.APIGatewayProxyRequest, id string) (events.APIGatewayProxyResponse, error) {
	if analyticsKey == "" || !reviewsReady() {
		return respondError(http.StatusServiceUnavailable, "reviews are not configured")
	}
	if subtle.ConstantTimeCompare([]byte(req.QueryStringParameters["key"]), []byte(analyticsKey)) != 1 {
		return respondError(http.StatusUnauthorized, "invalid key")
	}
	if !reviewIDPattern.MatchString(id) {
		return respondError(http.StatusBadRequest, "invalid review id")
	}
	createdAt, err := strconv.ParseInt(req.QueryStringParameters["created_at"], 10, 64)
	if err != nil || createdAt <= 0 {
		return respondError(http.StatusBadRequest, "invalid created_at")
	}

	if err := reviews.Delete(ctx, id, createdAt); errors.Is(err, domain.ErrReviewNotFound) {
		return respondError(http.StatusNotFound, err.Error())
	} else if err != nil {
		log.Printf("delete review: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	return respondJSON(http.StatusOK, map[string]any{"deleted": id})
}
