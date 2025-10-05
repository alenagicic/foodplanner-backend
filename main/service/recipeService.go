package service

import (
	"context"
	"errors"
	"fmt"
	"main/main/adapter/dynamo"
	"main/main/model"
	"time"

	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"
)

var tableRecipe = "FoodplannerBackend-RecipeTable"

type PaginatedRecipes struct {
	Recipes          []model.RecipeModel
	LastEvaluatedKey map[string]types.AttributeValue
}

func findRecipeRows(ctx context.Context, username, articleID string) ([]map[string]types.AttributeValue, error) {
	pkValue := fmt.Sprintf("USER#%s", username)

	keyConditionExpression := "#PK = :PK"
	filterExpression := "contains(#SK, :ID)"
	expressionAttributeValues := map[string]types.AttributeValue{
		":PK": &types.AttributeValueMemberS{Value: pkValue},
		":ID": &types.AttributeValueMemberS{Value: articleID},
	}
	expressionAttributeNames := map[string]string{
		"#PK": "PK",
		"#SK": "SK",
	}

	items, _, err := dynamo.GetAdapter().QueryWithFilter(
		ctx,
		tableRecipe,
		keyConditionExpression,
		filterExpression,
		expressionAttributeValues,
		expressionAttributeNames,
		nil,
		nil,
	)

	if err != nil {
		return nil, err
	}
	return items, nil
}

func AddRecipe(ctx context.Context, data model.RecipeModel) (model.RecipeModel, error) {
	newUUID, err := uuid.NewRandom()
	if err != nil {
		return model.RecipeModel{}, errors.New("failed to generate UUID: " + err.Error())
	}

	articleID := newUUID.String()
	data.Id = articleID
	data.Created = GetTodayDateString()

	pkValue := fmt.Sprintf("USER#%s", data.Username)

	for _, tag := range data.Tag {
		skValue := fmt.Sprintf("TAG#%s#%s", tag, articleID)

		data.PK = pkValue
		data.SK = skValue

		itemToPut, err := attributevalue.MarshalMap(data)
		if err != nil {
			return model.RecipeModel{}, errors.New("failed to marshal recipe DTO for tag: " + tag + ", error: " + err.Error())
		}

		// Denna PUT måste bytas ut mot TransactWriteItem för atomicitet i en produktionslösning
		err = dynamo.GetAdapter().PutItem(ctx, tableRecipe, itemToPut)
		if err != nil {
			return model.RecipeModel{}, errors.New("dynamo put failed for tag: " + tag + ", error: " + err.Error())
		}
	}

	data.PK = ""
	data.SK = ""
	return data, nil
}

