package main

import (
	"context"
	"encoding/json"
	"fmt"
	"main/main/model"
	"main/main/response"
	"strings"

	"github.com/aws/aws-lambda-go/events"

	"main/main/handler"
)

func mainHandler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	path := strings.ToLower(req.Path)

	if strings.HasPrefix(path, "/user") {
		return handler.UserHandler(ctx, req)
	}

	if strings.HasPrefix(path, "/recipe") {
		return handler.RecipeHandler(ctx, req)
	}

	if strings.HasPrefix(path, "/auth") {
		return handler.AuthHandler(ctx, req)
	}

	return response.BadRequest("Path did not match any known path")
}

func main() {

	testRecipe := model.RecipeModel{
		Id:          "test-123",
		Username:    "local_debugger",
		Title:       "Local Debug Recipe",
		Description: "Simulated POST request.",
		Content:     "Step 1: Debug.",
		Tag:         map[string]string{"type": "local", "status": "new"},
		Image:       map[string]string{"url": "local_image.jpg"},
	}

	bodyBytes, err := json.Marshal(testRecipe)
	if err != nil {
		fmt.Println("Error marshaling recipe:", err)
		return
	}

	simulatedEvent := events.APIGatewayProxyRequest{
		HTTPMethod: "GET",
		Path:       "/recipe",
		PathParameters: map[string]string{
			"id": "local_debugger",
		},
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body:     string(bodyBytes),
		Resource: "/recipe",
	}

	ctx := context.Background()
	response, err := mainHandler(ctx, simulatedEvent)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Status Code:", response.StatusCode)
		fmt.Println("Response Body:", response.Body)
	}
}
