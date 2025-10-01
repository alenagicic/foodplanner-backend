package service

import (
	"context"
	"errors"
	"main/main/adapter/dynamo"
	"main/main/model"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

var tableAuth = "auth"

func AddUser(ctx context.Context, data model.AuthModel) (model.AuthModel, error) {

	itemToPut, err := attributevalue.MarshalMap(data)
	if err != nil {
		return model.AuthModel{}, errors.New("failed to marshal Auth DTO: " + err.Error())
	}

	dynamo.Init()
	err = dynamo.GetAdapter().PutItem(ctx, tableAuth, itemToPut)
	if err != nil {
		return model.AuthModel{}, errors.New("dynamo AddUser failed: " + err.Error())
	}

	return data, nil
}

func GetUser(ctx context.Context, id string) (model.AuthModel, error) {

	keyToGet := map[string]types.AttributeValue{
		"Id": &types.AttributeValueMemberS{Value: id},
	}

	dynamo.Init()
	result, err := dynamo.GetAdapter().GetItem(ctx, tableAuth, keyToGet)
	if err != nil {
		return model.AuthModel{}, errors.New("dynamoDB GetUser failed: " + err.Error())
	}

	if result == nil || len(result) == 0 {
		return model.AuthModel{}, errors.New("user not found")
	}

	var user model.AuthModel
	err = attributevalue.UnmarshalMap(result, &user)
	if err != nil {
		return model.AuthModel{}, errors.New("failed to unmarshal Auth DTO: " + err.Error())
	}

	return user, nil
}

func UpdateUser(ctx context.Context, data model.AuthModel) (model.AuthModel, error) {

	itemToPut, err := attributevalue.MarshalMap(data)
	if err != nil {
		return model.AuthModel{}, errors.New("failed to marshal updated Auth DTO: " + err.Error())
	}

	dynamo.Init()
	err = dynamo.GetAdapter().PutItem(ctx, tableAuth, itemToPut)
	if err != nil {
		return model.AuthModel{}, errors.New("dynamo UpdateUser failed: " + err.Error())
	}

	return data, nil
}

func DeleteUser(ctx context.Context, id string) error {

	keyToDelete := map[string]types.AttributeValue{
		"Id": &types.AttributeValueMemberS{Value: id},
	}

	dynamo.Init()
	err := dynamo.GetAdapter().DeleteItem(ctx, tableAuth, keyToDelete)

	if err != nil {
		return errors.New("dynamo DeleteUser failed: " + err.Error())
	}

	return nil
}
