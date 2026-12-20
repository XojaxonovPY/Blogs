package service

import (
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenService struct {
	secretKey        []byte
	accessTokenTime  int
	refreshTokenTime int
}

func NewTokenService(secretKey string, accessTokenTime, refreshTokenTime int) *TokenService {
	return &TokenService{
		secretKey:        []byte(secretKey),
		accessTokenTime:  accessTokenTime,
		refreshTokenTime: refreshTokenTime,
	}
}

type CustomClaims struct {
	UserID uint `json:"user_id"`
	jwt.RegisteredClaims
}

func (s *TokenService) CreateToken(userID uint, expireTime int) (string, error) {
	claims := CustomClaims{
		UserID:    userID,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(expireTime) * 24 * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secretKey)
}

func (s *TokenService) CreateAccessToken(userID uint) (string, error) {
	return s.CreateToken(userID, s.accessTokenTime)
}

func (s *TokenService) CreateRefreshToken(userID uint) (string, error) {
	return s.CreateToken(userID, s.refreshTokenTime)
}

func (s *TokenService) getSigningToken(token *jwt.Token) (any, error) {
	if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {

		err := fmt.Sprintf("unexpected signature algorithm: %v", token.Header["alg"])
		slog.Error(err)
		return nil, errors.New(err)
	}
	return s.secretKey, nil
}

func (s *TokenService) VerifyToken(tokenString string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, s.getSigningToken)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			slog.Error(err.Error())
			return nil, errors.New("token expired")
		}
		slog.Error(err.Error())
		return nil, err
	}

	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("unusable token")
}
