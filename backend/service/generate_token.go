package service

import (
	"backend/core"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var secretKey string = core.LoadConfig().SecretKey
var AccessTokenTime int = core.LoadTokenTime().AccessTokenTime
var RefreshTokenTime int = core.LoadTokenTime().RefreshTokenTime

type CustomClaims struct {
	UserID uint `json:"user_id"`
	jwt.RegisteredClaims
}

func CreateToken(userID uint, expireTime int) (string, error) {
	claims := CustomClaims{
		UserID:    userID,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expireTime) * 24 * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secretKey))
}

func CreateAccessToken(userID uint) (string, error) {
	return CreateToken(userID, AccessTokenTime)
}

func CreateRefreshToken(userID uint) (string, error) {
	return CreateToken(userID, RefreshTokenTime)
}
func getSigningToken(token *jwt.Token) (any, error) {
	if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
		return nil, fmt.Errorf("kutilmagan imzo algoritmi: %v", token.Header["alg"])
	}
	return secretKey, nil
}

func VerifyToken(tokenString string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, getSigningToken)

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("yaroqsiz token")
}
