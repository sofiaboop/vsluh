package repo

import (
	"context"
	"fmt"
	"strconv"

	"common/domain"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// Segments хранит расшифровки кусков записи, пока идёт ответ. Ключ — почта
// и идентификатор записи, сортировка — номер куска; через сутки их убирает TTL.
type Segments struct {
	db    *dynamodb.Client
	table string
}

func NewSegments(db *dynamodb.Client, table string) *Segments {
	return &Segments{db: db, table: table}
}

// Save записывает кусок. Повторная загрузка того же номера перезаписывает его.
func (r *Segments) Save(ctx context.Context, segment domain.Segment) error {
	item, err := attributevalue.MarshalMap(segment)
	if err != nil {
		return fmt.Errorf("marshal segment: %w", err)
	}
	if _, err := r.db.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.table),
		Item:      item,
	}); err != nil {
		return fmt.Errorf("put segment: %w", err)
	}
	return nil
}

// Load достаёт куски 0..count-1 одной записи. Пропуски не считаются ошибкой:
// решение, хватает ли кусков, принимает вызывающий.
func (r *Segments) Load(ctx context.Context, sessionKey string, count int) ([]domain.Segment, error) {
	if count <= 0 {
		return nil, nil
	}
	input := &dynamodb.QueryInput{
		TableName:                aws.String(r.table),
		KeyConditionExpression:   aws.String("session_key = :key AND #idx < :count"),
		ExpressionAttributeNames: map[string]string{"#idx": "idx"},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":key":   &types.AttributeValueMemberS{Value: sessionKey},
			":count": &types.AttributeValueMemberN{Value: strconv.Itoa(count)},
		},
		ConsistentRead: aws.Bool(true),
	}

	var segments []domain.Segment
	paginator := dynamodb.NewQueryPaginator(r.db, input)
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("query segments: %w", err)
		}
		var batch []domain.Segment
		if err := attributevalue.UnmarshalListOfMaps(page.Items, &batch); err != nil {
			return nil, fmt.Errorf("unmarshal segments: %w", err)
		}
		segments = append(segments, batch...)
	}
	return segments, nil
}
