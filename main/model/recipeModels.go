package model

type RecipeModel struct {
	Id         string   `json:"id" dynamodbav:"id"`
	Title      string   `json:"title" dynamodbav:"title"`
	Username   string   `json:"username" dynamodbav:"username"`
	Bodyrecipe string   `json:"bodyrecipe" dynamodbav:"bodyrecipe"`
	Tag        []string `json:"tag" dynamodbav:"tag"`
	Image      []string `json:"imageUrls" dynamodbav:"imageUrls"`
	Created    string   `json:"created" dynamodbav:"created"`

	// PK: USER#[Username]
	PK string `json:"-" dynamodbav:"PK"`
	// SK: TAG#[TagName]#[Id]
	SK string `json:"-" dynamodbav:"SK"`
}

