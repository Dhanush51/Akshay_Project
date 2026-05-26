package utils

import (
	"errors"
	"log"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func GetJWTSecret() ([]byte, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		if gin.Mode() == gin.ReleaseMode {
			return nil, errors.New("JWT_SECRET is required in release mode")
		}
		secret = "dev_only_change_me_32_chars_minimum"
	}
	if len(secret) < 32 {
		if gin.Mode() == gin.ReleaseMode {
			return nil, errors.New("JWT_SECRET must be at least 32 characters")
		}
		log.Println("WARNING: JWT_SECRET should be at least 32 characters; using weak local development secret")
	}
	return []byte(secret), nil
}

func GenerateToken(userID uint, email string, role string) (string, error) {
	secret, err := GetJWTSecret()
	if err != nil {
		return "", err
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"email":   strings.ToLower(strings.TrimSpace(email)),
		"role":    role,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
		"iat":     time.Now().Unix(),
	})

	return token.SignedString(secret)
}

func ValidateToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return GetJWTSecret()
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}
