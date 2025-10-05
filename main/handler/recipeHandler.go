package handler

import (
	"context"
	"encoding/json"
	"fmt"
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
	if err != nil {
		return response.BadRequest("Token validation failed.")
	}

	if userToken.Id != "" {
		log.Printf("User: %s (ID: %s)", userToken.Username, userToken.Id)
	}
	log.Printf("INCOMING POST BODY: %s", req.Body)

	recipeID := req.PathParameters["id"]
	body := req.Body

	// --- BEAUTIFY --- //
	if req.HTTPMethod == "POST" && strings.HasPrefix(req.Path, "/beautify") {
		prompt := service.GenerateBeautifiedHTMLPrompt(body)
		result, err := service.GenerateTextFromPrompt(ctx, prompt)
		if err != nil {
			fmt.Printf("Failed to beautify with AI")
			return response.BadRequest("Failed to generate html")
		}
		return response.Success(result)
	}

	// --- POST --- //
	if req.HTTPMethod == "POST" {
		if userToken.Id == "" {
			return response.BadRequest("Authentication required for POST operation.")
		}

		var RecipeModel model.RecipeModel
		if err := json.Unmarshal([]byte(body), &RecipeModel); err != nil {
			return response.BadRequest("Invalid request body format.")
		}

		RecipeModel.Username = userToken.Id

		recipe, err := service.AddRecipe(ctx, RecipeModel)
		if err != nil {
			return response.BadRequest("Failed to add recipe: " + err.Error())
		}
		return response.Success(recipe)
	}

	// --- GET (LIST & SINGLE READ) --- //
	if req.HTTPMethod == "GET" {
		if recipeID == "" {

			if userToken.Id == "" {
				return response.BadRequest("Listing recipes requires authentication.")
			}

			limit := DefaultLimit
			if limitStr, ok := req.QueryStringParameters["limit"]; ok {
				if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
					limit = l
				}
			}

			// --- NEW ENDPOINT: LIST ALL RECIPES (PK-based Query) ---
			if _, ok := req.QueryStringParameters["all"]; ok {

				var exclusiveStartKey map[string]types.AttributeValue
				lastPK := req.QueryStringParameters["lastPK"]
				lastSK := req.QueryStringParameters["lastSK"]

				if lastPK != "" && lastSK != "" {
					exclusiveStartKey = map[string]types.AttributeValue{
						"PK": &types.AttributeValueMemberS{Value: lastPK},
						"SK": &types.AttributeValueMemberS{Value: lastSK},
					}
				}

				pagedResult, fetchErr := service.ListUserRecipesPaginatedByPK(
					ctx,
					userToken.Id,
					int32(limit),
					exclusiveStartKey,
				)
				if fetchErr != nil {
					return response.BadRequest("Failed to fetch all recipes: " + fetchErr.Error())
				}

				nextLastPK, nextLastSK := "", ""
				if pagedResult.LastEvaluatedKey != nil {
					if pkAttr, ok := pagedResult.LastEvaluatedKey["PK"]; ok {
						if pkMember, ok := pkAttr.(*types.AttributeValueMemberS); ok {
							nextLastPK = pkMember.Value
						}
					}
					if skAttr, ok := pagedResult.LastEvaluatedKey["SK"]; ok {
						if skMember, ok := skAttr.(*types.AttributeValueMemberS); ok {
							nextLastSK = skMember.Value
						}
					}
				}

				pagedResponse := map[string]interface{}{
					"recipes": pagedResult.Recipes,
					"nextPK":  nextLastPK,
					"nextSK":  nextLastSK,
				}

				return response.Success(pagedResponse)
			}
			// --- END NEW ENDPOINT ---

			// --- OLD ENDPOINT: LIST RECIPES BY TAG ---
			tagFilter := req.QueryStringParameters["tag"]
			if tagFilter == "" {
				return response.BadRequest("Listing recipes requires a 'tag' filter parameter.")
			}

			var exclusiveStartKey map[string]types.AttributeValue
			lastPK := req.QueryStringParameters["lastPK"]
			lastSK := req.QueryStringParameters["lastSK"]

			if lastPK != "" && lastSK != "" {
				exclusiveStartKey = map[string]types.AttributeValue{
					"PK": &types.AttributeValueMemberS{Value: lastPK},
					"SK": &types.AttributeValueMemberS{Value: lastSK},
				}
			}

			pagedResult, fetchErr := service.ListUserRecipesByTagPaginated(
				ctx,
				userToken.Id,
				tagFilter,
				int32(limit),
				exclusiveStartKey,
			)
			if fetchErr != nil {
				return response.BadRequest("Failed to fetch recipes: " + fetchErr.Error())
			}

			nextLastPK, nextLastSK := "", ""
			if pagedResult.LastEvaluatedKey != nil {
				if pkAttr, ok := pagedResult.LastEvaluatedKey["PK"]; ok {
					if pkMember, ok := pkAttr.(*types.AttributeValueMemberS); ok {
						nextLastPK = pkMember.Value
					}
				}
				if skAttr, ok := pagedResult.LastEvaluatedKey["SK"]; ok {
					if skMember, ok := skAttr.(*types.AttributeValueMemberS); ok {
						nextLastSK = skMember.Value
					}
				}
			}

			pagedResponse := map[string]interface{}{
				"recipes": pagedResult.Recipes,
				"nextPK":  nextLastPK,
				"nextSK":  nextLastSK,
			}

			return response.Success(pagedResponse)
			// --- END OLD ENDPOINT ---

		} else {
			// --- GET (SINGLE READ) ---
			if userToken.Id == "" {
				return response.BadRequest("Fetching a specific recipe requires authentication.")
			}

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

	// --- DELETE --- //
	if req.HTTPMethod == "DELETE" {
		if recipeID == "" {
			return response.BadRequest("DELETE requires a recipe ID in the path.")
		}
		if userToken.Id == "" {
			return response.BadRequest("DELETE requires authentication.")
		}

		err := service.DeleteRecipe(ctx, recipeID, userToken.Id)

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
