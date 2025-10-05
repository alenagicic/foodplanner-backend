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
	Type string `json:"type"` // e.g. "text"
	Text string `json:"text"`
}

type Message struct {
	Role    string           `json:"role"`    // e.g. "user"
	Content []MessageContent `json:"content"` // array of text chunks
}

type DeepSeekRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int32     `json:"max_tokens"`
	Temperature float32   `json:"temperature"`
}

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

type DeepSeekChatCompletionResponse struct {
	ID      string `json:"id"`
	Choices []struct {
		Index   int `json:"index"`
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Model string `json:"model"`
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

	var resp DeepSeekChatCompletionResponse
	if err := json.Unmarshal(output.Body, &resp); err != nil {
		return "", fmt.Errorf("failed to unmarshal response body: %w", err)
	}

	if len(resp.Choices) > 0 && resp.Choices[0].Message.Content != "" {
		return resp.Choices[0].Message.Content, nil
	}

	return "", errors.New("model returned no valid text content in chat completion format")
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

func GenerateBeautifiedHTMLPrompt(rawBody string) string {
	return fmt.Sprintf(`You are a strict HTML cleanup assistant.

Your ONLY job is to take messy recipe content and return a clean HTML fragment. You MUST follow the rules below EXACTLY:

- STRUCTURE ONLY: Use only structural tags: <h1>, <h2>, <ul>, <ol>, <li>, <p>
- DO NOT add any styling, CSS classes, or inline styles.
- DO NOT include <html>, <head>, <body>, or <!DOCTYPE html>.
- DO NOT add any text that is not in the input.
- DO NOT wrap the output in Markdown, code blocks (e.g., %s), or explain anything.

Your output must be a valid, pure HTML fragment, and NOTHING else.

INPUT TO CLEAN:
%s
`, "`"+"``", rawBody)
}
