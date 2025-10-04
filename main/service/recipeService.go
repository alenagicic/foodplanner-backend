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

var tableRecipe = "FoodplannerBackend-RecipeTable"

func AddRecipe(ctx context.Context, data model.RecipeModel) (model.RecipeModel, error) {

	newUUID, err := uuid.NewRandom()
	if err != nil {
		return model.RecipeModel{}, errors.New("failed to generate UUID: " + err.Error())
	}

	data.Id = newUUID.String()

	itemToPut, err := attributevalue.MarshalMap(data)
	if err != nil {
		return model.RecipeModel{}, errors.New("failed to marshal recipe DTO: " + err.Error())
	}

	dynamo.Init()
	err = dynamo.GetAdapter().PutItem(ctx, tableRecipe, itemToPut)
	if err != nil {
		return model.RecipeModel{}, errors.New("dynamo post failed: " + err.Error())
	}

	return data, nil
}

func DeleteRecipe(ctx context.Context, id string) error {

	keyToDelete := map[string]types.AttributeValue{
		"id": &types.AttributeValueMemberS{Value: id},
	}

	dynamo.Init()
	err := dynamo.GetAdapter().DeleteItem(ctx, tableRecipe, keyToDelete)

	if err != nil {
		return errors.New("dynamo delete failed: " + err.Error())
	}

	return nil
}

func UpdateRecipe(ctx context.Context, data model.RecipeModel) (model.RecipeModel, error) {

	itemToPut, err := attributevalue.MarshalMap(data)
	if err != nil {
		return model.RecipeModel{}, errors.New("failed to marshal recipe DTO: " + err.Error())
	}

	dynamo.Init()
	err = dynamo.GetAdapter().PutItem(ctx, tableRecipe, itemToPut)
	if err != nil {
		return model.RecipeModel{}, errors.New("dynamo put failed: " + err.Error())
	}

	return data, nil
}

func GetRecipe(ctx context.Context, id string) (model.RecipeModel, error) {

	keyToGet := map[string]types.AttributeValue{
		"id": &types.AttributeValueMemberS{Value: id},
	}

	dynamo.Init()
	result, err := dynamo.GetAdapter().GetItem(ctx, tableRecipe, keyToGet)
	if err != nil {
		return model.RecipeModel{}, errors.New("dynamoDB get failed: " + err.Error())
	}

	if result == nil {
		return model.RecipeModel{}, errors.New("recipe not found")
	}

	var recipe model.RecipeModel

	err = attributevalue.UnmarshalMap(result, &recipe)
	if err != nil {
		return model.RecipeModel{}, errors.New("failed to unmarshal recipe DTO: " + err.Error())
	}

	return recipe, nil
}

func ListRecipesPaginated(ctx context.Context, limit int32, exclusiveStartKey map[string]types.AttributeValue) ([]model.RecipeModel, map[string]types.AttributeValue, error) {

	dynamo.Init()
	
	items, lastEvaluatedKey, err := dynamo.GetAdapter().Scan(ctx, tableRecipe, limit, exclusiveStartKey)

	if err != nil {
		return nil, nil, errors.New("dynamoDB scan failed: " + err.Error())
	}

	if items == nil || len(items) == 0 {
		return []model.RecipeModel{}, nil, nil
	}

	var recipes []model.RecipeModel
	
	err = attributevalue.UnmarshalListOfMaps(items, &recipes)
	if err != nil {
		return nil, nil, errors.New("failed to unmarshal recipes: " + err.Error())
	}

	return recipes, lastEvaluatedKey, nil
}
