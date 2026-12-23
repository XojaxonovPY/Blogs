package apps

import (
	"backend/db"
	"backend/schema"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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
	payload := schema.FollowerRequestSchema{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{Status: false, Message: "Invalid payload"})
		return
	}
	if !exists {
		c.JSON(http.StatusNotFound, schema.MessageResponseSchema{Status: false, Message: "User not found"})
		return
	}
	if userId == payload.FollowingId {
		c.JSON(http.StatusConflict, schema.MessageResponseSchema{Status: false, Message: "You cannot follow yourself"})
		return
	}
	follow := &db.Follow{FollowerId: userId.(uint), FollowingId: payload.FollowingId}
	if err := f.Base.DB.Create(follow).Error; err != nil {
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
	user := make([]schema.FollowerUserSchema, 0)
	if Type == "followed" {
		err := f.Base.DB.
			Preload("Follower", func(db *gorm.DB) *gorm.DB {
				return db.Select("id, username")
			}).
			Where("follower_id = ?", userId.(uint)).Find(follows).Error
		if err != nil {
			_ = c.Error(err)
			return
		}
		for _, follow := range *follows {
			user = append(user, schema.FollowerUserSchema{
				Id:       follow.Follower.Id,
				Username: follow.Follower.Username,
			})

		}
	} else if Type == "following" {
		err := f.Base.DB.Preload("Following").Where("following_id = ?", userId.(uint)).Find(follows).Error
		if err != nil {
			_ = c.Error(err)
			return
		}
		for _, follow := range *follows {
			user = append(user, schema.FollowerUserSchema{
				Id:       follow.Following.Id,
				Username: follow.Following.Username,
			})
		}

	} else {
		c.JSON(http.StatusNotFound, schema.MessageResponseSchema{Status: false, Message: "Type is not found"})
		return
	}
	c.JSON(http.StatusOK, &schema.FollowerResponseSchema{Users: user})
}

// DeleteFollowHandler godoc
// @Tags         Follower
// @Security 	 BearerAuth
// @Param        pk path int	true "Type (following_id)"
// @Success      204 "No content"
// @Failure      404 {object} schema.MessageResponseSchema
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /api/v1/delete/following/{pk} [delete]
func (f *FollowHandler) DeleteFollowHandler(c *gin.Context) {
	follow := &db.Follow{}
	pk := c.Param("pk")
	res := f.Base.DB.Model(follow).Where("following_id=?", pk).Delete(follow)
	if res.Error != nil {
		_ = c.Error(res.Error)
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, schema.MessageResponseSchema{Status: false, Message: "Following not found"})
		return
	}
	c.Status(http.StatusNoContent)
}
