package apps

import (
	"backend/db"
	"backend/schema"
	"net/http"

	"github.com/gin-gonic/gin"
)

type FollowHandler struct {
	BaseHandler
}

func NewFollowHandler(base *BaseHandler) *FollowHandler {
	return &FollowHandler{BaseHandler: *base}
}

// CreateFollowerHandler godoc
// @Tags         Follower
// @Accept 		 json
// @Produce      json
// @Param        request body schema.FollowerRequestSchema true "Body"
// @Security 	 BearerAuth
// @Success      201 {object} schema.MessageResponseSchema
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      401 {object} schema.MessageResponseSchema
// @Failure      409 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /create/follower [post]
func (f *FollowHandler) CreateFollowerHandler(c *gin.Context) {
	userId := c.MustGet("user_id")
	payload := schema.FollowerRequestSchema{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{Status: false, Message: "Invalid payload"})
		return
	}
	if userId == payload.FollowingId {
		c.JSON(http.StatusConflict, schema.MessageResponseSchema{Status: false, Message: "You cannot follow yourself"})
		return
	}
	follow := &db.Follow{FollowerId: userId.(uint), FollowingId: payload.FollowingId}
	if err := f.DBWithCtx(c).Create(follow).Error; err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, schema.MessageResponseSchema{Status: true, Message: "Follower created"})
}

// GetFollowersHandler godoc
// @Tags         Follower
// @Produce      json
// @Param        type query string	true "Type (followers,following)"
// @Security 	 BearerAuth
// @Success      200 {array} schema.RelationUserSchema
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      401 {object} schema.MessageResponseSchema
// @Failure      404 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /get/followers [get]
func (f *FollowHandler) GetFollowersHandler(c *gin.Context) {
	userId := c.MustGet("user_id")
	Type := c.Query("type")
	if Type == "" {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{Status: false, Message: "Type not entered"})
		return
	}
	follow := db.Follow{}
	users := []schema.RelationUserSchema{}

	if Type == "followers" {
		err := f.DBWithCtx(c).Model(follow).Select("users.id", "users.username").
			Joins(db.Join("users", "id", "follows.follower_id")).
			Where("following_id = ?", userId.(uint)).Find(&users).Error
		if err != nil {
			_ = c.Error(err)
			return
		}
	} else if Type == "following" {
		err := f.DBWithCtx(c).Model(follow).Select("users.id", "users.username").
			Joins(db.Join("users", "id", "follows.following_id")).
			Where("follower_id = ?", userId.(uint)).Find(&users).Error
		if err != nil {
			_ = c.Error(err)
			return
		}
	} else {
		c.JSON(http.StatusNotFound, schema.MessageResponseSchema{Status: false, Message: "Type is not found"})
		return
	}
	c.JSON(http.StatusOK, users)
}

// DeleteFollowHandler godoc
// @Tags         Follower
// @Security 	 BearerAuth
// @Param        pk path int	true "Following ID"
// @Success      204 "No content"
// @Failure      401 {object} schema.MessageResponseSchema
// @Failure      404 {object} schema.MessageResponseSchema
// @Failure      422 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /delete/following/{pk} [delete]
func (f *FollowHandler) DeleteFollowHandler(c *gin.Context) {
	userId := c.MustGet("user_id")
	pk := c.MustGet("pk").(uint)
	follow := &db.Follow{}
	res := f.DBWithCtx(c).Model(follow).
		Where("follower_id = ? AND following_id = ?", userId.(uint), pk).
		Delete(follow)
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
