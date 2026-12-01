package handler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"common/auth"
	"common/domain"

	"funcs/internal/repo"

	"github.com/aws/aws-lambda-go/events"
)

type credentials struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	// Lang — язык интерфейса: на нём придёт письмо подтверждения.
	Lang string `json:"lang"`
}

// authResponse — единый ответ входа и регистрации: токен и профиль.
type authResponse struct {
	Token string         `json:"token"`
	User  domain.Profile `json:"user"`
}

// Register создаёт учётную запись по почте и паролю и шлёт письмо подтверждения.
func Register(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if !authReady() {
		return respondError(http.StatusServiceUnavailable, "auth is not configured")
	}

	var body credentials
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return respondError(http.StatusBadRequest, "invalid json body")
	}

	name := domain.NormalizeName(body.Name)
	email := domain.NormalizeEmail(body.Email)
	if err := domain.ValidateName(name); err != nil {
		return respondError(http.StatusUnprocessableEntity, "invalid name")
	}
	if err := domain.ValidateEmail(email); err != nil {
		return respondError(http.StatusUnprocessableEntity, "invalid email")
	}
	if err := domain.ValidatePassword(body.Password); err != nil {
		return respondError(http.StatusUnprocessableEntity, "password is too short")
	}

	hash, err := auth.HashPassword(body.Password)
	if err != nil {
		log.Printf("hash password: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}

	id, err := newUserID()
	if err != nil {
		log.Printf("generate user id: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}

	user := domain.User{
		ID:           id,
		Email:        email,
		Name:         name,
		PasswordHash: hash,
		CreatedAt:    time.Now().Unix(),
		Credits:      domain.SignupCredits,
		Lang:         domain.NormalizeLang(body.Lang),
	}
	if err := users.Create(ctx, user); err != nil {
		if errors.Is(err, repo.ErrEmailTaken) {
			return respondError(http.StatusConflict, "email already registered")
		}
		log.Printf("create user: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}

	trackServer(ctx, req, "register_done", user, nil)
	user = sendVerifyEmail(ctx, req, user, domain.VerifyOnRegister, body.Lang)
	return respondWithToken(http.StatusCreated, user)
}

// Login проверяет пару почта+пароль и выдаёт токен.
func Login(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if !authReady() {
		return respondError(http.StatusServiceUnavailable, "auth is not configured")
	}

	var body credentials
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return respondError(http.StatusBadRequest, "invalid json body")
	}

	user, found, err := users.ByEmail(ctx, domain.NormalizeEmail(body.Email))
	if err != nil {
		log.Printf("lookup user: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	// Один и тот же ответ на незнакомый адрес и на неверный пароль:
	// иначе форма превращается в проверку, кто зарегистрирован.
	if !found {
		return respondError(http.StatusUnauthorized, "invalid email or password")
	}
	if err := auth.VerifyPassword(user.PasswordHash, body.Password); err != nil {
		return respondError(http.StatusUnauthorized, "invalid email or password")
	}

	trackServer(ctx, req, "login_done", user, nil)
	user = sendVerifyEmail(ctx, req, user, domain.VerifyOnLogin, body.Lang)
	return respondWithToken(http.StatusOK, user)
}

// Me возвращает профиль владельца токена.
func Me(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if !authReady() {
		return respondError(http.StatusServiceUnavailable, "auth is not configured")
	}

	claims, ok := claimsFromRequest(req)
	if !ok {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}

	user, found, err := users.ByEmail(ctx, claims.Email)
	if err != nil {
		log.Printf("lookup user: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	if !found {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}

	// Не подтвердил и письма давно не было — напоминаем раз в сутки.
	user = sendVerifyEmail(ctx, req, user, domain.VerifyOnVisit, req.QueryStringParameters["lang"])
	return respondJSON(http.StatusOK, map[string]any{"user": profileOf(user, time.Now())})
}

// profileUpdate — правка профиля: любое поле можно прислать отдельно.
type profileUpdate struct {
	Name        *string `json:"name"`
	BoardHidden *bool   `json:"board_hidden"`
}

// UpdateMe меняет имя и видимость в рейтинге. Почта — ключ записи, её не правим.
func UpdateMe(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	if !authReady() {
		return respondError(http.StatusServiceUnavailable, "auth is not configured")
	}

	claims, ok := claimsFromRequest(req)
	if !ok {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}

	var body profileUpdate
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return respondError(http.StatusBadRequest, "invalid json body")
	}
	if body.Name == nil && body.BoardHidden == nil {
		return respondError(http.StatusUnprocessableEntity, "nothing to update")
	}
	name := ""
	if body.Name != nil {
		name = domain.NormalizeName(*body.Name)
		if err := domain.ValidateProfileName(name); err != nil {
			return respondError(http.StatusUnprocessableEntity, err.Error())
		}
	}

	var (
		user  domain.User
		found bool
		err   error
	)
	if body.Name != nil {
		user, found, err = users.SetName(ctx, claims.Email, name)
	}
	if err == nil && body.BoardHidden != nil && (body.Name == nil || found) {
		user, found, err = users.SetBoardHidden(ctx, claims.Email, *body.BoardHidden)
	}
	if err != nil {
		log.Printf("update profile: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	if !found {
		return respondError(http.StatusUnauthorized, "invalid or expired token")
	}

	if body.BoardHidden != nil {
		trackServer(ctx, req, "board_visibility", user, map[string]any{"hidden": *body.BoardHidden})
	}
	if body.Name != nil {
		trackServer(ctx, req, "profile_update", user, nil)
	}
	return respondJSON(http.StatusOK, map[string]any{"user": profileOf(user, time.Now())})
}

// claimsFromRequest разбирает токен из заголовка Authorization.
func claimsFromRequest(req events.APIGatewayProxyRequest) (auth.Claims, bool) {
	token := auth.BearerToken(headerValue(req, "Authorization"))
	if token == "" {
		return auth.Claims{}, false
	}
	claims, err := auth.ParseToken(jwtSecret, token, time.Now())
	if err != nil {
		return auth.Claims{}, false
	}
	return claims, true
}

// headerValue ищет заголовок без учёта регистра: API Gateway отдаёт их как есть.
func headerValue(req events.APIGatewayProxyRequest, name string) string {
	for key, value := range req.Headers {
		if strings.EqualFold(key, name) {
			return value
		}
	}
	return ""
}

func respondWithToken(status int, user domain.User) (events.APIGatewayProxyResponse, error) {
	now := time.Now()
	token, err := auth.IssueToken(jwtSecret, auth.Claims{
		Sub:   user.ID,
		Email: user.Email,
		Name:  user.Name,
	}, now, tokenTTL)
	if err != nil {
		log.Printf("issue token: %v", err)
		return respondError(http.StatusInternalServerError, "internal server error")
	}
	return respondJSON(status, authResponse{Token: token, User: profileOf(user, now)})
}

func newUserID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
