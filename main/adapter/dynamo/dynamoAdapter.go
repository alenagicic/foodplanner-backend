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

// Grab from env. later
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

func (d *DatabaseAdapter) PutItem(table string, item map[string]types.AttributeValue) error {
	_, err := d.client.PutItem(context.Background(), &dynamodb.PutItemInput{
		TableName: aws.String(table),
		Item:      item,
	})
	return err
}

func (d *DatabaseAdapter) GetItem(table string, key map[string]types.AttributeValue) (map[string]types.AttributeValue, error) {
	out, err := d.client.GetItem(context.Background(), &dynamodb.GetItemInput{
		TableName: aws.String(table),
		Key:       key,
	})
	if err != nil {
		return nil, err
	}
	return out.Item, nil
}

func (d *DatabaseAdapter) DeleteItem(table string, key map[string]types.AttributeValue) error {
	_, err := d.client.DeleteItem(context.Background(), &dynamodb.DeleteItemInput{
		TableName: aws.String(table),
		Key:       key,
	})
	return err
}
