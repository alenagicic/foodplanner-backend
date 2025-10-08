package model

import "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

type RecipeModel struct {
	Id         string   `json:"Id" dynamodbav:"Id"`
	Title      string   `json:"title" dynamodbav:"title"`
	Username   string   `json:"Username" dynamodbav:"Username"`
	Bodyrecipe string   `json:"bodyrecipe" dynamodbav:"bodyrecipe"`
	Tag        []string `json:"tag" dynamodbav:"tag"`
	Image      []string `json:"imageUrls" dynamodbav:"imageUrls"`
	Created    string   `json:"created" dynamodbav:"created"`
}

type PaginatedRecipes struct {
	Recipes          []RecipeModel
	LastEvaluatedKey map[string]types.AttributeValue
}

type TagModel struct {
	TagUser   string `dynamodbav:"TagUser"`
	ArticleId string `dynamodbav:"ArticleId"`
	GsiPk     string `dynamodbav:"GsiPk"`
	GsiSk     string `dynamodbav:"GsiSk"`
}
