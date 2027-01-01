package middleware

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func ValidateIdParam(paramName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param(paramName), 10, 64)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{
				"status":  false,
				"message": "Pk should be integer number",
			})
			return
		}
		c.Set(paramName, uint(id))
		c.Next()
	}
}
