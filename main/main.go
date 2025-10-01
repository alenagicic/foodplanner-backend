package main

import (
	"context"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
)

func authHandler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	// Your auth logic here
	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Body:       "Auth Handler Response",
	}, nil
}

func recipeHandler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	// Your recipe logic here
	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Body:       "Recipe Handler Response",
	}, nil
}

func handler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	path := strings.ToLower(req.Path)

	if strings.HasPrefix(path, "/auth") {
		return authHandler(ctx, req)
	}

	if strings.HasPrefix(path, "/recipe") {
		return recipeHandler(ctx, req)
	}

	return events.APIGatewayProxyResponse{
		StatusCode: 404,
		Body:       "Not Found",
	}, nil
}

func main() {
	lambda.Start(handler)
}
