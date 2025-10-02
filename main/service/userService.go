package service

import (
	"context"
	"errors"
	"main/main/adapter/dynamo"
	"main/main/model"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"
)

var tableAuth = "FoodplannerBackend-UserTable"

func AddUser(ctx context.Context, data model.UserModel) (model.UserModel, error) {

	data.Id = uuid.New().String()

	itemToPut, err := attributevalue.MarshalMap(data)
	if err != nil {
		return model.UserModel{}, errors.New("failed to marshal Auth DTO: " + err.Error())
	}

	dynamo.Init()
	err = dynamo.GetAdapter().PutItem(ctx, tableAuth, itemToPut)
	if err != nil {
		return model.UserModel{}, errors.New("dynamo AddUser failed: " + err.Error())
	}

	return data, nil
}

func GetUser(ctx context.Context, id string) (model.UserModel, error) {

	keyToGet := map[string]types.AttributeValue{
		"username": &types.AttributeValueMemberS{Value: id},
	}

	dynamo.Init()
	result, err := dynamo.GetAdapter().GetItem(ctx, tableAuth, keyToGet)
	if err != nil {
		return model.UserModel{}, errors.New("dynamoDB GetUser failed: " + err.Error())
	}

	if result == nil || len(result) == 0 {
		return model.UserModel{}, errors.New("user not found")
	}

	var user model.UserModel
	err = attributevalue.UnmarshalMap(result, &user)
	if err != nil {
		return model.UserModel{}, errors.New("failed to unmarshal Auth DTO: " + err.Error())
	}

	return user, nil
}

func UpdateUser(ctx context.Context, data model.UserModel) (model.UserModel, error) {

	itemToPut, err := attributevalue.MarshalMap(data)
	if err != nil {
		return model.UserModel{}, errors.New("failed to marshal updated Auth DTO: " + err.Error())
	}

	dynamo.Init()
	err = dynamo.GetAdapter().PutItem(ctx, tableAuth, itemToPut)
	if err != nil {
		return model.UserModel{}, errors.New("dynamo UpdateUser failed: " + err.Error())
	}

	return data, nil
}

func DeleteUser(ctx context.Context, id string) error {

	keyToDelete := map[string]types.AttributeValue{
		"username": &types.AttributeValueMemberS{Value: id},
	}

	dynamo.Init()
	err := dynamo.GetAdapter().DeleteItem(ctx, tableAuth, keyToDelete)

	if err != nil {
		return errors.New("dynamo DeleteUser failed: " + err.Error())
	}

	return nil
}
