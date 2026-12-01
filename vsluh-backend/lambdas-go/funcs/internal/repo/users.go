// Package repo — доступ к DynamoDB. Слой знает про таблицы, но не про HTTP.
package repo

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"common/domain"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// ErrEmailTaken — адрес уже зарегистрирован.
var ErrEmailTaken = errors.New("email already registered")

// ErrNoCredits — на балансе нечего списывать.
var ErrNoCredits = errors.New("not enough credits")

// Users хранит учётные записи: ключ таблицы — нормализованный email.
type Users struct {
	db    *dynamodb.Client
	table string
}

func NewUsers(db *dynamodb.Client, table string) *Users {
	return &Users{db: db, table: table}
}

// Create сохраняет пользователя. Уникальность адреса держит условие на ключе,
// а не предварительная проверка: между чтением и записью возможна гонка.
func (r *Users) Create(ctx context.Context, user domain.User) error {
	item, err := attributevalue.MarshalMap(user)
	if err != nil {
		return fmt.Errorf("marshal user: %w", err)
	}

	_, err = r.db.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.table),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(email)"),
	})
	if err != nil {
		var conflict *types.ConditionalCheckFailedException
		if errors.As(err, &conflict) {
			return ErrEmailTaken
		}
		return fmt.Errorf("put user: %w", err)
	}
	return nil
}

// ByEmail возвращает пользователя по нормализованному адресу.
// Второе значение — найден ли он.
func (r *Users) ByEmail(ctx context.Context, email string) (domain.User, bool, error) {
	out, err := r.db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.table),
		Key:       map[string]types.AttributeValue{"email": &types.AttributeValueMemberS{Value: email}},
	})
	if err != nil {
		return domain.User{}, false, fmt.Errorf("get user: %w", err)
	}
	if len(out.Item) == 0 {
		return domain.User{}, false, nil
	}

	var user domain.User
	if err := attributevalue.UnmarshalMap(out.Item, &user); err != nil {
		return domain.User{}, false, fmt.Errorf("unmarshal user: %w", err)
	}
	return user, true, nil
}

// SpendResult — итог списания: откуда списали, за какие сутки и запись после него.
type SpendResult struct {
	Source domain.SpendSource
	Day    string
	User   domain.User
}

// Spend списывает один разбор: сначала из суточного лимита, затем из бонусных
// кредитов. Каждая попытка — условная запись: два параллельных разбора не уведут
// ни лимит, ни баланс за границу. Лимит зависит от подписки, поэтому запись
// сначала читается — смена тарифа между чтением и списанием на практике не встречается.
func (r *Users) Spend(ctx context.Context, email string, now time.Time) (SpendResult, error) {
	user, found, err := r.ByEmail(ctx, email)
	if err != nil {
		return SpendResult{}, err
	}
	if !found {
		return SpendResult{}, ErrNoCredits
	}

	today := domain.QuotaDay(now)
	if user.NextSpendSource(now) == domain.SpendDaily {
		limit := user.DailyLimit(now)
		if user.QuotaDay != today {
			// Новые сутки: счётчик начинается заново. Если параллельный запрос
			// успел его обнулить, условие не пройдёт и сработает инкремент ниже.
			updated, ok, err := r.update(ctx, email,
				"SET quota_day = :today, quota_used = :one",
				"attribute_exists(email) AND (attribute_not_exists(quota_day) OR quota_day <> :today)",
				map[string]types.AttributeValue{
					":today": &types.AttributeValueMemberS{Value: today},
					":one":   &types.AttributeValueMemberN{Value: "1"},
				})
			if err != nil {
				return SpendResult{}, fmt.Errorf("reset quota: %w", err)
			}
			if ok {
				return SpendResult{Source: domain.SpendDaily, Day: today, User: updated}, nil
			}
		}

		updated, ok, err := r.update(ctx, email,
			"SET quota_used = quota_used + :one",
			"attribute_exists(email) AND quota_day = :today AND quota_used < :limit",
			map[string]types.AttributeValue{
				":today": &types.AttributeValueMemberS{Value: today},
				":one":   &types.AttributeValueMemberN{Value: "1"},
				":limit": &types.AttributeValueMemberN{Value: strconv.Itoa(limit)},
			})
		if err != nil {
			return SpendResult{}, fmt.Errorf("spend quota: %w", err)
		}
		if ok {
			return SpendResult{Source: domain.SpendDaily, Day: today, User: updated}, nil
		}
	}

	updated, ok, err := r.update(ctx, email,
		"SET credits = credits - :one",
		"attribute_exists(email) AND credits >= :one",
		map[string]types.AttributeValue{":one": &types.AttributeValueMemberN{Value: "1"}})
	if err != nil {
		return SpendResult{}, fmt.Errorf("spend credit: %w", err)
	}
	if !ok {
		return SpendResult{}, ErrNoCredits
	}
	return SpendResult{Source: domain.SpendCredits, Day: today, User: updated}, nil
}

