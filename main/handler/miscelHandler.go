package handler

import (
	"context"
	"fmt"
	"main/main/adapter/s3"
	"main/main/response"
	"net/http"
	"strings"

	"github.com/aws/aws-lambda-go/events"
)

type PresignedUrlResponse struct {
	UploadUrl string `json:"uploadUrl"`
	Key       string `json:"key"`
	Bucket    string `json:"bucket"`
}

func isAllowedImageContentType(ct string) bool {
	lowerCt := strings.ToLower(ct)
	switch lowerCt {
	case "image/jpeg", "image/jpg", "image/png", "image/gif", "image/webp":
		return true
	default:
		return false
	}
}

func MiscelHandler(ctx context.Context, event events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	if event.HTTPMethod != http.MethodGet {
		return response.BadRequest("Method not allowed. Use GET method.")
	}

	params := event.QueryStringParameters
	if params == nil {
		return response.BadRequest("Missing query parameters. 'fileName' is required.")
	}

	fileName := params["fileName"]
	contentType := params["contentType"]

	if strings.TrimSpace(fileName) == "" {
		return response.BadRequest("fileName query parameter is required.")
	}

	if strings.TrimSpace(contentType) == "" || !isAllowedImageContentType(contentType) {
		contentType = "image/jpeg"
	}

	contentType = strings.ToLower(contentType)

	uploadUrl, err := s3.GetPresignedUploadURL(ctx, fileName, contentType)
	if err != nil {
		return response.BadRequest(fmt.Sprintf("Failed to generate presigned URL: %v", err))
	}

	bucketName := "foodplanner-backend-images-392670749331"

	payload := PresignedUrlResponse{
		UploadUrl: uploadUrl,
		Key:       fileName,
		Bucket:    bucketName,
	}

	return response.Success(payload)
}
