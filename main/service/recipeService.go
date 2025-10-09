package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"main/main/adapter/dynamo"
	"main/main/model"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"
)

var recipeTable = "FoodplannerBackend-RecipeTable"
var tagTable = "FoodplannerBackend-TagTable"

func AddRecipe(ctx context.Context, data model.RecipeModel) (model.RecipeModel, error) {

	newUUID, err := uuid.NewRandom()
	if err != nil {
		return model.RecipeModel{}, errors.New("failed to generate UUID: " + err.Error())
	}

	data.Id = newUUID.String()
	data.Created = GetTodayDateString()

	mod, err := attributevalue.MarshalMap(data)

	res := dynamo.GetAdapter().PutItem(ctx, recipeTable, mod)
	if res != nil {
		log.Printf("failed posting article to db, aborting operation")
		return model.RecipeModel{}, errors.New("failed posting article to db, aborting operation")
	}

	for _, item := range data.Tag {
		tag := strings.ToLower(item)

		tagmodel := model.TagModel{
			TagUser:   fmt.Sprintf("%s#%s", tag, data.Username),
			ArticleId: data.Id,
			// New attributes for the GSI (UserTagIndex)
			GsiPk: data.Username,
			GsiSk: tag,
		}

		res, err := attributevalue.MarshalMap(tagmodel)
		if err != nil {
			log.Printf("tag marshaling failed aborted request")
			return model.RecipeModel{}, errors.New("tag marshaling failed aborted request")
		}

		err = dynamo.GetAdapter().PutItem(ctx, tagTable, res)
		if err != nil {
			log.Printf("failed posting tag to db, aborting operation: %v", err)
			return model.RecipeModel{}, errors.New("failed posting tag to db, aborting operation")
		}
	}

	return data, nil
}

func GetMultipleOnUser(
	ctx context.Context,
	userId string,
	pageSize int32,
	exclusiveStartKey map[string]types.AttributeValue,
) (model.PaginatedRecipes, error) {

	keyConditionExpression := "Username = :pkval"

	expressionAttributeValues := map[string]types.AttributeValue{
		":pkval": &types.AttributeValueMemberS{Value: userId},
	}

	input := &dynamodb.QueryInput{
		TableName:                 aws.String(recipeTable),
		KeyConditionExpression:    aws.String(keyConditionExpression),
		ExpressionAttributeValues: expressionAttributeValues,
		Limit:                     aws.Int32(pageSize),
		ConsistentRead:            aws.Bool(true),
	}

	if len(exclusiveStartKey) > 0 {
		input.ExclusiveStartKey = exclusiveStartKey
	}

	items, lastKey, err := dynamo.GetAdapter().Query(ctx, input)
	if err != nil {
		log.Printf("failed to fetch multiple recipes: %v", err)
		return model.PaginatedRecipes{}, fmt.Errorf("failed to fetch multiple recipes: %w", err)
	}

	var recipes []model.RecipeModel
	err = attributevalue.UnmarshalListOfMaps(items, &recipes)
	if err != nil {
		return model.PaginatedRecipes{}, fmt.Errorf("failed to unmarshal recipes: %w", err)
	}

	return model.PaginatedRecipes{
		Recipes:          recipes,
		LastEvaluatedKey: lastKey,
	}, nil
}

func GetMultipleOnTagUser(
	ctx context.Context,
	tag string,
	userId string,
	pageSize int32,
	exclusiveStartKey map[string]types.AttributeValue,
) (model.PaginatedRecipes, error) {

	tagPartitionKey := fmt.Sprintf("%s#%s", strings.ToLower(tag), userId)

	keyConditionExpression := "TagUser = :pkval"

	expressionAttributeValues := map[string]types.AttributeValue{
		":pkval": &types.AttributeValueMemberS{Value: tagPartitionKey},
	}

	input := &dynamodb.QueryInput{
		TableName:                 aws.String(tagTable),
		KeyConditionExpression:    aws.String(keyConditionExpression),
		ExpressionAttributeValues: expressionAttributeValues,
		Limit:                     aws.Int32(pageSize),
		ConsistentRead:            aws.Bool(true),
	}

	if len(exclusiveStartKey) > 0 {
		input.ExclusiveStartKey = exclusiveStartKey
	}

	tagItems, lastKey, err := dynamo.GetAdapter().Query(ctx, input)
	if err != nil {
		log.Printf("failed to fetch tags from tagTable: %v", err)
		return model.PaginatedRecipes{}, fmt.Errorf("failed to fetch tags from tagTable: %w", err)
	}

	var keysToGet []map[string]types.AttributeValue
	for _, item := range tagItems {
		if articleIDAttr, ok := item["ArticleId"]; ok {
			keysToGet = append(keysToGet, map[string]types.AttributeValue{
				"Username": &types.AttributeValueMemberS{Value: userId},
				"Id":       articleIDAttr,
			})
		}
	}

	if len(keysToGet) == 0 {
		return model.PaginatedRecipes{Recipes: []model.RecipeModel{}, LastEvaluatedKey: lastKey}, nil
	}

	batchRequest := map[string]types.KeysAndAttributes{
		recipeTable: {
			Keys: keysToGet,
		},
	}

	batchResult, err := dynamo.GetAdapter().BatchGetItem(ctx, batchRequest)
	if err != nil {
		log.Printf("BatchGetItem failed: %v", err)
		return model.PaginatedRecipes{}, fmt.Errorf("failed to fetch full recipes via batch get: %w", err)
	}

	rawRecipes := batchResult[recipeTable]

	var recipes []model.RecipeModel
	err = attributevalue.UnmarshalListOfMaps(rawRecipes, &recipes)
	if err != nil {
		return model.PaginatedRecipes{}, fmt.Errorf("failed to unmarshal recipes after batch get: %w", err)
	}

	return model.PaginatedRecipes{
		Recipes:          recipes,
		LastEvaluatedKey: lastKey,
	}, nil
}

