package handler

import (
	"context"
	"encoding/json"
	"log"
	"main/main/model"
	"main/main/response"
	"main/main/service"
	"strconv"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const DefaultLimit = 10

func RecipeHandler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	userToken, err := service.CheckToken(req)
	if err != nil || userToken.Id == "" {
		return response.BadRequest("Authentication token is missing or invalid.")
	}
	userID := userToken.Id
	log.Printf("User: %s (ID: %s) | Method: %s | Path: %s", userToken.Username, userID, req.HTTPMethod, req.Path)

	recipeID := req.PathParameters["id"]
	body := req.Body

	parsePaginationKey := func(lastPK, lastSK string) map[string]types.AttributeValue {
		if lastPK != "" && lastSK != "" {
			return map[string]types.AttributeValue{
				"Username": &types.AttributeValueMemberS{Value: lastPK},
				"Id":       &types.AttributeValueMemberS{Value: lastSK},
			}
		}
		return nil
	}

	serializeLastKey := func(lastKey map[string]types.AttributeValue) (string, string) {
		nextLastPK, nextLastSK := "", ""

		if lastKey == nil {
			return nextLastPK, nextLastSK
		}

		if pkAttr, pkOk := lastKey["Username"]; pkOk {
			if skAttr, skOk := lastKey["Id"]; skOk {

				if pkMember, ok := pkAttr.(*types.AttributeValueMemberS); ok {
					nextLastPK = pkMember.Value
				}

				if skMember, ok := skAttr.(*types.AttributeValueMemberS); ok {
					nextLastSK = skMember.Value
				}

				return nextLastPK, nextLastSK
			}
		}

		if pkAttr, pkOk := lastKey["ArticleId"]; pkOk {
			if skAttr, skOk := lastKey["TagUser"]; skOk {

				if pkMember, ok := pkAttr.(*types.AttributeValueMemberS); ok {
					nextLastPK = pkMember.Value
				}

				if skMember, ok := skAttr.(*types.AttributeValueMemberS); ok {
					nextLastSK = skMember.Value
				}

				return nextLastPK, nextLastSK
			}
		}

		return nextLastPK, nextLastSK
	}

	if req.HTTPMethod == "POST" && recipeID == "" {
		var recipeModel model.RecipeModel
		if err := json.Unmarshal([]byte(body), &recipeModel); err != nil {
			return response.BadRequest("Invalid request body format.")
		}

		recipeModel.Username = userID
		recipe, err := service.AddRecipe(ctx, recipeModel)
		if err != nil {
			return response.BadRequest("Failed to add recipe: " + err.Error())
		}
		return response.Created(recipe)
	}

	if req.HTTPMethod == "GET" {

		if recipeID != "" {
			return response.NotFound("Single recipe read endpoint doesn't exist.")
		}

		limit := DefaultLimit
		if limitStr, ok := req.QueryStringParameters["limit"]; ok {
			if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
				limit = l
			}
		}

		lastPK := req.QueryStringParameters["lastPK"]
		lastSK := req.QueryStringParameters["lastSK"]
		exclusiveStartKey := parsePaginationKey(lastPK, lastSK)

		tagFilter := req.QueryStringParameters["tag"]

		var pagedResult model.PaginatedRecipes
		var fetchErr error

		if tagFilter != "" {

			pagedResult, fetchErr = service.GetMultipleOnTagUser(
				ctx,
				tagFilter,
				userID,
				int32(limit),
				exclusiveStartKey,
			)
			if fetchErr != nil {
				return response.BadRequest("Failed to fetch recipes by tag: " + fetchErr.Error())
			}

		} else {
			pagedResult, fetchErr = service.GetMultipleOnUser(
				ctx,
				userID,
				int32(limit),
				exclusiveStartKey,
			)
			if fetchErr != nil {
				return response.BadRequest("Failed to fetch all user recipes: " + fetchErr.Error())
			}
		}

		nextLastPK, nextLastSK := serializeLastKey(pagedResult.LastEvaluatedKey)

		pagedResponse := map[string]interface{}{
			"recipes": pagedResult.Recipes,
			"nextPK":  nextLastPK,
			"nextSK":  nextLastSK,
		}

		return response.Success(pagedResponse)
	}

	if req.HTTPMethod == "DELETE" {
		if recipeID == "" {
			return response.BadRequest("DELETE requires a recipe ID in the path.")
		}

		err := service.DeleteRecipe(ctx, recipeID, userID)

		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				return response.NotFound("Recipe not found for deletion.")
			}
			return response.BadRequest("Failed to delete recipe: " + err.Error())
		}

		return response.Success("Succesfully deleted recipe")
	}

	return response.BadRequest("Method not supported.")
}
