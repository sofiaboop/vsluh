package repo

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"common/domain"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// Ключи таблицы отзывов. Таблица одна, записи трёх видов:
// лента (pk=feed, sk=время#id), замок «один отзыв на разбор» и общий счётчик.
const (
	reviewFeedPK  = "feed"
	reviewStatsPK = "stats"
	reviewStatsSK = "all"
	reviewGuardSK = "guard"
)

// Reviews хранит публичные отзывы после разбора.
type Reviews struct {
	db    *dynamodb.Client
	table string
}

func NewReviews(db *dynamodb.Client, table string) *Reviews {
	return &Reviews{db: db, table: table}
}

type reviewItem struct {
	PK string `dynamodbav:"pk"`
	SK string `dynamodbav:"sk"`
	domain.Review
}

func reviewGuardPK(email, checkID string) string {
	return "check#" + email + "#" + checkID
}

func starsAttr(stars int) string {
	return "stars_" + strconv.Itoa(stars)
}

// Create публикует отзыв, ставит замок на разбор и прибавляет счётчик —
// одной транзакцией. Повтор на тот же разбор даёт domain.ErrReviewAlreadyExists.
func (r *Reviews) Create(ctx context.Context, review domain.Review) error {
	item, err := attributevalue.MarshalMap(reviewItem{
		PK:     reviewFeedPK,
		SK:     SortKey(review.CreatedAt, review.ID),
		Review: review,
	})
	if err != nil {
		return fmt.Errorf("marshal review: %w", err)
	}

	_, err = r.db.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
		TransactItems: []types.TransactWriteItem{
			{Put: &types.Put{
				TableName: aws.String(r.table),
				Item: map[string]types.AttributeValue{
					"pk":        &types.AttributeValueMemberS{Value: reviewGuardPK(review.Email, review.CheckID)},
					"sk":        &types.AttributeValueMemberS{Value: reviewGuardSK},
					"review_id": &types.AttributeValueMemberS{Value: review.ID},
				},
				ConditionExpression: aws.String("attribute_not_exists(pk)"),
			}},
			{Put: &types.Put{TableName: aws.String(r.table), Item: item}},
			{Update: &types.Update{
				TableName: aws.String(r.table),
				Key: map[string]types.AttributeValue{
					"pk": &types.AttributeValueMemberS{Value: reviewStatsPK},
					"sk": &types.AttributeValueMemberS{Value: reviewStatsSK},
				},
				UpdateExpression:          aws.String("ADD #n :one"),
				ExpressionAttributeNames:  map[string]string{"#n": starsAttr(review.Stars)},
				ExpressionAttributeValues: map[string]types.AttributeValue{":one": &types.AttributeValueMemberN{Value: "1"}},
			}},
		},
	})
	var canceled *types.TransactionCanceledException
	if errors.As(err, &canceled) && len(canceled.CancellationReasons) > 0 &&
		aws.ToString(canceled.CancellationReasons[0].Code) == "ConditionalCheckFailed" {
		return domain.ErrReviewAlreadyExists
	}
	if err != nil {
		return fmt.Errorf("create review: %w", err)
	}
	return nil
}

// Exists сообщает, оставлен ли уже отзыв на этот разбор.
func (r *Reviews) Exists(ctx context.Context, email, checkID string) (bool, error) {
	out, err := r.db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.table),
		Key: map[string]types.AttributeValue{
			"pk": &types.AttributeValueMemberS{Value: reviewGuardPK(email, checkID)},
			"sk": &types.AttributeValueMemberS{Value: reviewGuardSK},
		},
		ProjectionExpression: aws.String("pk"),
	})
	if err != nil {
		return false, fmt.Errorf("get review guard: %w", err)
	}
	return len(out.Item) > 0, nil
}

