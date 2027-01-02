package apps

import (
	"backend/db"
	"backend/schema"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type LikeHandler struct {
	*BaseHandler
}

func NewLikeHandler(base *BaseHandler) *LikeHandler {
	return &LikeHandler{BaseHandler: base}
}

// CreateOrDeleteLikeHandler godoc
// @Tags         Like
// @Accept 		 json
// @Produce      json
// @Param        request body schema.LikeRequestSchema true "Body"
// @Security 	 BearerAuth
// @Success      201 {object} schema.MessageResponseSchema
// @Success      200 {object} schema.MessageResponseSchema
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      401 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /create/like [post]
func (l *LikeHandler) CreateOrDeleteLikeHandler(c *gin.Context) {
	payload := schema.LikeRequestSchema{}
	userId := c.MustGet("user_id").(uint)

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{Status: false, Message: err.Error()})
		return
	}

	newLike := &db.Like{BlogId: payload.BlogId, UserId: userId}
	saveErr := l.DBWithCtx(c).Transaction(func(tr *gorm.DB) error {
		if err := tr.Create(newLike).Error; err != nil {
			return err
		}
		err := tr.Model(&db.Blog{}).Where("id = ?", newLike.BlogId).Update(
			"like_count", gorm.Expr("like_count + ?", 1)).Error
		if err != nil {
			return err
		}
		return nil
	})

	if saveErr != nil {
		if errors.Is(saveErr, db.ErrDuplicate) {
			delErr := l.DBWithCtx(c).Transaction(func(tr *gorm.DB) error {
				err := tr.Model(newLike).Where(
					"blog_id = ? AND user_id = ?", newLike.BlogId, userId,
				).Delete(newLike).Error
				if err != nil {
					return err
				}
				err = tr.Model(&db.Blog{}).Where("id = ?", newLike.BlogId).Update(
					"like_count", gorm.Expr("like_count - ?", 1),
				).Error
				if err != nil {
					return err
				}
				return nil
			})
			if delErr != nil {
				_ = c.Error(delErr)
				return
			}
			c.JSON(http.StatusOK, schema.MessageResponseSchema{
				Status: true, Message: "Like is deleted",
			})
			return
		}
		_ = c.Error(saveErr)
		return
	}

	c.JSON(http.StatusCreated, schema.MessageResponseSchema{Status: true, Message: "Like is created"})
}

// GetBlogLikesHandler godoc
// @Tags         Like
// @Produce      json
// @Param        pk path int true "Enter blog id"
// @Security 	 BearerAuth
// @Success      200 {array} schema.LikeResponseSchema
// @Failure      401 {object} schema.MessageResponseSchema
// @Failure      422 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /get/blog/likes/{pk} [get]
func (l *LikeHandler) GetBlogLikesHandler(c *gin.Context) {
	blogId := c.MustGet("pk").(uint)
	response := []schema.LikeResponseSchema{}
	if err := l.DBWithCtx(c).Select(
		"likes.blog_id",
		"users.id as User__id",
		"users.username as User__username").
		Joins(db.Join("users", "id", "likes.user_id")).
		Model(&db.Like{}).Where("likes.blog_id", blogId).Find(&response).Error; err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, response)
}
