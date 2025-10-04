package handler

import (
	"context"
	"encoding/json"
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
	if err != nil {
		// Public endpoints (like list recipes) should check for token, but may proceed if not required.
		// Since all your other endpoints require a token, we'll keep this check here for consistency.
		// NOTE: If you wanted LIST to be public, you'd move this token check ONLY into the POST/PUT/DELETE blocks.
		// For now, we assume ALL access to /recipe requires a token.
		if req.HTTPMethod != "GET" || req.PathParameters["id"] != "" {
			return response.BadRequest("token validation failed")
		}
	}

	recipeID := req.PathParameters["id"]
	body := req.Body

	if req.HTTPMethod == "POST" {
		var RecipeModel model.RecipeModel

		if err := json.Unmarshal([]byte(body), &RecipeModel); err != nil {
			return response.BadRequest("Invalid request body format.")
		}

		RecipeModel.Username = userToken.Username

		recipe, err := service.AddRecipe(ctx, RecipeModel)
		if err != nil {
			return response.BadRequest("Failed to add recipe: " + err.Error())
		}
		return response.Success(recipe)
	}

	if req.HTTPMethod == "GET" {
		if recipeID == "" {

			limit := DefaultLimit
			if limitStr, ok := req.QueryStringParameters["limit"]; ok {
				if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
					limit = l
				}
			}

			var exclusiveStartKey map[string]types.AttributeValue
			if lastID, ok := req.QueryStringParameters["lastId"]; ok && lastID != "" {
				exclusiveStartKey = map[string]types.AttributeValue{
					"id": &types.AttributeValueMemberS{Value: lastID},
				}
			}

			recipes, lastEvaluatedKey, err := service.ListRecipesPaginated(ctx, int32(limit), exclusiveStartKey)
			if err != nil {
				return response.BadRequest("Failed to fetch recipes: " + err.Error())
			}

			nextLastID := ""
			if lastEvaluatedKey != nil {
				if idAttr, ok := lastEvaluatedKey["id"]; ok {
					if idMember, ok := idAttr.(*types.AttributeValueMemberS); ok {
						nextLastID = idMember.Value
					}
				}
			}

			pagedResponse := map[string]interface{}{
				"recipes": recipes,
				"nextId":  nextLastID,
			}

			return response.Success(pagedResponse)

		} else {
			// === SINGLE RECIPE RETRIEVAL LOGIC (Unchanged) ===
			recipe, err := service.GetRecipe(ctx, recipeID)
			if err != nil {
				if strings.Contains(err.Error(), "not found") {
					return response.NotFound("Recipe not found.")
				}
				return response.BadRequest("Failed to grab recipe: " + err.Error())
			}
			return response.Success(recipe)
		}
	}

	if req.HTTPMethod == "PUT" {
		if recipeID == "" {
			return response.BadRequest("PUT requires a recipe ID in the path.")
		}

		var RecipeModel model.RecipeModel

		if err := json.Unmarshal([]byte(body), &RecipeModel); err != nil {
			return response.BadRequest("Invalid request body format.")
		}

		RecipeModel.Username = userToken.Username

		RecipeModel.Id = recipeID

		recipe, err := service.UpdateRecipe(ctx, RecipeModel)
		if err != nil {
			return response.BadRequest("Failed to update recipe: " + err.Error())
		}
		return response.Success(recipe)
	}

	if req.HTTPMethod == "DELETE" {
		if recipeID == "" {
			return response.BadRequest("DELETE requires a recipe ID in the path.")
		}

		err := service.DeleteRecipe(ctx, recipeID)
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				return response.NotFound("Recipe not found for deletion.")
			}
			return response.BadRequest("Failed to delete recipe: " + err.Error())
		}

		return response.Success(nil)
	}

	return response.BadRequest("Endpoint does not exist or is not supported with the current path.")
}