// List отдаёт ленту от новых к старым. cursor — sk последнего показанного отзыва.
func (r *Reviews) List(ctx context.Context, limit int32, cursor string) ([]domain.Review, string, error) {
	input := &dynamodb.QueryInput{
		TableName:              aws.String(r.table),
		KeyConditionExpression: aws.String("pk = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: reviewFeedPK},
		},
		ScanIndexForward: aws.Bool(false),
		Limit:            aws.Int32(limit),
	}
	if cursor != "" {
		input.ExclusiveStartKey = map[string]types.AttributeValue{
			"pk": &types.AttributeValueMemberS{Value: reviewFeedPK},
			"sk": &types.AttributeValueMemberS{Value: cursor},
		}
	}

	out, err := r.db.Query(ctx, input)
	if err != nil {
		return nil, "", fmt.Errorf("query reviews: %w", err)
	}
	reviews := make([]domain.Review, 0, len(out.Items))
	if err := attributevalue.UnmarshalListOfMaps(out.Items, &reviews); err != nil {
		return nil, "", fmt.Errorf("unmarshal reviews: %w", err)
	}

	next := ""
	if key, ok := out.LastEvaluatedKey["sk"].(*types.AttributeValueMemberS); ok {
		next = key.Value
	}
	return reviews, next, nil
}

// Stats читает общий счётчик отзывов.
func (r *Reviews) Stats(ctx context.Context) (domain.ReviewStats, error) {
	out, err := r.db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.table),
		Key: map[string]types.AttributeValue{
			"pk": &types.AttributeValueMemberS{Value: reviewStatsPK},
			"sk": &types.AttributeValueMemberS{Value: reviewStatsSK},
		},
	})
	if err != nil {
		return domain.ReviewStats{}, fmt.Errorf("get review stats: %w", err)
	}
	var breakdown [domain.MaxReviewStars + 1]int
	for stars := range breakdown {
		if v, ok := out.Item[starsAttr(stars)].(*types.AttributeValueMemberN); ok {
			n, _ := strconv.Atoi(v.Value)
			breakdown[stars] = n
		}
	}
	return domain.NewReviewStats(breakdown), nil
}

// Delete снимает отзыв с ленты и вычитает его звёзды из счётчика. Замок на разбор
// остаётся: удалённый модератором отзыв нельзя опубликовать заново.
// Отзыва нет — domain.ErrReviewNotFound.
func (r *Reviews) Delete(ctx context.Context, id string, createdAt int64) error {
	key := map[string]types.AttributeValue{
		"pk": &types.AttributeValueMemberS{Value: reviewFeedPK},
		"sk": &types.AttributeValueMemberS{Value: SortKey(createdAt, id)},
	}
	out, err := r.db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName:            aws.String(r.table),
		Key:                  key,
		ProjectionExpression: aws.String("stars"),
	})
	if err != nil {
		return fmt.Errorf("get review: %w", err)
	}
	if len(out.Item) == 0 {
		return domain.ErrReviewNotFound
	}
	var stored struct {
		Stars int `dynamodbav:"stars"`
	}
	if err := attributevalue.UnmarshalMap(out.Item, &stored); err != nil {
		return fmt.Errorf("unmarshal review: %w", err)
	}

	_, err = r.db.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
		TransactItems: []types.TransactWriteItem{
			{Delete: &types.Delete{
				TableName:           aws.String(r.table),
				Key:                 key,
				ConditionExpression: aws.String("attribute_exists(pk)"),
			}},
			{Update: &types.Update{
				TableName: aws.String(r.table),
				Key: map[string]types.AttributeValue{
					"pk": &types.AttributeValueMemberS{Value: reviewStatsPK},
					"sk": &types.AttributeValueMemberS{Value: reviewStatsSK},
				},
				UpdateExpression:          aws.String("ADD #n :minus"),
				ExpressionAttributeNames:  map[string]string{"#n": starsAttr(stored.Stars)},
				ExpressionAttributeValues: map[string]types.AttributeValue{":minus": &types.AttributeValueMemberN{Value: "-1"}},
			}},
		},
	})
	// Два модератора нажали одновременно — второй просто не нашёл отзыв.
	var canceled *types.TransactionCanceledException
	if errors.As(err, &canceled) && len(canceled.CancellationReasons) > 0 &&
		aws.ToString(canceled.CancellationReasons[0].Code) == "ConditionalCheckFailed" {
		return domain.ErrReviewNotFound
	}
	if err != nil {
		return fmt.Errorf("delete review: %w", err)
	}
	return nil
}