func DeleteRecipe(ctx context.Context, id string, username string) error {
	recipeKey := map[string]types.AttributeValue{
		"Username": &types.AttributeValueMemberS{Value: username},
		"Id":       &types.AttributeValueMemberS{Value: id},
	}

	log.Printf("articleId: %s", id)
	log.Printf("username: %s", username)
	log.Printf("recipeTable: %s", recipeTable)

	err := dynamo.GetAdapter().DeleteItem(ctx, recipeTable, recipeKey)
	if err != nil {
		log.Printf("failed to delete recipe %s from recipeTable: %v", id, err)
		return fmt.Errorf("failed to delete main recipe: %w", err)
	}

	recipeItem, err := getRecipeTagsBeforeDelete(ctx, id, username)
	if err != nil {
		log.Printf("Warning: Could not fetch tags for recipe %s, continuing with deletion attempt: %v", id, err)
		return nil
	}

	for _, tag := range recipeItem.Tag {
		tagUserPK := fmt.Sprintf("%s#%s", strings.ToLower(tag), username)

		tagKey := map[string]types.AttributeValue{
			"TagUser":   &types.AttributeValueMemberS{Value: tagUserPK},
			"ArticleId": &types.AttributeValueMemberS{Value: id},
		}

		err = dynamo.GetAdapter().DeleteItem(ctx, tagTable, tagKey)
		if err != nil {
			log.Printf("Warning: Failed to delete tag entry for tag %s (recipe %s): %v", tag, id, err)
		}
	}

	return nil
}

func getRecipeTagsBeforeDelete(ctx context.Context, id string, username string) (model.RecipeModel, error) {

	recipeKey := map[string]types.AttributeValue{
		"Username": &types.AttributeValueMemberS{Value: username},
		"Id":       &types.AttributeValueMemberS{Value: id},
	}

	item, err := dynamo.GetAdapter().GetItem(ctx, recipeTable, recipeKey)
	if err != nil {
		return model.RecipeModel{}, err
	}
	if item == nil {
		return model.RecipeModel{}, errors.New("recipe not found")
	}

	var recipe model.RecipeModel
	err = attributevalue.UnmarshalMap(item, &recipe)
	if err != nil {
		return model.RecipeModel{}, fmt.Errorf("failed to unmarshal recipe: %w", err)
	}

	return recipe, nil
}

// GetTagSuggestions retrieves a list of unique tags used by a user that start with the given prefix.
// It relies on the 'UserTagIndex' GSI with GsiPk=UserId and GsiSk=Tag.
func GetTagSuggestions(
	ctx context.Context,
	userId string,
	tagPrefix string,
) ([]string, error) {

	const GsiName = "UserTagIndex"

	keyConditionExpression := "GsiPk = :pkval AND begins_with(GsiSk, :skval)"

	expressionAttributeValues := map[string]types.AttributeValue{
		":pkval": &types.AttributeValueMemberS{Value: userId},
		":skval": &types.AttributeValueMemberS{Value: strings.ToLower(tagPrefix)},
	}

	input := &dynamodb.QueryInput{
		TableName:                 aws.String(tagTable),
		IndexName:                 aws.String(GsiName),
		KeyConditionExpression:    aws.String(keyConditionExpression),
		ExpressionAttributeValues: expressionAttributeValues,
		ProjectionExpression:      aws.String("GsiSk"),
		Limit:                     aws.Int32(20),
	}

	items, _, err := dynamo.GetAdapter().Query(ctx, input)
	if err != nil {
		log.Printf("failed to fetch tag suggestions: %v", err)
		return nil, fmt.Errorf("failed to fetch tag suggestions: %w", err)
	}

	var rawTags []struct {
		Tag string `dynamodbav:"GsiSk"`
	}
	err = attributevalue.UnmarshalListOfMaps(items, &rawTags)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal tag suggestions: %w", err)
	}

	uniqueTags := make(map[string]bool)
	var suggestions []string
	for _, item := range rawTags {
		if !uniqueTags[item.Tag] {
			uniqueTags[item.Tag] = true
			suggestions = append(suggestions, item.Tag)
		}
	}

	return suggestions, nil
}

func GetTodayDateString() string {
	now := time.Now()
	dateString := now.Format("2006-01-02")
	return dateString
}
