package handler

import (
	"context"
	"log"
	"main/main/response"
	"main/main/service"

	"github.com/aws/aws-lambda-go/events"
)

func TagSuggestionHandler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	userToken, err := service.CheckToken(req)
	if err != nil || userToken.Id == "" {
		return response.BadRequest("Authentication token is missing or invalid.")
	}
	userID := userToken.Id
	log.Printf("User: %s (ID: %s) | Method: %s | Path: %s", userToken.Username, userID, req.HTTPMethod, req.Path)

	if req.HTTPMethod != "GET" {
		return response.BadRequest("Failed to retrieve tags")
	}

	tagPrefix, ok := req.QueryStringParameters["prefix"]
	if !ok || tagPrefix == "" {
		return response.BadRequest("Missing required query parameter: 'prefix'.")
	}

	decodedPrefix := decodeQueryParam(tagPrefix)

	suggestions, fetchErr := service.GetTagSuggestions(
		ctx,
		userID,
		decodedPrefix,
	)

	if fetchErr != nil {
		return response.BadRequest("Failed to fetch tag suggestions: " + fetchErr.Error())
	}

	responseBody := map[string]interface{}{
		"suggestions": suggestions,
	}

	return response.Success(responseBody)
}
