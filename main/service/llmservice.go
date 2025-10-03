package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
)

// DeepSeekRequest defines the input schema for DeepSeek model
type DeepSeekRequest struct {
	Input string `json:"input"`
}

// DeepSeekResponse defines the output schema from DeepSeek model
type DeepSeekResponse struct {
	Results []struct {
		Text string `json:"text"`
	} `json:"results"`
}

const (
	// Updated model ID for DeepSeek V3.1 in eu-north-1 region
	DefaultModelID = "deepseek.v3-v1:0"

	// Region for AWS Bedrock calls
	Region = "eu-north-1"
)

// GenerateTextFromPrompt sends a prompt to the DeepSeek model and returns the generated text
func GenerateTextFromPrompt(ctx context.Context, prompt string) (string, error) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(Region))
	if err != nil {
		return "", fmt.Errorf("failed to load AWS configuration: %w", err)
	}

	brClient := bedrockruntime.NewFromConfig(cfg)
	log.Println("Bedrock Runtime client configured.")

	// Create the request body for DeepSeek model
	req := DeepSeekRequest{
		Input: prompt,
	}

	requestBody, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Call the model
	output, err := brClient.InvokeModel(ctx, &bedrockruntime.InvokeModelInput{
		ModelId:     aws.String(DefaultModelID),
		ContentType: aws.String("application/json"),
		Body:        requestBody,
	})

	if err != nil {
		return "", fmt.Errorf("bedrock InvokeModel failed: %w", err)
	}

	// Parse response
	var resp DeepSeekResponse
	if err := json.Unmarshal(output.Body, &resp); err != nil {
		return "", fmt.Errorf("failed to unmarshal response body: %w", err)
	}

	if len(resp.Results) > 0 {
		return resp.Results[0].Text, nil
	}

	return "", errors.New("model returned no results")
}

// recipeSchema defines the JSON schema for extracting recipe data
const recipeSchema = `{
  "title": "string",
  "description": "string",
  "content": "string",
  "tag": {
    "key1": "value1",
    "key2": "value2"
  }
}`

// CombinePrompt creates a prompt that instructs the AI to extract recipe data
func CombinePrompt(body string) string {
	return fmt.Sprintf(`You are an AI assistant that extracts recipe data. Analyze the provided input text and generate a JSON object that strictly follows this schema:%s Only return valid JSON. If fields are missing in the input, make reasonable guesses to fill them in. Do not include explanations or markdown formatting. This is the body: %s`, recipeSchema, body)
}
