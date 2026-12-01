package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"common/auth"
	"common/domain"
	"common/mail"

	"github.com/aws/aws-lambda-go/events"
)

// sendTimeout — SES отвечает за десятки миллисекунд; дольше ждать не даём,
// чтобы письмо никогда не задерживало вход.
const sendTimeout = 3 * time.Second

// mailReady сообщает, уходят ли письма. Без отправителя баннер не показываем.
func mailReady() bool {
	return mails.Ready() && siteURL != ""
}

// profileOf — профиль для ответа API с флагами подтверждения почты. Баннер — только
// после письма, принятого SES: в песочнице SES чужие адреса отбивает, и просить
// подтвердить то, что не дошло, нельзя.
func profileOf(u domain.User, now time.Time) domain.Profile {
	p := u.Profile(now)
	p.ConfirmEmail = mailReady() && !u.EmailVerified && u.VerifyAskedAt != 0
	if p.ConfirmEmail && verifyRequired {
		p.VerifyDeadline = u.VerifyDeadline()
	}
	return p
}

// verifyBlocked — разбор закрыт: срок на подтверждение вышел.
func verifyBlocked(u domain.User, now time.Time) bool {
	return verifyRequired && mailReady() && u.VerifyOverdue(now)
}

// respondVerifyBlocked — 403 с понятным фронту кодом ошибки.
func respondVerifyBlocked() (events.APIGatewayProxyResponse, error) {
	return respondError(http.StatusForbidden, "email not confirmed")
}

// requireVerifiedEmail читает запись и закрывает разбор просроченным аккаунтам.
// Без включённого требования лишнего чтения нет.
func requireVerifiedEmail(ctx context.Context, email string) (bool, error) {
	if !verifyRequired || !mailReady() {
		return true, nil
	}
	user, found, err := users.ByEmail(ctx, email)
	if err != nil || !found {
		return found, err
	}
	return !verifyBlocked(user, time.Now()), nil
}

// sendVerifyEmail шлёт письмо со ссылкой подтверждения, если пора, и возвращает
// запись после отметки. Любая ошибка только пишется в лог: вход важнее письма.
func sendVerifyEmail(ctx context.Context, req events.APIGatewayProxyRequest, user domain.User, reason domain.VerifyReason, lang string) domain.User {
	now := time.Now()
	if !mailReady() || !user.ShouldSendVerify(now, reason) {
		return user
	}
	cutoff := now
	switch reason {
	case domain.VerifyOnLogin:
		cutoff = now.Add(-domain.VerifyResendGap)
	case domain.VerifyOnVisit:
		cutoff = now.Add(-domain.VerifyReminderGap)
	}
	lang = domain.NormalizeLang(lang)
	claimed, ok, err := users.ClaimVerifySend(ctx, user.Email, lang, now, cutoff)
	if err != nil {
		log.Printf("verify email: %v", err)
		return user
	}
	if !ok {
		return user
	}
	user = claimed
	if lang == "" {
		lang = user.Lang
	}

	token, err := auth.IssueToken(jwtSecret, auth.Claims{
		Sub:     user.ID,
		Email:   user.Email,
		Purpose: auth.PurposeVerify,
	}, now, domain.VerifyLinkTTL)
	if err != nil {
		log.Printf("verify email: issue token: %v", err)
		return user
	}
	msg := mail.VerifyEmail(lang, user.Name, mail.ConfirmLink(siteURL, lang, token))

	sendCtx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	if err := mails.Send(sendCtx, user.Email, msg); err != nil {
		log.Printf("verify email: %v", err)
		trackServer(ctx, req, "verify_email_failed", user, map[string]any{"reason": string(reason)})
		return user
	}
	if asked, err := users.MarkVerifyAsked(ctx, user.Email, now); err != nil {
		log.Printf("verify email: %v", err)
	} else {
		user = asked
	}
	trackServer(ctx, req, "verify_email_sent", user, map[string]any{"reason": string(reason), "lang": lang})
	return user
}

type verifyBody struct {
	Token string `json:"token"`
}

// VerifyEmail подтверждает адрес по ссылке из письма. Сессия не нужна:
// письмо часто открывают в другом браузере. Повторное открытие — тоже успех.
func VerifyEmail(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if !authReady() {
		return respondError(http.StatusServiceUnavailable, "auth is not configured")
	}
	var body verifyBody
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return respondError(http.StatusBadRequest, "invalid json body")
	}
	claims, err := auth.ParseVerifyToken(jwtSecret, body.Token, time.Now())
	if err != nil {
		if err == auth.ErrTokenExpired {
			return respondError(http.StatusGone, "link expired")
		}
		return respondError(http.StatusUnprocessableEntity, "invalid link")
	}

	user, found, err := users.MarkVerified(ctx, claims.Email, claims.Sub)
	if err != nil {
		log.Printf("verify email: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	if !found {
		return respondError(http.StatusUnprocessableEntity, "invalid link")
	}
	trackServer(ctx, req, "email_verified", user, nil)
	return respondJSON(http.StatusOK, map[string]any{"verified": true, "email": user.Email})
}

type resendBody struct {
	Lang string `json:"lang"`
}

// ResendVerifyEmail — «отправить письмо ещё раз», не чаще VerifyResendGap.
func ResendVerifyEmail(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if !authReady() {
		return respondError(http.StatusServiceUnavailable, "auth is not configured")
	}
	claims, ok := claimsFromRequest(req)
	if !ok {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}
	if !mailReady() {
		return respondError(http.StatusServiceUnavailable, "email is not configured")
	}
	var body resendBody
	_ = json.Unmarshal([]byte(req.Body), &body)

	user, found, err := users.ByEmail(ctx, claims.Email)
	if err != nil {
		log.Printf("lookup user: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	if !found {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}
	if user.EmailVerified {
		return respondJSON(http.StatusOK, map[string]any{"sent": false, "user": profileOf(user, time.Now())})
	}
	if !user.ShouldSendVerify(time.Now(), domain.VerifyOnLogin) {
		return respondError(http.StatusTooManyRequests, "email sent recently")
	}
	before := user.VerifySentAt
	user = sendVerifyEmail(ctx, req, user, domain.VerifyOnLogin, body.Lang)
	return respondJSON(http.StatusOK, map[string]any{"sent": user.VerifySentAt != before, "user": profileOf(user, time.Now())})
}
