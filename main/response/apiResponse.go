package response

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

func JSON(status int, body interface{}) (events.APIGatewayProxyResponse, error) {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return Error(http.StatusInternalServerError, "failed to marshal response")
	}

	return events.APIGatewayProxyResponse{
		StatusCode: status,
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body: string(jsonBody),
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
		Headers:    map[string]string{},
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
	fmt.Println("Internal error:", err) // Logs the actual error
	return Error(http.StatusInternalServerError, "internal server error")
}
