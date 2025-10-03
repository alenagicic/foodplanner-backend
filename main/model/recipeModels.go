package model

type RecipeModel struct {
	Id          string            `json:"id" dynamodbav:"id"`
	Username    string            `json:"username" dynamodbav:"username"`
	Title       string            `json:"title" dynamodbav:"title"`
	Description string            `json:"description" dynamodbav:"description"`
	Content     string            `json:"content" dynamodbav:"content"`
	Tag         map[string]string `json:"tag" dynamodbav:"tag"`
}

type RecipeModelGen struct {
	Title       string            `json:"title" dynamodbav:"title"`
	Description string            `json:"description" dynamodbav:"description"`
	Content     string            `json:"content" dynamodbav:"content"`
	Tag         map[string]string `json:"tag" dynamodbav:"tag"`
}
