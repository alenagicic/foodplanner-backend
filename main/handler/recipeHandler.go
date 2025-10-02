package handler

import (
	"context"
	"encoding/json"
	"main/main/model"
	"main/main/response"
	"main/main/service"
	"strings"

	"github.com/aws/aws-lambda-go/events"
)

func RecipeHandler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	userToken, err := service.CheckToken(req)
	if err != nil {
		return response.BadRequest("token validation failed")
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
			return response.BadRequest("GET requires a recipe ID for retrieval.")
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