// Refund возвращает разбор туда, откуда его списали, когда разбор не состоялся.
// Суточный лимит возвращается только в те же сутки: после полуночи он и так обнулился.
func (r *Users) Refund(ctx context.Context, email string, spent SpendResult) (domain.User, error) {
	switch spent.Source {
	case domain.SpendDaily:
		updated, ok, err := r.update(ctx, email,
			"SET quota_used = quota_used - :one",
			"attribute_exists(email) AND quota_day = :day AND quota_used >= :one",
			map[string]types.AttributeValue{
				":day": &types.AttributeValueMemberS{Value: spent.Day},
				":one": &types.AttributeValueMemberN{Value: "1"},
			})
		if err != nil {
			return domain.User{}, fmt.Errorf("refund quota: %w", err)
		}
		if !ok {
			user, _, err := r.ByEmail(ctx, email)
			return user, err
		}
		return updated, nil
	case domain.SpendCredits:
		updated, _, err := r.update(ctx, email,
			"SET credits = credits + :one",
			"attribute_exists(email)",
			map[string]types.AttributeValue{":one": &types.AttributeValueMemberN{Value: "1"}})
		if err != nil {
			return domain.User{}, fmt.Errorf("refund credit: %w", err)
		}
		return updated, nil
	default:
		return spent.User, nil
	}
}

// ActivatePlan включает подписку. Условие на сроке не даёт включить её второй раз,
// пока действует текущая: строки RFC3339 в UTC сравниваются как время.
func (r *Users) ActivatePlan(ctx context.Context, email, planID, method string, until, now time.Time) (domain.User, error) {
	updated, ok, err := r.update(ctx, email,
		"SET #plan = :plan, plan_until = :until, plan_payment = :method",
		"attribute_exists(email) AND (attribute_not_exists(plan_until) OR plan_until <= :now)",
		map[string]types.AttributeValue{
			":plan":   &types.AttributeValueMemberS{Value: planID},
			":until":  &types.AttributeValueMemberS{Value: domain.FormatPlanUntil(until)},
			":method": &types.AttributeValueMemberS{Value: method},
			":now":    &types.AttributeValueMemberS{Value: domain.FormatPlanUntil(now)},
		})
	if err != nil {
		return domain.User{}, fmt.Errorf("activate plan: %w", err)
	}
	if !ok {
		return domain.User{}, domain.ErrPlanActive
	}
	return updated, nil
}

// SetName меняет отображаемое имя.
func (r *Users) SetName(ctx context.Context, email, name string) (domain.User, bool, error) {
	updated, ok, err := r.update(ctx, email, "SET #name = :name", "attribute_exists(email)",
		map[string]types.AttributeValue{":name": &types.AttributeValueMemberS{Value: name}})
	if err != nil {
		return domain.User{}, false, fmt.Errorf("set name: %w", err)
	}
	return updated, ok, nil
}

// SetBoardHidden прячет участника из публичного рейтинга или возвращает обратно.
func (r *Users) SetBoardHidden(ctx context.Context, email string, hidden bool) (domain.User, bool, error) {
	updated, ok, err := r.update(ctx, email, "SET board_hidden = :hidden", "attribute_exists(email)",
		map[string]types.AttributeValue{":hidden": &types.AttributeValueMemberBOOL{Value: hidden}})
	if err != nil {
		return domain.User{}, false, fmt.Errorf("set board hidden: %w", err)
	}
	return updated, ok, nil
}

