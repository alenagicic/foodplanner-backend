package s3

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var s3PresignClient *s3.PresignClient
var imageBucketName string

func initS3(ctx context.Context) error {
	if s3PresignClient != nil {
		return nil
	}

	imageBucketName = "foodplanner-backend-images-392670749331"
	if imageBucketName == "" {
		return errors.New("environment variable IMAGE_BUCKET_NAME is not set")
	}

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return fmt.Errorf("failed to load AWS config: %w", err)
	}

	s3Client := s3.NewFromConfig(cfg)

	s3PresignClient = s3.NewPresignClient(s3Client, func(options *s3.PresignOptions) {
		options.Expires = 5 * time.Minute
	})

	return nil
}

func GetPresignedUploadURL(ctx context.Context, fileName string, contentType string) (string, error) {
	if err := initS3(ctx); err != nil {
		return "", fmt.Errorf("S3 initialization failed: %w", err)
	}

	presignedURLRequest, err := s3PresignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(imageBucketName),
		Key:         aws.String(fileName),
		ContentType: aws.String(contentType),
	})

	if err != nil {
		return "", fmt.Errorf("failed to presign URL for put operation: %w", err)
	}

	return presignedURLRequest.URL, nil
}
