package service

import (
	"context"
	"errors"
	"log"
	"main/main/model"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func SigninUser(ctx context.Context, incoming model.AuthModel) (string, error) {

	lookUp, err := GetUser(ctx, incoming.Username)
	if err != nil {
		return "", errors.New("failed to retrieve user, does user exist?")
	}

	err = CheckPasswordHash(incoming.Password, lookUp.Password)
	if err != nil {
		return "", errors.New("passwords do not match")
	}

	token, err := GenerateJWTToken(lookUp.Id, lookUp.Username)
	if err != nil {
		return "", errors.New("failed to generate jwt token")
	}

	return token, nil
}

func SignupUser(ctx context.Context, incoming model.AuthModel) (string, error) {

	_, err := GetUser(ctx, incoming.Username)
	if err == nil {
		return "", errors.New("user already exists")
	}

	resultHash, err := HashPassword(incoming.Password)
	if err != nil {
		return "", errors.New("failed to hash password")
	}

	userModel := model.UserModel{
		Username: incoming.Username,
		Password: resultHash,
	}

	res, err := AddUser(ctx, userModel)
	if err != nil {
		return "", errors.New("failed to add user")
	}

	token, err := GenerateJWTToken(res.Id, res.Username)
	if err != nil {
		return "", errors.New("failed to generate token, user added.")
	}

	return token, nil
}

func CheckToken(req events.APIGatewayProxyRequest) (model.UserModel, error) {

	authHeader, ok := req.Headers["Authorization"]
	if !ok || !strings.HasPrefix(authHeader, "Bearer ") {
		log.Printf("Failed to extract auth token")
		return model.UserModel{}, errors.New("failed to extract token")
	}

	tokenString := strings.TrimPrefix(authHeader, "Bearer ")

	userClaims, err := ValidateToken(tokenString)
	if err != nil {
		log.Printf("Failed to validate token")
		return model.UserModel{}, errors.New("token failed validation")
	}

	user := model.UserModel{Id: userClaims.ID, Username: userClaims.Username}

	return user, nil

}

// --------------------- Helpers ---------------------- //
var jwtSecret = []byte("foodplanner-backend-secure-jwt-key")

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", errors.New("failed to hash password: " + err.Error())
	}
	return string(bytes), nil
}

func CheckPasswordHash(password, hash string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return errors.New("invalid password")
		}
		return errors.New("error checking password hash: " + err.Error())
	}
	return nil
}

func GenerateJWTToken(userID string, username string) (string, error) {
	expirationTime := time.Now().Add(24 * time.Hour)

	claims := model.AuthClaims{
		ID:       userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "foodplanner-backend",
			Subject:   userID,
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", errors.New("failed to sign JWT token: " + err.Error())
	}

	return tokenString, nil
}

func ValidateToken(tokenString string) (*model.AuthClaims, error) {

	claims := &model.AuthClaims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {

		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}

		return jwtSecret, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, errors.New("token expired")
		}
		if errors.Is(err, jwt.ErrTokenMalformed) {
			return nil, errors.New("token malformed")
		}

		return nil, errors.New("invalid token: " + err.Error())
	}

	if !token.Valid {
		return nil, errors.New("token validation failed")
	}

	return claims, nil
}
