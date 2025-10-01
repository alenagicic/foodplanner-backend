package model

type AuthModel struct {
	Id          string `json:"id"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	Created     string `json:"created"`
	LastUpdated string `json:"lastUpdated"`
	Image       string `json:"image"`
}
