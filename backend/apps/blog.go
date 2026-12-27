package apps

import (
	"backend/core"
	"backend/db"
	"backend/schema"
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"
	"uuid"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BlogHandler struct {
	BaseHandler
	FilePath *core.FilePaths
}

func NewBlogHandler(base *BaseHandler, filePath *core.FilePaths) *BlogHandler {
	return &BlogHandler{BaseHandler: *base, FilePath: filePath}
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

func createBlogList(c *gin.Context, responseBlog []schema.BlogResponseSchema, blogs []db.Blog) []schema.BlogResponseSchema {
	for _, blog := range blogs {
		images := make([]schema.ImageResponseSchema, 0)
		if blog.Images != nil {
			images = make([]schema.ImageResponseSchema, 0, len(*blog.Images))
			for _, image := range *blog.Images {
				images = append(images, schema.ImageResponseSchema{
					Id:        image.Id,
					BlogId:    image.BlogId,
					ImageUrl:  fullPathImage(c, image.Url),
					CreatedAt: image.CreatedAt,
					UpdatedAt: image.UpdatedAt,
				})
			}
		}

		responseBlog = append(responseBlog, schema.BlogResponseSchema{
			Id:        blog.Id,
			Title:     blog.Title,
			Content:   blog.Content,
			Tags:      blog.Tags,
			AuthorId:  blog.AuthorId,
			CreatedAt: blog.CreatedAt,
			Author: schema.RelationUserSchema{
				Id:       blog.AuthorId,
				Username: blog.Author.Username,
			},
			Images: &images,
		})
	}
	return responseBlog
}
func fullPathImage(c *gin.Context, filePath string) string {
	scheme := "http"
	if c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	fullURL := fmt.Sprintf("%s://%s/%s", scheme, c.Request.Host, filePath)
	return fullURL
}

// GetAllBlogsHandler godoc
// @Tags         Blog
// @Produce      json
// @Security 	 BearerAuth
// @Success      200 {array} schema.BlogResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /get/all/blogs [get]
func (b *BlogHandler) GetAllBlogsHandler(c *gin.Context) {
	blogs := &[]db.Blog{}
	res := b.DB.Preload("Images").
		Joins("Author", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username")
		}).Order("blogs.created_at DESC").Find(blogs)
	if err := res.Error; err != nil {
		_ = c.Error(err)
		return
	}
	newResponse := make([]schema.BlogResponseSchema, 0, len(*blogs))
	response := createBlogList(c, newResponse, *blogs)
	c.JSON(http.StatusOK, response)
}

// GetUserBlogsHandler godoc
// @Tags         Blog
// @Produce      json
// @Security 	 BearerAuth
// @Success      200 {array} schema.BlogResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /get/user/blogs [get]
func (b *BlogHandler) GetUserBlogsHandler(c *gin.Context) {
	blogs := &[]db.Blog{}
	userId := c.MustGet("user_id").(uint)
	res := b.DB.Preload("Images").
		Joins("Author", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "username")
		}).Where("author_id=?", userId).Order("blogs.created_at DESC").Find(blogs)
	if err := res.Error; err != nil {
		_ = c.Error(err)
		return
	}
	newResponse := make([]schema.BlogResponseSchema, 0, len(*blogs))
	response := createBlogList(c, newResponse, *blogs)
	c.JSON(http.StatusOK, response)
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
// @Success      200 {array} schema.CommentResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /get/blog/comments/{pk} [get]
func (b *BlogHandler) GetBlogCommentsHandler(c *gin.Context) {
	comments := &[]db.BlogComment{}
	pk := c.Param("pk")
	err := b.DB.Joins("Author", func(db *gorm.DB) *gorm.DB {
		return db.Select("id", "username")
	}).Where("blog_id=?", pk).Find(comments).Error
	if err != nil {
		_ = c.Error(err)
		return
	}
	res_comments := make([]schema.CommentResponseSchema, 0, len(*comments))
	for _, comment := range *comments {
		res_comments = append(res_comments, schema.CommentResponseSchema{
			Id:       comment.Id,
			BlogId:   comment.BlogId,
			AuthorId: comment.AuthorId,
			Content:  comment.Content,
			Author: schema.RelationUserSchema{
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

// CreateImageHandler
// @Tags         Blog
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        blog_id       formData  string  true   "Post sarlavhasi"
// @Param        image       formData  file    true   "Post rasmi"
// @Success      201         {object}  schema.ImageResponseSchema
// @Success      500         {object}  schema.MessageResponseSchema
// @Success      400         {object}  schema.MessageResponseSchema
// @Router       /create/blog/image [post]
func (b *BlogHandler) CreateImageHandler(c *gin.Context) {
	payload := schema.ImageRequestSchema{}
	if err := c.ShouldBind(&payload); err != nil {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{Status: false, Message: err.Error()})
		return
	}
	ext := filepath.Ext(payload.Image.Filename)
	fileName := uuid.New().String() + ext
	savePath := filepath.Join(b.FilePath.BlogImages, fileName)
	if err := c.SaveUploadedFile(&payload.Image, savePath); err != nil {
		slog.Error(err.Error())
		c.JSON(
			http.StatusInternalServerError,
			schema.MessageResponseSchema{Status: false, Message: "Problem uploading image"},
		)
		return
	}

	newImage := &db.BlogImage{BlogId: payload.BlogId, Url: savePath}
	if err := b.DB.Create(newImage).Error; err != nil {
		_ = c.Error(err)
		return
	}
	resp := schema.ImageResponseSchema{
		Id:        newImage.Id,
		BlogId:    newImage.BlogId,
		ImageUrl:  fullPathImage(c, savePath),
		CreatedAt: newImage.CreatedAt,
		UpdatedAt: newImage.UpdatedAt,
	}
	c.JSON(http.StatusOK, resp)
}

// CreateSaveHandler godoc
// @Tags         Blog
// @Accept 		 json
// @Produce      json
// @Param        request body schema.SaveRequestSchema true "Body"
// @Security 	 BearerAuth
// @Success      201 {object} schema.SaveResponseSchema
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      409 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /create/blog/save [post]
func (b *BlogHandler) CreateSaveHandler(c *gin.Context) {
	payload := schema.SaveRequestSchema{}
	if err := c.ShouldBind(&payload); err != nil {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{Status: false, Message: err.Error()})
		return
	}
	userId := c.MustGet("user_id").(uint)
	blog := db.BlogSave{
		BlogId: payload.BlogId,
		UserId: userId,
	}
	if err := b.DB.Create(&blog).Error; err != nil {
		_ = c.Error(err)
		return
	}
	res := schema.SaveResponseSchema{
		Id:     blog.Id,
		BlogId: blog.BlogId,
		UserId: blog.UserId,
	}
	c.JSON(http.StatusCreated, res)
}

// GetBlogSaveHandler godoc
// @Tags         Blog
// @Produce      json
// @Security 	 BearerAuth
// @Success      200 {array} schema.SaveResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /get/user/blog/saves [get]
func (b *BlogHandler) GetBlogSaveHandler(c *gin.Context) {
	userId := c.MustGet("user_id").(uint)
	blogSave := &[]db.BlogSave{}
	res := b.DB.Joins("Blog", func(db *gorm.DB) *gorm.DB {
		return db.Select("title", "content", "tags")
	}).Where("user_id=?", userId).Find(blogSave)
	if err := res.Error; err != nil {
		_ = c.Error(err)
		return
	}
	response := make([]schema.SaveResponseSchema, 0, len(*blogSave))
	for _, save := range *blogSave {
		response = append(response, schema.SaveResponseSchema{
			Id:     save.Id,
			BlogId: save.BlogId,
			UserId: save.UserId,
			Blog: &schema.BaseBlog{
				Title:   save.Blog.Title,
				Content: save.Blog.Content,
				Tags:    save.Blog.Tags,
			},
		})
	}
	c.JSON(http.StatusOK, response)
}
