package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"common/domain"

	"github.com/aws/aws-lambda-go/events"
)

// PostSupport принимает обращение из формы «Напиши нам». Вход не нужен;
// обращение ложится в аналитику событием support_message и видно в сводке.
func PostSupport(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if !eventsReady() {
		return respondError(http.StatusServiceUnavailable, "support is not configured")
	}
	if len(req.Body) > maxEventsBody {
		return respondError(http.StatusRequestEntityTooLarge, "payload is too large")
	}

	var body domain.SupportMessage
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return respondError(http.StatusBadRequest, "invalid json body")
	}
	msg := body.Normalize()
	if err := msg.Validate(); err != nil {
		return respondError(http.StatusUnprocessableEntity, err.Error())
	}

	now := time.Now()
	e, err := newEvent("support_message", now.UnixMilli(), metaFromRequest(req), now)
	if err != nil {
		log.Printf("support event: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	e.Path = msg.Path
	// Текст обращения длиннее обычного параметра события: SanitizeProps
	// его бы обрезал, поэтому параметры собираем здесь.
	e.Props = map[string]any{
		"name":     msg.Name,
		"email":    msg.Email,
		"telegram": msg.Telegram,
		"message":  msg.Message,
	}

	if err := analytics.Put(ctx, []domain.Event{e}); err != nil {
		log.Printf("put support event: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	return respondNoContent()
}
