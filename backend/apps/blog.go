package apps

import (
	"backend/db"
	"backend/schema"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BlogHandler struct {
	BaseHandler
}

func NewBlogHandler(base *BaseHandler) *BlogHandler {
	return &BlogHandler{BaseHandler: *base}
}

// CreateBlogHandler godoc
// @Tags         Blog
// @Accept 		 json
// @Produce      json
// @Param        request body schema.BlogRequestSchema true "Body"
// @Security 	 BearerAuth
// @Success      201 {object} schema.BlogResponseSchema
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      409 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /create/blog [post]
func (b *BlogHandler) CreateBlogHandler(c *gin.Context) {
	payload := schema.BlogRequestSchema{}
	userId := c.MustGet("user_id").(uint)
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{Status: false, Message: err.Error()})
		return
	}
	blog := &db.Blog{
		AuthorId: userId,
		Title:    payload.Title,
		Content:  payload.Content,
		Tags:     payload.Tags,
	}
	if err := b.DB.Create(blog).Error; err != nil {
		_ = c.Error(err)
		return
	}
	res := schema.BlogResponseSchema{
		Id:        blog.Id,
		Title:     blog.Title,
		Content:   blog.Content,
		Tags:      blog.Tags,
		AuthorId:  blog.AuthorId,
		CreatedAt: blog.CreatedAt,
	}
	c.JSON(http.StatusCreated, res)
}

// UpdateBlogHandler godoc
// @Tags         Blog
// @Accept 		 json
// @Produce      json
// @Param        pk path int true "Blog id"
// @Param        request body schema.BlogUpdateSchema true "Body"
// @Security 	 BearerAuth
// @Success      200 {object} schema.MessageResponseSchema
// @Failure      404 {object} schema.MessageResponseSchema
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      409 {object} schema.MessageResponseSchema
// @Router 		 /update/blog/{pk} [patch]
func (b *BlogHandler) UpdateBlogHandler(c *gin.Context) {
	payload := schema.BlogUpdateSchema{}
	pk := c.Param("pk")
	userId := c.MustGet("user_id").(uint)
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{Status: false, Message: err.Error()})
	}
	updateData := payload.FilterFields()
	res := b.DB.Model(&db.Blog{}).Where("id=? AND author_id=?", pk, userId).Updates(updateData)
	if err := res.Error; err != nil {
		_ = c.Error(err)
		return
	}
	if count := res.RowsAffected; count == 0 {
		c.JSON(http.StatusNotFound, schema.MessageResponseSchema{Status: false, Message: "Blog not found"})
		return
	}
	c.JSON(http.StatusOK, schema.MessageResponseSchema{Status: true, Message: "Blog is updated successfully"})
}

// GetAllBlogsHandler godoc
// @Tags         Blog
// @Produce      json
// @Security 	 BearerAuth
// @Success      200 {array} schema.BlogResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /get/all/blogs [get]
func (b *BlogHandler) GetAllBlogsHandler(c *gin.Context) {
	blogs := []schema.BlogResponseSchema{}
	if err := b.DB.Model(&db.Blog{}).Order("created_at DESC").Find(&blogs).Error; err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, blogs)
}

// GetUserBlogsHandler godoc
// @Tags         Blog
// @Produce      json
// @Security 	 BearerAuth
// @Success      200 {array} schema.BlogResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /get/user/blogs [get]
func (b *BlogHandler) GetUserBlogsHandler(c *gin.Context) {
	blogs := []schema.BlogResponseSchema{}
	userId := c.MustGet("user_id").(uint)
	if err := b.DB.Model(&db.Blog{}).Where("author_id=?", userId).Order("created_at DESC").
		Find(&blogs).Error; err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, blogs)
}

// GetBlogHandler godoc
// @Tags         Blog
// @Produce      json
// @Param        pk path int true "Blog id"
// @Security 	 BearerAuth
// @Success      200 {object} schema.MessageResponseSchema
// @Failure      404 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /get/blog/{pk} [get]
func (b *BlogHandler) GetBlogHandler(c *gin.Context) {
	pk := c.Param("pk")
	blog := schema.BlogResponseSchema{}
	if err := b.DB.Model(&db.Blog{}).Where("id = ?", pk).First(&blog).Error; err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, blog)
}

// CreateCommentHandler godoc
// @Tags         Blog
// @Accept 		 json
// @Produce      json
// @Param        request body schema.CommentRequestSchema true "Body"
// @Security 	 BearerAuth
// @Success      201 {object} schema.CommentResponseSchema
// @Failure      409 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /create/blog/comment [post]
func (b *BlogHandler) CreateCommentHandler(c *gin.Context) {
	payload := schema.CommentRequestSchema{}
	userId := c.MustGet("user_id").(uint)
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{Status: false, Message: err.Error()})
		return
	}
	comment := &db.BlogComment{
		Content:  payload.Content,
		BlogId:   payload.BlogId,
		AuthorId: userId,
	}
	if err := b.DB.Create(comment).Error; err != nil {
		_ = c.Error(err)
		return
	}
	response := schema.CommentResponseSchema{
		Id:       comment.Id,
		BlogId:   comment.BlogId,
		AuthorId: comment.AuthorId,
		Content:  comment.Content,
	}
	c.JSON(http.StatusCreated, response)
}

// GetBlogCommentsHandler godoc
// @Tags         Blog
// @Produce      json
// @Param        pk path int true "Send blog input"
// @Security 	 BearerAuth
// @Success      200 {array} schema.BlogResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /get/blog/comments/{pk} [get]
func (b *BlogHandler) GetBlogCommentsHandler(c *gin.Context) {
	comments := []db.BlogComment{}
	pk := c.Param("pk")
	err := b.DB.Preload("Author", func(db *gorm.DB) *gorm.DB {
		return db.Select("id", "username")
	}).
		Where("blog_id=?", pk).
		Find(&comments).Error
	if err != nil {
		_ = c.Error(err)
		return
	}
	res_comments := make([]schema.CommentResponseSchema, 0, len(comments))
	for _, comment := range comments {
		res_comments = append(res_comments, schema.CommentResponseSchema{
			Id:       comment.Id,
			BlogId:   comment.BlogId,
			AuthorId: comment.AuthorId,
			Content:  comment.Content,
			Author: schema.FollowerUserSchema{
				Id:       comment.Author.Id,
				Username: comment.Author.Username,
			},
		})
	}
	c.JSON(http.StatusOK, res_comments)
}

// DeleteCommentHandler godoc
// @Tags         Blog
// @Param        pk path int true "Comment id input"
// @Security 	 BearerAuth
// @Success      204 "No content"
// @Failure      404 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /delete/blog/comment/{pk} [delete]
func (b *BlogHandler) DeleteCommentHandler(c *gin.Context) {
	pk := c.Param("pk")
	userId := c.MustGet("user_id").(uint)
	res := b.DB.Model(&db.BlogComment{}).Where("id=? AND author_id=?", pk, userId).Delete(nil)
	if err := res.Error; err != nil {
		_ = c.Error(err)
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, schema.MessageResponseSchema{Status: false, Message: "Comment not found"})
		return
	}
	c.Status(http.StatusNoContent)
}
