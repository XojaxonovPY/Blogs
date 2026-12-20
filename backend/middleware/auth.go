package middleware

import (
	"backend/service"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type Middleware struct {
	TokenService *service.TokenService
}

func NewMiddleware(tokenService *service.TokenService) *Middleware {
	return &Middleware{TokenService: tokenService}
}

func (m Middleware) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"status": false, "message": "token not found"})
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := m.TokenService.VerifyToken(tokenStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"status": false, "message": err.Error()})
			slog.Error("Token verification error: %v")
			return
		}

		c.Set("user_id", claims.UserID)
		c.Next()
	}
}
