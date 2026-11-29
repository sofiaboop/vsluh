package repo

import (
	"context"
	"fmt"

	"common/domain"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// Tasks хранит задания центра заданий: ключ — почта, сортировка — id задания.
// id начинается со времени назначения, поэтому порядок в таблице хронологический.
type Tasks struct {
	db    *dynamodb.Client
	table string
}

func NewTasks(db *dynamodb.Client, table string) *Tasks {
	return &Tasks{db: db, table: table}
}

// List отдаёт все задания пользователя, от новых к старым. Заданий у человека
// десятки, не тысячи: страницы не нужны, но пагинацию DynamoDB честно проходим.
func (r *Tasks) List(ctx context.Context, email string) ([]domain.Task, error) {
	input := &dynamodb.QueryInput{
		TableName:              aws.String(r.table),
		KeyConditionExpression: aws.String("user_email = :email"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":email": &types.AttributeValueMemberS{Value: email},
		},
		ScanIndexForward: aws.Bool(false),
	}
	var out []domain.Task
	for {
		page, err := r.db.Query(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("query tasks: %w", err)
		}
		var items []domain.Task
		if err := attributevalue.UnmarshalListOfMaps(page.Items, &items); err != nil {
			return nil, fmt.Errorf("unmarshal tasks: %w", err)
		}
		out = append(out, items...)
		if len(page.LastEvaluatedKey) == 0 {
			return out, nil
		}
		input.ExclusiveStartKey = page.LastEvaluatedKey
	}
}

// Get читает одно задание. Нет — domain.ErrTaskNotFound.
func (r *Tasks) Get(ctx context.Context, email, id string) (domain.Task, error) {
	out, err := r.db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.table),
		Key: map[string]types.AttributeValue{
			"user_email": &types.AttributeValueMemberS{Value: email},
			"task_id":    &types.AttributeValueMemberS{Value: id},
		},
	})
	if err != nil {
		return domain.Task{}, fmt.Errorf("get task: %w", err)
	}
	if len(out.Item) == 0 {
		return domain.Task{}, domain.ErrTaskNotFound
	}
	var task domain.Task
	if err := attributevalue.UnmarshalMap(out.Item, &task); err != nil {
		return domain.Task{}, fmt.Errorf("unmarshal task: %w", err)
	}
	return task, nil
}

// Put сохраняет задание целиком.
func (r *Tasks) Put(ctx context.Context, task domain.Task) error {
	item, err := attributevalue.MarshalMap(task)
	if err != nil {
		return fmt.Errorf("marshal task: %w", err)
	}
	if _, err := r.db.PutItem(ctx, &dynamodb.PutItemInput{TableName: aws.String(r.table), Item: item}); err != nil {
		return fmt.Errorf("put task: %w", err)
	}
	return nil
}
