package service

import (
	"context"
	"errors"
	"main/main/adapter/dynamo"
	"main/main/dto"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

var tableRecipe = "recipe"

func AddRecipe(ctx context.Context, data dto.RecipeDto) (dto.RecipeDto, error) {

	itemToPut, err := attributevalue.MarshalMap(data)
	if err != nil {
		return dto.RecipeDto{}, errors.New("failed to marshal recipe DTO: " + err.Error())
	}

	err = dynamo.GetAdapter().PutItem(ctx, tableRecipe, itemToPut)
	if err != nil {
		return dto.RecipeDto{}, errors.New("dynamo post failed: " + err.Error())
	}

	return data, nil
}

func DeleteRecipe(ctx context.Context, id string) error {

	keyToDelete := map[string]types.AttributeValue{
		"Id": &types.AttributeValueMemberS{Value: id},
	}

	dynamo.Init()
	err := dynamo.GetAdapter().DeleteItem(ctx, tableRecipe, keyToDelete)

	if err != nil {
		return errors.New("dynamo delete failed: " + err.Error())
	}

	return nil
}

func UpdateRecipe(ctx context.Context, data dto.RecipeDto) (dto.RecipeDto, error) {

	itemToPut, err := attributevalue.MarshalMap(data)
	if err != nil {
		return dto.RecipeDto{}, errors.New("failed to marshal recipe DTO: " + err.Error())
	}

	dynamo.Init()
	err = dynamo.GetAdapter().PutItem(ctx, tableRecipe, itemToPut)
	if err != nil {
		return dto.RecipeDto{}, errors.New("dynamo put failed: " + err.Error())
	}

	return data, nil
}

func GetRecipe(ctx context.Context, id string) (dto.RecipeDto, error) {

	keyToGet := map[string]types.AttributeValue{
		"Id": &types.AttributeValueMemberS{Value: id},
	}

	dynamo.Init()
	result, err := dynamo.GetAdapter().GetItem(ctx, tableRecipe, keyToGet)
	if err != nil {
		return dto.RecipeDto{}, errors.New("dynamoDB get failed: " + err.Error())
	}

	if result == nil {
		return dto.RecipeDto{}, errors.New("recipe not found")
	}

	var recipe dto.RecipeDto

	err = attributevalue.UnmarshalMap(result, &recipe)
	if err != nil {
		return dto.RecipeDto{}, errors.New("failed to unmarshal recipe DTO: " + err.Error())
	}

	return recipe, nil
}
