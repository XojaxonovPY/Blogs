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
	"gorm.io/gorm"
)

type AuthHandler struct {
	BaseHandler
	RDB          *redis.Client
	TokenService *service.TokenService
	EmailService *service.EmailService
}

func NewAuthHandler(
	base *BaseHandler, rdb *redis.Client, tokenService *service.TokenService,
	emailService *service.EmailService) *AuthHandler {
	return &AuthHandler{
		BaseHandler:  *base,
		RDB:          rdb,
		TokenService: tokenService,
		EmailService: emailService,
	}
}

// VerifyCodeHandler godoc
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body schema.RegisterSchema true "Body"
// @Success      200 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router       /api/v1/send/verify/code [post]
func (h *AuthHandler) VerifyCodeHandler(c *gin.Context) {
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
	data, err := json.Marshal(newUser)
	if err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Failed to serialize user"})
		return
	}
	code, err := service.GenerateCode()
	if err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Failed to generate code"})
		return
	}
	if err = h.RDB.Set(ctx, code, data, time.Minute*5).Err(); err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Failed to save code"})
		return
	}
	go h.EmailService.SendVerificationCode(newUser.Email, code)
	message := fmt.Sprintf("Verification code sent this email:%s", newUser.Email)
	c.JSON(http.StatusOK, gin.H{"status": true, "message": message})
}

// RegisterHandler godoc
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body schema.VerifyCodeSchema true "Body"
// @Success      201 {object} schema.UserResponseSchema
// @Failure      404 {object} schema.MessageResponseSchema
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      409 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router       /api/v1/register [post]
func (h *AuthHandler) RegisterHandler(c *gin.Context) {
	payload := schema.VerifyCodeSchema{}
	ctx := c.Request.Context()
	if err := c.ShouldBindJSON(&payload); err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": err.Error()})
		return
	}
	val, err := h.RDB.Get(ctx, payload.Code).Bytes()
	if err != nil {
		slog.Error(err.Error())
		if errors.Is(err, redis.Nil) {
			c.JSON(http.StatusNotFound, gin.H{"status": false, "message": "Code not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Failed to verify code"})
		return
	}
	user := &db.User{}
	if err := json.Unmarshal(val, user); err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Error parsing datas"})
		return
	}
	if err := h.DB.Create(user).Error; err != nil {
		slog.Error(err.Error())
		_ = c.Error(err)
		return
	}
	response := &schema.UserResponseSchema{
		Id:        user.Id,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     user.Email,
		Username:  user.Username,
		Role:      string(user.Role),
	}
	h.RDB.Del(ctx, payload.Code)
	c.JSON(http.StatusCreated, response)
}

func checkSessionUser(c *gin.Context, userID uint, updateAt time.Time, base *gorm.DB) (int, *gin.H) {
	sessions := &[]db.Session{}
	if err := base.Find(sessions).Error; err != nil {
		slog.Error(err.Error())
		return http.StatusInternalServerError, &gin.H{"status": false, "message": "Failed to find sessions"}
	}
	if len(*sessions) >= 3 {
		return http.StatusBadRequest, &gin.H{"status": false, "message": "Sessions is more than three sessions"}
	}
	ip := c.ClientIP()
	deviceName := c.GetHeader("User-Agent")
	session := &db.Session{UserId: userID, IPAddress: ip, DeviceName: deviceName, LastLogin: updateAt}
	if err := base.Where("device_name=?", deviceName).Find(session).Error; err != nil {
		err := base.Create(session).Error
		if err != nil {
			slog.Error(err.Error())
			return http.StatusInternalServerError, &gin.H{"status": false, "message": "Failed to create session"}
		}
	}
	return 0, nil
}

// LoginHandler godoc
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body schema.LoginSchema true "Body"
// @Success      200 {object} schema.TokenResponseSchema
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Failure      404 {object} schema.MessageResponseSchema
// @Router       /api/v1/login [post]
func (h *AuthHandler) LoginHandler(c *gin.Context) {
	payload := schema.LoginSchema{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": err.Error()})
		return
	}
	user := &db.User{}
	if err := h.DB.Select("id", "password").Where("email=?", payload.Email).First(user).Error; err != nil {
		slog.Error(err.Error())
		_ = c.Error(err)
		return
	}
	match, err := service.CheckPassword(payload.Password, user.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Server cannot check password"})
		return
	}
	if !match {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "Password is incorrect"})
		return
	}
	accessToken, err := h.TokenService.CreateAccessToken(user.Id)
	if err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Failed to generate token"})
		return
	}
	refreshToken, err := h.TokenService.CreateRefreshToken(user.Id)
	if err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Failed to generate token"})
		return
	}
	updatedAt := time.Now().UTC()
	statusCode, message := checkSessionUser(c, user.Id, updatedAt, h.DB)
	if statusCode != 0 && message != nil {
		c.JSON(statusCode, message)
		return
	}
	if err := h.BaseHandler.DB.Model(user).Updates(db.User{LastLogin: &updatedAt}).Error; err != nil {
		_ = c.Error(err)
		return
	}
	response := &schema.TokenResponseSchema{AccessToken: accessToken, RefreshToken: refreshToken, Type: "Bearer"}
	c.JSON(http.StatusOK, response)
}
