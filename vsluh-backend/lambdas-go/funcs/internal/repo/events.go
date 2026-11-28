package repo

import (
	"context"
	"fmt"
	"time"

	"common/domain"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// batchWriteLimit — больше 25 запросов в одном BatchWriteItem DynamoDB не принимает.
const batchWriteLimit = 25

// batchWriteAttempts — сколько раз дописываем то, что DynamoDB вернула необработанным.
const batchWriteAttempts = 5

// Events хранит продуктовую аналитику: партиция — сутки по UTC, сортировка — время.
type Events struct {
	db    *dynamodb.Client
	table string
}

func NewEvents(db *dynamodb.Client, table string) *Events {
	return &Events{db: db, table: table}
}

// Put записывает события пачками по 25, необработанное дописывает с паузой.
func (r *Events) Put(ctx context.Context, items []domain.Event) error {
	for start := 0; start < len(items); start += batchWriteLimit {
		end := min(start+batchWriteLimit, len(items))
		requests := make([]types.WriteRequest, 0, end-start)
		for _, e := range items[start:end] {
			item, err := attributevalue.MarshalMap(e)
			if err != nil {
				return fmt.Errorf("marshal event: %w", err)
			}
			requests = append(requests, types.WriteRequest{PutRequest: &types.PutRequest{Item: item}})
		}

		pending := map[string][]types.WriteRequest{r.table: requests}
		for attempt := 0; len(pending[r.table]) > 0; attempt++ {
			if attempt == batchWriteAttempts {
				return fmt.Errorf("batch write events: %d items left unprocessed", len(pending[r.table]))
			}
			if attempt > 0 {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(time.Duration(50<<attempt) * time.Millisecond):
				}
			}
			out, err := r.db.BatchWriteItem(ctx, &dynamodb.BatchWriteItemInput{RequestItems: pending})
			if err != nil {
				return fmt.Errorf("batch write events: %w", err)
			}
			pending = out.UnprocessedItems
		}
	}
	return nil
}

// Day достаёт все события одних суток.
func (r *Events) Day(ctx context.Context, day string) ([]domain.Event, error) {
	paginator := dynamodb.NewQueryPaginator(r.db, &dynamodb.QueryInput{
		TableName:                aws.String(r.table),
		KeyConditionExpression:   aws.String("#day = :day"),
		ExpressionAttributeNames: map[string]string{"#day": "day"},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":day": &types.AttributeValueMemberS{Value: day},
		},
	})

	var items []domain.Event
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("query events: %w", err)
		}
		var batch []domain.Event
		if err := attributevalue.UnmarshalListOfMaps(page.Items, &batch); err != nil {
			return nil, fmt.Errorf("unmarshal events: %w", err)
		}
		items = append(items, batch...)
	}
	return items, nil
}
