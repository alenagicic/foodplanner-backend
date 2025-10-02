package handler

import (
	"context"
	"encoding/json"
	"main/main/model"
	"main/main/response"
	"main/main/service"

	"github.com/aws/aws-lambda-go/events"
)

func AuthHandler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	body := req.Body
	model := model.AuthModel{}

	if err := json.Unmarshal([]byte(body), &model); err != nil {
		return response.BadRequest("Invalid request body format.")
	}

	if req.HTTPMethod == "POST" && req.Path == "/auth/signin" {

		res, err := service.SigninUser(ctx, model)
		if err != nil {
			return response.BadRequest("Failed")
		}

		return response.Success(res)
	}

	if req.HTTPMethod == "POST" && req.Path == "/auth/signup" {
		res, err := service.SignupUser(ctx, model)
		if err != nil {
			return response.BadRequest("Failed")
		}

		return response.Success(res)
	}

	return response.Success("")
}
