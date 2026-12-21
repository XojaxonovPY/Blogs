package apps

import (
	"backend/db"
	"backend/schema"
	"net/http"

	"github.com/gin-gonic/gin"
)

type FollowHandler struct {
	Base *BaseHandler
}

func NewFollowHandler(base *BaseHandler) *FollowHandler {
	return &FollowHandler{Base: base}
}

// CreateFollowerHandler godoc
// @Tags         Follower
// @Accept 		 json
// @Produce      json
// @Param        request body schema.FollowerRequestSchema true "Body"
// @Security 	 BearerAuth
// @Success      201 {object} schema.MessageResponseSchema
// @Failure      404 {object} schema.MessageResponseSchema
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      409 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /api/v1/create/follower [post]
func (f *FollowHandler) CreateFollowerHandler(c *gin.Context) {
	userId, exists := c.Get("user_id")
	payload := &schema.FollowerRequestSchema{}
	if err := c.BindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{Status: false, Message: "Invalid payload"})
		return
	}
	if !exists {
		c.JSON(http.StatusNotFound, schema.MessageResponseSchema{Status: false, Message: "User not found"})
		return
	}
	follow := &db.Follow{FollowerID: userId.(uint), FollowingID: payload.Following}
	if err := f.Base.DB.Model(follow).Create(follow).Error; err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, schema.MessageResponseSchema{Status: true, Message: "Follower created"})
}

// GetFollowersHandler godoc
// @Tags         Follower
// @Produce      json
// @Param        type query string	true "Type (followed,following)"
// @Security 	 BearerAuth
// @Success      200 {array}  schema.FollowerResponseSchema
// @Failure      404 {object} schema.MessageResponseSchema
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /api/v1/get/followers [get]
func (f *FollowHandler) GetFollowersHandler(c *gin.Context) {
	userId, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusNotFound, schema.MessageResponseSchema{Status: false, Message: "User not found"})
		return
	}
	Type := c.Query("type")
	if Type == "" {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{Status: false, Message: "Type not entered"})
		return
	}
	follows := &[]db.Follow{}
	user := make([]schema.UserResponseSchema, 0)
	if Type == "followed" {
		err := f.Base.DB.Preload("Follower").Where("follower_id = ?", userId.(uint)).Find(follows).Error
		if err != nil {
			_ = c.Error(err)
			return
		}
		for _, follow := range *follows {
			user = append(user, schema.UserResponseSchema{
				Id:       follow.Follower.Id,
				Username: follow.Follower.Username,
				Email:    follow.Follower.Email,
				Role:     string(follow.Follower.Role),
			})

		}
	} else if Type == "following" {
		err := f.Base.DB.Preload("Following").Where("following_id = ?", userId.(uint)).Find(follows).Error
		if err != nil {
			_ = c.Error(err)
			return
		}
		for _, follow := range *follows {
			user = append(user, schema.UserResponseSchema{
				Id:       follow.Following.Id,
				Username: follow.Following.Username,
				Email:    follow.Following.Email,
				Role:     string(follow.Following.Role),
			})
		}

	} else {
		c.JSON(http.StatusNotFound, schema.MessageResponseSchema{Status: false, Message: "Type is not found"})
		return
	}
	c.JSON(http.StatusOK, &schema.FollowerResponseSchema{Users: user})
}
