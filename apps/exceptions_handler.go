package apps

import (
	"backend/db"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			switch {
			case errors.Is(err, db.ErrNotFound):
				slog.Warn("StatusNotFound", slog.String("error", err.Error()))
				c.JSON(http.StatusNotFound, gin.H{"status": false, "message": err.Error()})
			case errors.Is(err, db.ErrDuplicate):
				slog.Warn("StatusConflict", slog.String("error", err.Error()))
				c.JSON(http.StatusConflict, gin.H{"status": false, "message": err.Error()})
			case errors.Is(err, db.ErrForeignKey), errors.Is(err, db.ErrInvalidInput):
				slog.Warn("StatusBadRequest", slog.String("error", err.Error()))
				c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": err.Error()})
			default:
				slog.Error("StatusInternalServerError", slog.String("error", err.Error()))
				c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Internal server error"})
			}
		}
	}
}
