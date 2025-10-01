package model

type RecipeModel struct {
	Id          string            `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Content     string            `json:"content"`
	Tag         map[string]string `json:"tag"`
	Image       map[string]string `json:"image"`
}
