package response

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

// Define allowed origins
var allowedOrigins = []string{
	"http://localhost:5173",
	"https://alenagicic.github.io/matabas-frontend/",
}

var baseCORSHeaders = map[string]string{
	"Access-Control-Allow-Methods": "GET, POST, PUT, DELETE, OPTIONS",
	"Access-Control-Allow-Headers": "Content-Type,X-Amz-Date,Authorization,X-Api-Key,X-Amz-Security-Token,X-Amz-User-Agent",
	"Access-Control-Max-Age":       "86400",
}

// isOriginAllowed checks if the request origin is in the allowed list.
func isOriginAllowed(requestOrigin string) (string, bool) {
	for _, ao := range allowedOrigins {
		if requestOrigin == ao {
			return ao, true
		}
	}
	return "", false
}

// applyCORSHeaders merges base headers with the dynamic Access-Control-Allow-Origin header.
func applyCORSHeaders(baseHeaders map[string]string, requestOrigin string) map[string]string {
	// Create a new map to avoid modifying the input map directly
	mergedHeaders := make(map[string]string, len(baseHeaders)+len(baseCORSHeaders))

	// Copy base headers
	for k, v := range baseHeaders {
		mergedHeaders[k] = v
	}

	// Copy base CORS headers (excluding ACAO which is dynamic)
	for k, v := range baseCORSHeaders {
		mergedHeaders[k] = v
	}

	// Dynamically set Access-Control-Allow-Origin
	if origin, ok := isOriginAllowed(requestOrigin); ok {
		mergedHeaders["Access-Control-Allow-Origin"] = origin
	}

	return mergedHeaders
}

// GetOriginFromRequest is a helper to safely extract the Origin header.
// NOTE: The handler calling these functions must pass the request object to determine origin.
func GetOriginFromRequest(request events.APIGatewayProxyRequest) string {
	// API Gateway usually forwards the client's Origin header in the Headers map
	return request.Headers["Origin"]
}

// Options handles CORS preflight requests. It requires the request origin.
func Options(requestOrigin string) (events.APIGatewayProxyResponse, error) {
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Headers:    applyCORSHeaders(map[string]string{}, requestOrigin),
		Body:       "",
	}, nil
}

// JSON returns a standard APIGatewayProxyResponse with application/json content type.
func JSON(status int, body interface{}, requestOrigin string) (events.APIGatewayProxyResponse, error) {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return Error(http.StatusInternalServerError, "failed to marshal response", requestOrigin)
	}

	headers := map[string]string{
		"Content-Type": "application/json",
	}

	return events.APIGatewayProxyResponse{
		StatusCode: status,
		Headers:    applyCORSHeaders(headers, requestOrigin),
		Body:       string(jsonBody),
	}, nil
}

// Success returns a 200 OK response.
func Success(body interface{}, requestOrigin string) (events.APIGatewayProxyResponse, error) {
	return JSON(http.StatusOK, body, requestOrigin)
}

// Created returns a 201 Created response.
func Created(body interface{}, requestOrigin string) (events.APIGatewayProxyResponse, error) {
	return JSON(http.StatusCreated, body, requestOrigin)
}

// NoContent returns a 204 No Content response.
func NoContent(requestOrigin string) (events.APIGatewayProxyResponse, error) {
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusNoContent,
		Headers:    applyCORSHeaders(map[string]string{}, requestOrigin),
		Body:       "",
	}, nil
}

// Error returns a JSON error response with a given status code and message.
func Error(status int, message string, requestOrigin string) (events.APIGatewayProxyResponse, error) {
	return JSON(status, map[string]string{
		"error": message,
	}, requestOrigin)
}

// BadRequest returns a 400 Bad Request error.
func BadRequest(message string, requestOrigin string) (events.APIGatewayProxyResponse, error) {
	return Error(http.StatusBadRequest, message, requestOrigin)
}

// NotFound returns a 404 Not Found error.
func NotFound(message string, requestOrigin string) (events.APIGatewayProxyResponse, error) {
	return Error(http.StatusNotFound, message, requestOrigin)
}

// InternalError logs the error and returns a 500 Internal Server Error response.
func InternalError(err error, requestOrigin string) (events.APIGatewayProxyResponse, error) {
	fmt.Println("Internal error:", err)
	return Error(http.StatusInternalServerError, "internal server error", requestOrigin)
}