// ClaimVerifySend отмечает отправку письма подтверждения, если прошлое ушло
// не позже cutoff и адрес ещё не подтверждён. Отметка ставится до отправки:
// параллельные запросы не пошлют два письма. ok=false — слать не нужно.
func (r *Users) ClaimVerifySend(ctx context.Context, email, lang string, now, cutoff time.Time) (domain.User, bool, error) {
	expr := "SET verify_sent_at = :now"
	values := map[string]types.AttributeValue{
		":now":    &types.AttributeValueMemberN{Value: strconv.FormatInt(now.Unix(), 10)},
		":cutoff": &types.AttributeValueMemberN{Value: strconv.FormatInt(cutoff.Unix(), 10)},
		":true":   &types.AttributeValueMemberBOOL{Value: true},
	}
	if lang != "" {
		expr += ", lang = :lang"
		values[":lang"] = &types.AttributeValueMemberS{Value: lang}
	}
	cond := "attribute_exists(email) AND (attribute_not_exists(email_verified) OR email_verified <> :true)" +
		" AND (attribute_not_exists(verify_sent_at) OR verify_sent_at <= :cutoff)"
	updated, ok, err := r.update(ctx, email, expr, cond, values)
	if err != nil {
		return domain.User{}, false, fmt.Errorf("claim verify send: %w", err)
	}
	return updated, ok, nil
}

// MarkVerifyAsked запоминает первое доставленное в SES письмо: от него идёт срок.
func (r *Users) MarkVerifyAsked(ctx context.Context, email string, now time.Time) (domain.User, error) {
	updated, _, err := r.update(ctx, email, "SET verify_asked_at = if_not_exists(verify_asked_at, :now)", "attribute_exists(email)",
		map[string]types.AttributeValue{":now": &types.AttributeValueMemberN{Value: strconv.FormatInt(now.Unix(), 10)}})
	if err != nil {
		return domain.User{}, fmt.Errorf("mark verify asked: %w", err)
	}
	return updated, nil
}

// MarkVerified подтверждает адрес. Условие на user_id: ссылка, выданная
// удалённому и заново созданному аккаунту с той же почтой, не сработает.
func (r *Users) MarkVerified(ctx context.Context, email, userID string) (domain.User, bool, error) {
	updated, ok, err := r.update(ctx, email, "SET email_verified = :true", "user_id = :id",
		map[string]types.AttributeValue{
			":true": &types.AttributeValueMemberBOOL{Value: true},
			":id":   &types.AttributeValueMemberS{Value: userID},
		})
	if err != nil {
		return domain.User{}, false, fmt.Errorf("mark verified: %w", err)
	}
	return updated, ok, nil
}

// update выполняет условную запись и возвращает запись целиком после неё.
// ok=false — условие не выполнилось, это не ошибка.
func (r *Users) update(ctx context.Context, email, expr, cond string, values map[string]types.AttributeValue) (domain.User, bool, error) {
	input := &dynamodb.UpdateItemInput{
		TableName:                 aws.String(r.table),
		Key:                       map[string]types.AttributeValue{"email": &types.AttributeValueMemberS{Value: email}},
		UpdateExpression:          aws.String(expr),
		ConditionExpression:       aws.String(cond),
		ExpressionAttributeValues: values,
		ReturnValues:              types.ReturnValueAllNew,
	}
	// plan и name — зарезервированные слова DynamoDB, обращаемся через подстановку.
	for _, attr := range []string{"plan", "name"} {
		if strings.Contains(expr, "#"+attr) {
			if input.ExpressionAttributeNames == nil {
				input.ExpressionAttributeNames = map[string]string{}
			}
			input.ExpressionAttributeNames["#"+attr] = attr
		}
	}
	out, err := r.db.UpdateItem(ctx, input)
	if err != nil {
		var conflict *types.ConditionalCheckFailedException
		if errors.As(err, &conflict) {
			return domain.User{}, false, nil
		}
		return domain.User{}, false, err
	}

	var user domain.User
	if err := attributevalue.UnmarshalMap(out.Attributes, &user); err != nil {
		return domain.User{}, false, fmt.Errorf("unmarshal user: %w", err)
	}
	return user, true, nil
}

