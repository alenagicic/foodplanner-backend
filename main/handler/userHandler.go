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

func UserHandler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	userToken, err := service.CheckToken(req)
	if err != nil {
		return response.BadRequest("token validation failed")
	}

	body := req.Body

	if req.HTTPMethod == "GET" {

		user, err := service.GetUser(ctx, userToken.Username)
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				return response.NotFound("User not found.")
			}
			return response.BadRequest("Failed to grab user: " + err.Error())
		}
		return response.Success(user)
	}

	if req.HTTPMethod == "POST" {
		var UserModel model.UserModel

		if err := json.Unmarshal([]byte(body), &UserModel); err != nil {
			return response.BadRequest("Invalid request body format.")
		}

		user, err := service.AddUser(ctx, UserModel)
		if err != nil {
			return response.BadRequest("Failed to add user: " + err.Error())
		}
		return response.Success(user)
	}

	if req.HTTPMethod == "PUT" {

		var UserModel model.UserModel

		UserModel.Id = userToken.Id
		UserModel.Username = userToken.Username

		if err := json.Unmarshal([]byte(body), &UserModel); err != nil {
			return response.BadRequest("Invalid request body format.")
		}

		user, err := service.UpdateUser(ctx, UserModel)
		if err != nil {
			return response.BadRequest("Failed to update user: " + err.Error())
		}
		return response.Success(user)
	}

	if req.HTTPMethod == "DELETE" {

		err := service.DeleteUser(ctx, userToken.Username)
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				return response.NotFound("User not found for deletion.")
			}
			return response.BadRequest("Failed to delete user: " + err.Error())
		}

		return response.Success(nil)
	}

	return response.BadRequest("Endpoint does not exist or is not supported with the current path.")
}
