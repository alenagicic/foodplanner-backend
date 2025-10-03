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

// MessageContent represents a single content element in a message
type MessageContent struct {
	Type string `json:"type"` // e.g. "text"
	Text string `json:"text"`
}

// Message represents a chat message with a role and content array
type Message struct {
	Role    string           `json:"role"`    // e.g. "user"
	Content []MessageContent `json:"content"` // array of text chunks
}

// DeepSeekRequest is the request structure for the DeepSeek model
type DeepSeekRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int32     `json:"max_tokens"`
	Temperature float32   `json:"temperature"`
}

// DeepSeekResponse matches the expected response structure
type DeepSeekResponse struct {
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
	DefaultModelID     = "deepseek.v3-v1:0"
	Region             = "eu-north-1"
	DefaultMaxTokens   = 500
	DefaultTemperature = 0.1
)

func GenerateTextFromPrompt(ctx context.Context, prompt string) (string, error) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(Region))
	if err != nil {
		return "", fmt.Errorf("failed to load AWS configuration: %w", err)
	}

	brClient := bedrockruntime.NewFromConfig(cfg)
	log.Println("Bedrock Runtime client configured.")

	req := DeepSeekRequest{
		Model: DefaultModelID,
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

	requestBody, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request body: %w", err)
	}

	output, err := brClient.InvokeModel(ctx, &bedrockruntime.InvokeModelInput{
		ModelId:     aws.String(DefaultModelID),
		ContentType: aws.String("application/json"),
		Body:        requestBody,
	})

	log.Println(string(output.Body))

	if err != nil {
		return "", fmt.Errorf("bedrock InvokeModel failed: %w", err)
	}

	var resp DeepSeekResponse
	if err := json.Unmarshal(output.Body, &resp); err != nil {
		return "", fmt.Errorf("failed to unmarshal response body: %w", err)
	}

	if len(resp.Content) > 0 && resp.Content[0].Type == "text" {
		return resp.Content[0].Text, nil
	}

	return "", errors.New("model returned no valid text content")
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

const recipeExample = `{
  "title": "Kanelbullar med sockerlag",
  "description": "Ett recept på klassiska svenska kanelbullar med fyllning och sockerlag.",
  "content": "Blanda ihop alla ingredienser till fyllningen ... [mer text]",
  "tag": {
    "kategori": "bakverk",
    "svårighetsgrad": "medel"
  }
}`

func CombinePrompt(body string) string {
	return fmt.Sprintf(`You are an AI assistant specialized in extracting structured recipe data.

	Analyze the following input text carefully and return a plain text string of the recipe with clear formatting:
	- Use line breaks and indentation for readability.
	- Do NOT return JSON or markdown syntax.
	- Do NOT include explanations or extra text.
	- If any fields are missing, make reasonable guesses or leave empty lines.

	Input text:
	%s
	`, body)
}
