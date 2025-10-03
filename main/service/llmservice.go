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

type MessageContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type Message struct {
	Role    string           `json:"role"`
	Content []MessageContent `json:"content"`
}

type Request struct {
	AnthropicVersion string    `json:"anthropic_version"`
	Messages         []Message `json:"messages"`
	MaxTokens        int32     `json:"max_tokens"`
	Temperature      float32   `json:"temperature"`
}

type Response struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Role    string `json:"role"`
	Model   string `json:"model"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	StopReason string `json:"stop_reason"`
}

const (
	DefaultModelID     = "amazon.titan-text-lite-v1"
	AnthropicVersion   = "bedrock-2023-05-31"
	DefaultMaxTokens   = 500
	DefaultTemperature = 0.1
)

func GenerateTextFromPrompt(ctx context.Context, prompt string) (string, error) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("eu-north-1"))
	if err != nil {
		return "", fmt.Errorf("failed to load AWS configuration: %w", err)
	}

	brClient := bedrockruntime.NewFromConfig(cfg)
	log.Println("Bedrock Runtime client configured.")

	claudeReq := Request{
		AnthropicVersion: AnthropicVersion,
		Messages: []Message{
			{
				Role: "user",
				Content: []MessageContent{
					{Type: "text", Text: prompt},
				},
			},
		},
		MaxTokens:   DefaultMaxTokens,
		Temperature: DefaultTemperature,
	}

	requestBody, err := json.Marshal(claudeReq)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request body: %w", err)
	}

	output, err := brClient.InvokeModel(ctx, &bedrockruntime.InvokeModelInput{
		ModelId:     aws.String(DefaultModelID),
		ContentType: aws.String("application/json"),
		Body:        requestBody,
	})

	if err != nil {
		return "", fmt.Errorf("bedrock InvokeModel failed: %w", err)
	}

	var claudeResp Response
	if err := json.Unmarshal(output.Body, &claudeResp); err != nil {
		return "", fmt.Errorf("failed to unmarshal response body: %w", err)
	}

	if len(claudeResp.Content) > 0 && claudeResp.Content[0].Type == "text" {
		return claudeResp.Content[0].Text, nil
	}

	return "", errors.New("model returned a response without valid text content")
}

const recipeSchema = `{
  "title": "string",
  "description": "string",
  "content": "string",
  "tag": {
    "key1": "value1",
    "key2": "value2"
  }
}`

func CombinePrompt(body string) string {

	return fmt.Sprintf(`You are an AI assistant that extracts recipe data. Analyze the provided input text and generate a JSON object that strictly follows this schema:%sOnly return valid JSON. If fields are missing in the input, make reasonable guesses to fill them in. Do not include explanations or markdown formatting. This is the body %s`, recipeSchema, body)

}
