package response

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

const allowOrigin = "https://alenagicic.github.io/matabas-frontend/"

var corsHeaders = map[string]string{
	"Access-Control-Allow-Origin":  allowOrigin,
	"Access-Control-Allow-Methods": "GET, POST, PUT, DELETE, OPTIONS",
	"Access-Control-Allow-Headers": "Content-Type,X-Amz-Date,Authorization,X-Api-Key,X-Amz-Security-Token,X-Amz-User-Agent",
	"Access-Control-Max-Age":       "86400",
}

func applyCORSHeaders(baseHeaders map[string]string) map[string]string {
	baseHeaders["Access-Control-Allow-Origin"] = allowOrigin
	return baseHeaders
}

func Options() (events.APIGatewayProxyResponse, error) {
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Headers:    corsHeaders,
		Body:       "",
	}, nil
}

func JSON(status int, body interface{}) (events.APIGatewayProxyResponse, error) {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return Error(http.StatusInternalServerError, "failed to marshal response")
	}

	headers := map[string]string{
		"Content-Type": "application/json",
	}

	return events.APIGatewayProxyResponse{
		StatusCode: status,
		Headers:    applyCORSHeaders(headers),
		Body:       string(jsonBody),
	}, nil
}

func Success(body interface{}) (events.APIGatewayProxyResponse, error) {
	return JSON(http.StatusOK, body)
}

func Created(body interface{}) (events.APIGatewayProxyResponse, error) {
	return JSON(http.StatusCreated, body)
}

func NoContent() (events.APIGatewayProxyResponse, error) {
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusNoContent,
		Headers:    applyCORSHeaders(map[string]string{}),
		Body:       "",
	}, nil
}

func Error(status int, message string) (events.APIGatewayProxyResponse, error) {
	return JSON(status, map[string]string{
		"error": message,
	})
}

func BadRequest(message string) (events.APIGatewayProxyResponse, error) {
	return Error(http.StatusBadRequest, message)
}

func NotFound(message string) (events.APIGatewayProxyResponse, error) {
	return Error(http.StatusNotFound, message)
}

func InternalError(err error) (events.APIGatewayProxyResponse, error) {
	fmt.Println("Internal error:", err)
	return Error(http.StatusInternalServerError, "internal server error")
}
