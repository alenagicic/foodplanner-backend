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

func AuthHandler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	userID := req.PathParameters["id"]
	body := req.Body

	if req.HTTPMethod == "GET" {
		if userID == "" {
			return response.BadRequest("GET requires a user ID for retrieval.")
		}

		user, err := service.GetUser(ctx, userID)
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				return response.NotFound("User not found.")
			}
			return response.BadRequest("Failed to grab user: " + err.Error())
		}
		return response.Success(user)
	}

	if req.HTTPMethod == "POST" {
		var authModel model.AuthModel

		if err := json.Unmarshal([]byte(body), &authModel); err != nil {
			return response.BadRequest("Invalid request body format.")
		}

		user, err := service.AddUser(ctx, authModel)
		if err != nil {
			return response.BadRequest("Failed to add user: " + err.Error())
		}
		return response.Success(user)
	}

	if req.HTTPMethod == "PUT" {
		if userID == "" {
			return response.BadRequest("PUT requires a user ID in the path.")
		}

		var authModel model.AuthModel

		if err := json.Unmarshal([]byte(body), &authModel); err != nil {
			return response.BadRequest("Invalid request body format.")
		}

		authModel.Id = userID

		user, err := service.UpdateUser(ctx, authModel)
		if err != nil {
			return response.BadRequest("Failed to update user: " + err.Error())
		}
		return response.Success(user)
	}

	if req.HTTPMethod == "DELETE" {
		if userID == "" {
			return response.BadRequest("DELETE requires a user ID in the path.")
		}

		err := service.DeleteUser(ctx, userID)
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
