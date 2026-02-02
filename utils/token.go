package utils

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var apiSecret = []byte("supersecretsigningkey") // In production, use env var

func GenerateToken(user_id uint) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"authorized": true,
		"user_id":    user_id,
		"exp":        time.Now().Add(time.Hour * 24).Unix(),
	})
	return token.SignedString(apiSecret)
}

func ValidateToken(tokenString string) (*jwt.Token, error) {
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return apiSecret, nil
	})
}
