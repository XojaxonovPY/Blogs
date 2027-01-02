package apps

import (
	"backend/db"
	"backend/schema"
	"backend/service"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	BaseHandler
}

func NewUserHandler(base *BaseHandler) *UserHandler {
	return &UserHandler{BaseHandler: *base}
}

// GetUserHandler godoc
// @Tags         User
// @Produce      json
// @Security 	 BearerAuth
// @Success      200 {object} schema.UserResponseSchema
// @Failure      401 {object} schema.MessageResponseSchema
// @Failure      404 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /user [get]
func (u *UserHandler) GetUserHandler(c *gin.Context) {
	userId, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusNotFound, schema.MessageResponseSchema{
			Status: false, Message: "User id not found",
		})
		return
	}
	var userObj = &db.User{}
	if err := u.DBWithCtx(c).Where("id = ?", userId).First(userObj).Error; err != nil {
		_ = c.Error(err)
		return
	}
	userData := &schema.UserResponseSchema{
		Id:         userObj.Id,
		Username:   userObj.Username,
		Email:      userObj.Email,
		FirstName:  userObj.FirstName,
		LastName:   userObj.LastName,
		Bio:        userObj.Bio,
		Reputation: userObj.Reputation,
		Role:       string(userObj.Role),
	}
	c.JSON(http.StatusOK, userData)
}

// ChangePasswordHandler godoc
// @Tags         User
// @Accept 		 json
// @Produce      json
// @Param        request body schema.ChangePasswordSchema true "Body"
// @Security 	 BearerAuth
// @Success      200 {object} schema.MessageResponseSchema
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      401 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /change/password [post]
func (u *UserHandler) ChangePasswordHandler(c *gin.Context) {
	payload := schema.ChangePasswordSchema{}
	userId := c.MustGet("user_id")
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{
			Status: false, Message: err.Error(),
		})
		return
	}
	hashPassword, err := service.GeneratePassword(payload.NewPassword)
	if err != nil {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{
			Status: false, Message: "Error generating password",
		})
		return
	}
	user := &db.User{}
	if err := u.DBWithCtx(c).Where("id = ?", userId).First(user).Error; err != nil {
		_ = c.Error(err)
		return
	}
	match, err := service.CheckPassword(payload.OldPassword, user.Password)
	if err != nil {
		slog.Error(err.Error())
		c.JSON(
			http.StatusInternalServerError,
			schema.MessageResponseSchema{
				Status: false, Message: "Problem checking password",
			})
		return
	}
	if !match {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{
			Status: false, Message: "Password does not match",
		})
		return
	}
	if err := payload.ValidatePassword(); err != nil {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{
			Status: false, Message: err.Error(),
		})
		return
	}
	res := u.DBWithCtx(c).Model(user).Updates(db.User{Password: hashPassword})
	if res.Error != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, schema.MessageResponseSchema{Status: true, Message: "Password updated"})
}

// UpdateUserHandler godoc
// @Tags         User
// @Accept 		 json
// @Produce      json
// @Param        request body schema.UserRequestSchema true "Body"
// @Security 	 BearerAuth
// @Success      200 {object} schema.UserResponseSchema
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      401 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /update/user [patch]
func (u *UserHandler) UpdateUserHandler(c *gin.Context) {
	payload := schema.UserRequestSchema{}
	userId := c.MustGet("user_id")
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{
			Status: false, Message: err.Error(),
		})
		return
	}
	updateData := payload.FilterData()
	res := u.DBWithCtx(c).Model(&db.User{}).Where("id = ?", userId).Updates(updateData)
	if err := res.Error; err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, updateData)
}
