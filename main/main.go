package main

import (
	"context"
	"main/main/adapter/dynamo"
	"main/main/response"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"

	"main/main/handler"
)

func mainHandler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	path := strings.ToLower(req.Path)

	if req.HTTPMethod == "OPTIONS" {
		return response.Options()
	}

	if strings.HasPrefix(path, "/user") {
		return handler.UserHandler(ctx, req)
	}

	if strings.HasPrefix(path, "/recipe") || strings.HasPrefix(path, "/beautify") {
		return handler.RecipeHandler(ctx, req)
	}

	if strings.HasPrefix(path, "/tag/suggestions") {
		return handler.TagSuggestionHandler(ctx, req)
	}

	if strings.HasPrefix(path, "/auth") {
		return handler.AuthHandler(ctx, req)
	}

	if strings.HasPrefix(path, "/presigned") {
		return handler.MiscelHandler(ctx, req)
	}

	return response.BadRequest("Path did not match any known path")
}

func main() {

	if err := dynamo.Init(); err != nil {
		panic("Global DynamoDB initialization failed: " + err.Error())
	}

	lambda.Start(mainHandler)

}
