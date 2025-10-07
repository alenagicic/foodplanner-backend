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

	// testRecipe := model.RecipeModel{
	// 	Title:      "Spicy Go Goulash",
	// 	Username:   "testuser-123",
	// 	Bodyrecipe: "A delicious, concurrent goulash recipe.",
	// 	Tag:        []string{"spicy", "goulash", "golang"},
	// 	Image:      []string{"url1", "url2"},
	// }

	// bodyBytes, err := json.Marshal(testRecipe)
	// if err != nil {
	// 	fmt.Println("Error marshaling recipe body:", err)
	// 	return
	// }
	// simulatedBody := string(bodyBytes)

	// simulatedEvent := events.APIGatewayProxyRequest{
	// 	HTTPMethod: "POST",
	// 	Path:       "/recipe",
	// 	Body:       simulatedBody,
	// 	Headers: map[string]string{ // <-- Refactored to correctly define the map[string]string
	// 		"Authorization": "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpZCI6ImI4YWVhY2IxLTlhMjAtNDY1OC1hMjBjLTBkMjVkNzk0MDA3MCIsInVzZXJuYW1lIjoiYWxlbmFnaWNpY0BnbWFpbC5jb20iLCJpc3MiOiJmb29kcGxhbm5lci1iYWNrZW5kIiwic3ViIjoiYjhhZWFjYjEtOWEyMC00NjU4LWEyMGMtMGQyNWQ3OTQwMDcwIiwiZXhwIjoxNzU5ODY3NTg2LCJpYXQiOjE3NTk3ODExODZ9.Ha-U4EnAVM48iLb0mSHUf3mJPmszE131YtMmCuMWcks",
	// 	},
	// }

	// ctx := context.Background()
	// response, err := mainHandler(ctx, simulatedEvent)

	// if err != nil {
	// 	fmt.Println("Error:", err)
	// } else {
	// 	fmt.Printf("Response Status: %d\n", response.StatusCode)
	// 	fmt.Println("Response Body:", response.Body)
	// }
}