// CountAttempt прибавляет попытку в счётчики рейтинга. Суточный счётчик
// начинается заново в новые сутки (UTC) — так же, как лимит разборов.
func (r *Users) CountAttempt(ctx context.Context, email string, now time.Time) error {
	today := domain.QuotaDay(now)
	values := map[string]types.AttributeValue{
		":today": &types.AttributeValueMemberS{Value: today},
		":one":   &types.AttributeValueMemberN{Value: "1"},
	}
	_, ok, err := r.update(ctx, email,
		"ADD attempts_total :one, attempts_today :one",
		"attribute_exists(email) AND attempts_day = :today", values)
	if err != nil {
		return fmt.Errorf("count attempt: %w", err)
	}
	if ok {
		return nil
	}
	_, _, err = r.update(ctx, email,
		"SET attempts_day = :today, attempts_today = :one ADD attempts_total :one",
		"attribute_exists(email) AND (attribute_not_exists(attempts_day) OR attempts_day <> :today)", values)
	if err != nil {
		return fmt.Errorf("reset attempts: %w", err)
	}
	return nil
}

// SpendExercise списывает бесплатную онлайн-попытку упражнения из суточного
// лимита. false — лимит на сегодня исчерпан.
func (r *Users) SpendExercise(ctx context.Context, email string, limit int, now time.Time) (bool, error) {
	values := map[string]types.AttributeValue{
		":today": &types.AttributeValueMemberS{Value: domain.QuotaDay(now)},
		":one":   &types.AttributeValueMemberN{Value: "1"},
		":limit": &types.AttributeValueMemberN{Value: strconv.Itoa(limit)},
	}
	_, ok, err := r.update(ctx, email,
		"SET exercise_used = exercise_used + :one",
		"attribute_exists(email) AND exercise_day = :today AND exercise_used < :limit", values)
	if err != nil || ok {
		return ok, err
	}
	delete(values, ":limit")
	_, ok, err = r.update(ctx, email,
		"SET exercise_day = :today, exercise_used = :one",
		"attribute_exists(email) AND (attribute_not_exists(exercise_day) OR exercise_day <> :today)", values)
	return ok, err
}

// RefundExercise возвращает попытку, если её не удалось разобрать.
func (r *Users) RefundExercise(ctx context.Context, email string, now time.Time) error {
	_, _, err := r.update(ctx, email,
		"SET exercise_used = exercise_used - :one",
		"attribute_exists(email) AND exercise_day = :today AND exercise_used > :zero",
		map[string]types.AttributeValue{
			":today": &types.AttributeValueMemberS{Value: domain.QuotaDay(now)},
			":one":   &types.AttributeValueMemberN{Value: "1"},
			":zero":  &types.AttributeValueMemberN{Value: "0"},
		})
	return err
}

// Board читает всех участников для рейтинга: только нужные поля, без хешей
// паролей и подписок. Пользователей немного — полный скан дешевле индекса.
func (r *Users) Board(ctx context.Context) ([]domain.BoardUser, error) {
	input := &dynamodb.ScanInput{
		TableName:                aws.String(r.table),
		ProjectionExpression:     aws.String("email, #name, created_at, attempts_total, attempts_day, attempts_today, board_hidden"),
		ExpressionAttributeNames: map[string]string{"#name": "name"},
	}
	var out []domain.BoardUser
	for {
		page, err := r.db.Scan(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("scan users: %w", err)
		}
		var items []domain.BoardUser
		if err := attributevalue.UnmarshalListOfMaps(page.Items, &items); err != nil {
			return nil, fmt.Errorf("unmarshal board: %w", err)
		}
		out = append(out, items...)
		if len(page.LastEvaluatedKey) == 0 {
			return out, nil
		}
		input.ExclusiveStartKey = page.LastEvaluatedKey
	}
}
