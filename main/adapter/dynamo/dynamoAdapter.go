package dynamo

import (
	"context"
	"fmt"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const region = "eu-north-1"

type DatabaseAdapter struct {
	client *dynamodb.Client
}

var adapter *DatabaseAdapter

func Init() error {
	if adapter != nil {
		return nil
	}

	cfg, err := config.LoadDefaultConfig(context.Background(), config.WithRegion(region))
	if err != nil {
		return fmt.Errorf("failed to load AWS config: %w", err)
	}

	client := dynamodb.NewFromConfig(cfg)
	adapter = &DatabaseAdapter{client: client}
	return nil
}

func GetAdapter() *DatabaseAdapter {
	if adapter == nil {
		log.Panic("Dynamo adapter is not initialized. Call dynamo.Init() first.")
	}
	return adapter
}

func (d *DatabaseAdapter) PutItem(ctx context.Context, table string, item map[string]types.AttributeValue) error {
	_, err := d.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(table),
		Item:      item,
	})
	return err
}

func (d *DatabaseAdapter) GetItem(ctx context.Context, table string, key map[string]types.AttributeValue) (map[string]types.AttributeValue, error) {
	out, err := d.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(table),
		Key:       key,
	})
	if err != nil {
		return nil, err
	}
	return out.Item, nil
}

func (d *DatabaseAdapter) DeleteItem(ctx context.Context, table string, key map[string]types.AttributeValue) error {
	_, err := d.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(table),
		Key:       key,
	})
	return err
}

func (d *DatabaseAdapter) Scan(ctx context.Context, table string, limit int32, exclusiveStartKey map[string]types.AttributeValue) ([]map[string]types.AttributeValue, map[string]types.AttributeValue, error) {

	input := &dynamodb.ScanInput{
		TableName: aws.String(table),
		Limit:     aws.Int32(limit),
	}

	if len(exclusiveStartKey) > 0 {
		input.ExclusiveStartKey = exclusiveStartKey
	}

	out, err := d.client.Scan(ctx, input)
	if err != nil {
		return nil, nil, err
	}

	return out.Items, out.LastEvaluatedKey, nil
}

func (d *DatabaseAdapter) Query(
	ctx context.Context,
	input *dynamodb.QueryInput,
) ([]map[string]types.AttributeValue, map[string]types.AttributeValue, error) {

	out, err := d.client.Query(ctx, input)
	if err != nil {
		return nil, nil, fmt.Errorf("dynamodb query failed: %w", err)
	}

	return out.Items, out.LastEvaluatedKey, nil
}

func (d *DatabaseAdapter) BatchGetItem(
	ctx context.Context,
	requestItems map[string]types.KeysAndAttributes,
) (map[string][]map[string]types.AttributeValue, error) {

	input := &dynamodb.BatchGetItemInput{
		RequestItems: requestItems,
	}

	out, err := d.client.BatchGetItem(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("dynamodb BatchGetItem failed: %w", err)
	}

	// NOTE: UnprocessedKeys may exist if throughput limits were exceeded.
	// Production code should handle retries for these keys.
	if len(out.UnprocessedKeys) > 0 {
		log.Printf("Warning: BatchGetItem request returned %d unprocessed keys.", len(out.UnprocessedKeys))
		// For simplicity, we ignore the unprocessed keys here, but a real application
		// would need a retry loop to fetch them.
	}

	return out.Responses, nil
}
