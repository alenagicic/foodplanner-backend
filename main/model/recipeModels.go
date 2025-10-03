package model

type RecipeModel struct {
	Id         string            `json:"id" dynamodbav:"id"`
	Username   string            `json:"username" dynamodbav:"username"`
	Bodyrecipe string            `json:"bodyrecipe" dynamodbav:"bodyrecipe"`
	Tag        map[string]string `json:"tag" dynamodbav:"tag"`
}
