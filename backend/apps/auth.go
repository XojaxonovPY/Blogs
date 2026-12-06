package apps

import (
	"backend/db"
	"backend/schema"
	"backend/service"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// VerifyCodeHandler godoc
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body schema.RegisterSchema true "Body"
// @Success      200 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /api/v1/register [post]
// @Router       /api/v1/send/verify/code [post]
func VerifyCodeHandler(c *gin.Context) {
	var payload schema.RegisterSchema
	ctx := c.Request.Context()
	if err := c.ShouldBindJSON(&payload); err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": err.Error()})
		return
	}
	hashPassword, err := service.GeneratePassword(payload.Password)
	if err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Failed to generate password"})
		return
	}
	newUser := &db.User{
		FirstName: payload.FirstName,
		LastName:  payload.LastName,
		Email:     payload.Email,
		Password:  hashPassword,
		Username:  payload.Username,
	}
	data, _ := json.Marshal(newUser)
	code, err := service.GenerateCode()
	if err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Failed to generate code"})
		return
	}
	go service.SendVerificationCode(newUser.Email, code)
	err = service.RDB.Set(ctx, code, data, time.Minute*5).Err()
	if err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Failed to save code"})
	}
	message := fmt.Sprintf("Verification code sent this email:%s", newUser.Email)
	c.JSON(http.StatusOK, gin.H{"status": true, "message": message})
}

// RegisterHandler godoc
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body schema.VerifyCodeSchema true "Body"
// @Success      201 {object} db.User
// @Failure      404 {object} map[string]string
// @Failure      400 {object} map[string]string
// @Failure      409 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Router       /api/v1/register [post]
func RegisterHandler(c *gin.Context) {
	var payload schema.VerifyCodeSchema
	ctx := c.Request.Context()
	if err := c.ShouldBindJSON(&payload); err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": err.Error()})
		return
	}
	val, err := service.RDB.Get(ctx, payload.Code).Bytes()
	user := &db.User{}
	if errors.Is(err, redis.Nil) {
		slog.Error(err.Error())
		c.JSON(http.StatusNotFound, gin.H{"status": false, "message": "Code not found"})
		return
	}
	if err := json.Unmarshal(val, user); err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Error parsing datas"})
		return
	}
	if err := db.DB.Create(user).Error; err != nil {
		slog.Error(err.Error())
		_ = c.Error(err)
		return
	}
	service.RDB.Del(ctx, payload.Code)
	c.JSON(http.StatusCreated, user)
}

// LoginHandler godoc
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body schema.LoginSchema true "Body"
// @Success      200 {object} schema.LoginResponseSchema
// @Failure      400 {object} map[string]string
// @Failure      500 {object} map[string]string
// @Failure      404 {object} map[string]string
// @Router       /api/v1/login [post]
func LoginHandler(c *gin.Context) {
	var payload schema.LoginSchema
	if err := c.ShouldBindJSON(&payload); err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": err.Error()})
	}
	user := &db.User{}
	if err := db.DB.Select("id", "password").Where("email=?", payload.Email).First(user).Error; err != nil {
		slog.Error(err.Error())
		_ = c.Error(err)
		return
	}
	match, err := service.CheckPassword(payload.Password, user.Password)
	if match && err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "Password is incorrect"})
		return
	}
	accessToken, err := service.CreateAccessToken(user.Id)
	refreshToken, err := service.CreateRefreshToken(user.Id)
	if err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Failed to generate token"})
		return
	}
	response := &schema.LoginResponseSchema{AccessToken: accessToken, RefreshToken: refreshToken, Type: "Bearer"}
	c.JSON(http.StatusOK, response)
}