func GetRecipe(ctx context.Context, id string) (model.RecipeModel, error) {

	keyToGet := map[string]types.AttributeValue{
		"id": &types.AttributeValueMemberS{Value: id},
	}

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

func UpdateRecipe(ctx context.Context, data model.RecipeModel) (model.RecipeModel, error) {
	if data.Id == "" || data.Username == "" {
		return model.RecipeModel{}, errors.New("ID and Username are required for update")
	}

	oldItems, err := findRecipeRows(ctx, data.Username, data.Id)
	if err != nil {
		return model.RecipeModel{}, errors.New("failed to find existing items for update: " + err.Error())
	}
	if len(oldItems) == 0 {
		return model.RecipeModel{}, errors.New("recipe not found for update")
	}

	for _, item := range oldItems {
		pkAttr, okPK := item["PK"].(*types.AttributeValueMemberS)
		skAttr, okSK := item["SK"].(*types.AttributeValueMemberS)
		if okPK && okSK {

			keyToDelete := map[string]types.AttributeValue{
				"PK": pkAttr,
				"SK": skAttr,
			}

			err := dynamo.GetAdapter().DeleteItem(ctx, tableRecipe, keyToDelete)

			if err != nil {
				return model.RecipeModel{}, errors.New("failed to delete old item during update: " + err.Error())
			}
		}
	}

	return AddRecipe(ctx, data)
}

func DeleteRecipe(ctx context.Context, id string, username string) error {
	if id == "" || username == "" {
		return errors.New("ID and Username are required for deletion")
	}

	items, err := findRecipeRows(ctx, username, id)
	if err != nil {
		return errors.New("failed to find items for deletion: " + err.Error())
	}
	if len(items) == 0 {
		return errors.New("recipe not found for deletion")
	}

	for _, item := range items {
		pkAttr, okPK := item["PK"].(*types.AttributeValueMemberS)
		skAttr, okSK := item["SK"].(*types.AttributeValueMemberS)
		if okPK && okSK {
			keyToDelete := map[string]types.AttributeValue{
				"PK": pkAttr,
				"SK": skAttr,
			}
			err := dynamo.GetAdapter().DeleteItem(ctx, tableRecipe, keyToDelete)
			if err != nil {
				return errors.New("dynamo delete failed for item: " + err.Error())
			}
		}
	}

	return nil
}

func ListUserRecipesByTagPaginated(
	ctx context.Context,
	username string,
	tag string,
	limit int32,
	exclusiveStartKey map[string]types.AttributeValue,
) (PaginatedRecipes, error) {

	pkValue := fmt.Sprintf("USER#%s", username)
	skPrefix := fmt.Sprintf("TAG#%s", tag)

	keyConditionExpression := "#PK = :PK AND begins_with(#SK, :SKPrefix)"
	expressionAttributeValues := map[string]types.AttributeValue{
		":PK":       &types.AttributeValueMemberS{Value: pkValue},
		":SKPrefix": &types.AttributeValueMemberS{Value: skPrefix},
	}
	expressionAttributeNames := map[string]string{
		"#PK": "PK",
		"#SK": "SK",
	}

	items, lastEvaluatedKey, err := dynamo.GetAdapter().Query(
		ctx,
		tableRecipe,
		keyConditionExpression,
		expressionAttributeValues,
		expressionAttributeNames,
		limit,
		exclusiveStartKey,
	)

	if err != nil {
		return PaginatedRecipes{}, fmt.Errorf("dynamoDB query failed: %w", err)
	}

	if items == nil || len(items) == 0 {
		return PaginatedRecipes{Recipes: []model.RecipeModel{}}, nil
	}

	var recipes []model.RecipeModel
	err = attributevalue.UnmarshalListOfMaps(items, &recipes)
	if err != nil {
		return PaginatedRecipes{}, fmt.Errorf("failed to unmarshal recipes: %w", err)
	}

	return PaginatedRecipes{
		Recipes:          recipes,
		LastEvaluatedKey: lastEvaluatedKey,
	}, nil
}

func ListUserRecipesPaginatedByPK(
	ctx context.Context,
	username string,
	limit int32,
	exclusiveStartKey map[string]types.AttributeValue,
) (PaginatedRecipes, error) {

	pkValue := fmt.Sprintf("USER#%s", username)

	keyConditionExpression := "#PK = :PK"

	expressionAttributeValues := map[string]types.AttributeValue{
		":PK": &types.AttributeValueMemberS{Value: pkValue},
	}
	expressionAttributeNames := map[string]string{
		"#PK": "PK",
	}

	items, lastEvaluatedKey, err := dynamo.GetAdapter().Query(
		ctx,
		tableRecipe,
		keyConditionExpression,
		expressionAttributeValues,
		expressionAttributeNames,
		limit,
		exclusiveStartKey,
	)

	if err != nil {
		return PaginatedRecipes{}, fmt.Errorf("dynamoDB query failed: %w", err)
	}

	if items == nil || len(items) == 0 {
		return PaginatedRecipes{Recipes: []model.RecipeModel{}}, nil
	}

	var recipes []model.RecipeModel
	err = attributevalue.UnmarshalListOfMaps(items, &recipes)
	if err != nil {
		return PaginatedRecipes{}, fmt.Errorf("failed to unmarshal recipes: %w", err)
	}

	return PaginatedRecipes{
		Recipes:          recipes,
		LastEvaluatedKey: lastEvaluatedKey,
	}, nil
}

// Helper

func GetTodayDateString() string {
	now := time.Now()
	dateString := now.Format("2006-01-02")
	return dateString
}
