package model

import "github.com/golang-jwt/jwt/v5"

type AuthClaims struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

type AuthModel struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
