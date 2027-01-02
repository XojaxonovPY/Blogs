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
)

type BlogHandler struct {
	BaseHandler
	FilePath *core.FilePaths
}

func NewBlogHandler(base *BaseHandler, filePath *core.FilePaths) *BlogHandler {
	return &BlogHandler{BaseHandler: *base, FilePath: filePath}
}
func fullPathImage(c *gin.Context, filePath string) string {
	scheme := "http"
	if c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	fullURL := fmt.Sprintf("%s://%s/%s", scheme, c.Request.Host, filePath)
	return fullURL
}

func (b *BlogHandler) parseBlogImages(c *gin.Context, blogs []schema.BlogResponseSchema) {
	for i := range blogs {
		if blogs[i].Images != nil {
			images := blogs[i].Images
			for j := range images {
				images[j].Url = fullPathImage(c, images[j].Url)
			}
		}
	}
}

// CreateBlogHandler godoc
// @Tags         Blog
// @Accept 		 json
// @Produce      json
// @Param        request body schema.BlogRequestSchema true "Body"
// @Security 	 BearerAuth
// @Success      201 {object} schema.BlogResponseSchema
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      401 {object} schema.MessageResponseSchema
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
	payload.FormatTags()
	blog := &db.Blog{
		AuthorId: userId,
		Title:    payload.Title,
		Content:  payload.Content,
		Tags:     payload.Tags,
	}
	if err := b.DBWithCtx(c).Create(blog).Error; err != nil {
		_ = c.Error(err)
		return
	}
	res := schema.BlogResponseSchema{
		Id:        blog.Id,
		Title:     blog.Title,
		Content:   blog.Content,
		Tags:      blog.Tags,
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
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      401 {object} schema.MessageResponseSchema
// @Failure      404 {object} schema.MessageResponseSchema
// @Failure      409 {object} schema.MessageResponseSchema
// @Failure      422 {object} schema.MessageResponseSchema
// @Router 		 /update/blog/{pk} [patch]
func (b *BlogHandler) UpdateBlogHandler(c *gin.Context) {
	payload := schema.BlogUpdateSchema{}
	pk := c.Param("pk")
	userId := c.MustGet("user_id").(uint)
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{Status: false, Message: err.Error()})
	}
	updateData := payload.FilterFields()
	res := b.DBWithCtx(c).Model(&db.Blog{}).Where("id=? AND author_id=?", pk, userId).Updates(updateData)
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
// @Param 		 params query schema.PaginationSchema false "Pagination parameters"
// @Security 	 BearerAuth
// @Success      200 {array} schema.BlogResponseSchema
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      401 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /get/all/blogs [get]
func (b *BlogHandler) GetAllBlogsHandler(c *gin.Context) {
	paginator := schema.PaginationSchema{}
	response := []schema.BlogResponseSchema{}
	if err := c.ShouldBindQuery(&paginator); err != nil {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{Status: false, Message: err.Error()})
	}
	offset := (paginator.Page - 1) * paginator.Limit

	res := b.DBWithCtx(c).Model(db.Blog{}).Preload("Images").Select(
		"blogs.id",
		"blogs.title",
		"blogs.content",
		"blogs.tags",
		"blogs.like_count",
		"users.id AS Author__id",
		"users.username AS Author__username",
	).Joins(db.Join("users", "id", "blogs.author_id")).
		Limit(paginator.Limit).Offset(offset).Order("blogs.created_at DESC").Find(&response)
	if err := res.Error; err != nil {
		_ = c.Error(err)
		return
	}
	b.parseBlogImages(c, response)
	c.JSON(http.StatusOK, response)
}

// GetUserBlogsHandler godoc
// @Tags         Blog
// @Produce      json
// @Param 		 params query schema.PaginationSchema false "Pagination parameters"
// @Security 	 BearerAuth
// @Success      200 {array} schema.BlogResponseSchema
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      401 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /get/user/blogs [get]
func (b *BlogHandler) GetUserBlogsHandler(c *gin.Context) {
	userId := c.MustGet("user_id").(uint)
	paginator := schema.PaginationSchema{}
	response := []schema.BlogResponseSchema{}
	if err := c.ShouldBindQuery(&paginator); err != nil {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{Status: false, Message: err.Error()})
		return
	}
	offset := (paginator.Page - 1) * paginator.Limit

	res := b.DBWithCtx(c).Model(&db.Blog{}).Preload("Images").Select(
		"blogs.id",
		"blogs.title",
		"blogs.content",
		"blogs.tags",
		"blogs.like_count",
		"users.id AS Author__id",
		"users.username AS Author__username",
	).Joins(db.Join("users", "id", "blogs.author_id")).
		Where("author_id=?", userId).Limit(paginator.Limit).Offset(offset).
		Order("blogs.created_at DESC").Find(&response)
	if err := res.Error; err != nil {
		_ = c.Error(err)
		return
	}
	b.parseBlogImages(c, response)
	c.JSON(http.StatusOK, response)
}

// GetBlogHandler godoc
// @Tags         Blog
// @Produce      json
// @Param        pk path int true "Blog id"
// @Security 	 BearerAuth
// @Success      200 {object} schema.MessageResponseSchema
// @Failure      401 {object} schema.MessageResponseSchema
// @Failure      404 {object} schema.MessageResponseSchema
// @Failure      422 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /get/blog/{pk} [get]
func (b *BlogHandler) GetBlogHandler(c *gin.Context) {
	pk := c.MustGet("pk").(uint)
	blog := schema.BlogResponseSchema{}
	if err := b.DBWithCtx(c).Model(&db.Blog{}).
		Preload("Images").Select(
		"blogs.id",
		"blogs.title",
		"blogs.content",
		"blogs.tags",
		"blogs.like_count",
		"users.id AS Author__id",
		"users.username AS Author__username",
	).Joins(db.Join("users", "id", "blogs.author_id")).
		Where("blogs.id = ?", pk).First(&blog).Error; err != nil {
		_ = c.Error(err)
		return
	}
	blogs := []schema.BlogResponseSchema{blog}
	b.parseBlogImages(c, blogs)
	c.JSON(http.StatusOK, blog)
}

// CreateCommentHandler godoc
// @Tags         Blog
// @Accept 		 json
// @Produce      json
// @Param        request body schema.CommentRequestSchema true "Body"
// @Security 	 BearerAuth
// @Success      201 {object} schema.CommentResponseSchema
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      401 {object} schema.MessageResponseSchema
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
	if err := b.DBWithCtx(c).Create(comment).Error; err != nil {
		_ = c.Error(err)
		return
	}
	response := schema.CommentResponseSchema{
		Id:      comment.Id,
		BlogId:  comment.BlogId,
		Content: comment.Content,
	}
	c.JSON(http.StatusCreated, response)
}

// GetBlogCommentsHandler godoc
// @Tags         Blog
// @Produce      json
// @Param        pk path int true "Send blog input"
// @Param 		 params query schema.PaginationSchema false "Pagination parameters"
// @Security 	 BearerAuth
// @Success      200 {array} schema.CommentResponseSchema
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      401 {object} schema.MessageResponseSchema
// @Failure      422 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /get/blog/comments/{pk} [get]
func (b *BlogHandler) GetBlogCommentsHandler(c *gin.Context) {
	comments := &[]db.BlogComment{}
	paginator := schema.PaginationSchema{}
	pk := c.MustGet("pk").(uint)
	if err := c.ShouldBindQuery(&paginator); err != nil {
		c.JSON(http.StatusBadRequest, schema.MessageResponseSchema{Status: false, Message: err.Error()})
		return
	}
	offset := (paginator.Page - 1) * paginator.Limit

	err := b.DBWithCtx(c).Select(
		"blog_comments.id",
		"blog_comments.blog_id",
		"blog_comments.author_id",
		"blog_comments.content",
		"users.username as Author__username",
		"users.id as Author__id",
	).Joins(db.Join("users", "id", "blog_comments.author_id")).
		Where("blog_id=?", pk).Limit(paginator.Limit).
		Offset(offset).Find(comments).Error
	if err != nil {
		_ = c.Error(err)
		return
	}
	res_comments := make([]schema.CommentResponseSchema, 0, len(*comments))
	for _, comment := range *comments {
		res_comments = append(res_comments, schema.CommentResponseSchema{
			Id:      comment.Id,
			BlogId:  comment.BlogId,
			Content: comment.Content,
			Author: &schema.RelationUserSchema{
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
// @Failure      401 {object} schema.MessageResponseSchema
// @Failure      404 {object} schema.MessageResponseSchema
// @Failure      422 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /delete/blog/comment/{pk} [delete]
func (b *BlogHandler) DeleteCommentHandler(c *gin.Context) {
	pk := c.MustGet("pk").(uint)
	userId := c.MustGet("user_id").(uint)
	res := b.DBWithCtx(c).Model(&db.BlogComment{}).Where("id=? AND author_id=?", pk, userId).Delete(nil)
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
// @Failure      400         {object}  schema.MessageResponseSchema
// @Failure      401         {object}  schema.MessageResponseSchema
// @Failure      500         {object}  schema.MessageResponseSchema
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
	if err := b.DBWithCtx(c).Create(newImage).Error; err != nil {
		_ = c.Error(err)
		return
	}
	resp := schema.ImageResponseSchema{
		Id:        newImage.Id,
		Url:       fullPathImage(c, savePath),
		CreatedAt: newImage.CreatedAt,
		UpdatedAt: newImage.UpdatedAt,
	}
	c.JSON(http.StatusCreated, resp)
}

// CreateSaveHandler godoc
// @Tags         Blog
// @Accept 		 json
// @Produce      json
// @Param        request body schema.SaveRequestSchema true "Body"
// @Security 	 BearerAuth
// @Success      201 {object} schema.SaveResponseSchema
// @Failure      400 {object} schema.MessageResponseSchema
// @Failure      401 {object} schema.MessageResponseSchema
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
	if err := b.DBWithCtx(c).Create(&blog).Error; err != nil {
		_ = c.Error(err)
		return
	}
	res := schema.SaveResponseSchema{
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
// @Failure      401 {array} schema.SaveResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /get/user/blog/saves [get]
func (b *BlogHandler) GetBlogSaveHandler(c *gin.Context) {
	userId := c.MustGet("user_id").(uint)
	blogSave := &[]db.BlogSave{}
	res := b.DBWithCtx(c).Select(
		"blog_saves.blog_id",
		"blog_saves.user_id",
		"blogs.id AS Blog__id",
		"blogs.title AS Blog__title",
		"blogs.content AS Blog__content",
		"blogs.tags AS Blog__tags").
		Joins(db.Join("blogs", "id", "blog_saves.blog_id")).
		Where("user_id=?", userId).Find(blogSave)
	if err := res.Error; err != nil {
		_ = c.Error(err)
		return
	}
	response := make([]schema.SaveResponseSchema, 0, len(*blogSave))
	for _, save := range *blogSave {
		response = append(response, schema.SaveResponseSchema{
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

// DeleteSaveHandler godoc
// @Tags         Blog
// @Param        pk path int  true "Body"
// @Security 	 BearerAuth
// @Success      204 "No content"
// @Failure      401 {object} schema.MessageResponseSchema
// @Failure      404 {object} schema.MessageResponseSchema
// @Failure      422 {object} schema.MessageResponseSchema
// @Failure      500 {object} schema.MessageResponseSchema
// @Router 		 /delete/user/blog/save/{pk} [delete]
func (b *BlogHandler) DeleteSaveHandler(c *gin.Context) {
	pk := c.MustGet("pk").(uint)
	userId := c.MustGet("user_id").(uint)
	save := &db.BlogSave{}
	res := b.DBWithCtx(c).Model(save).Where("blog_id=? AND user_id=?", pk, userId).Delete(save)
	if err := res.Error; err != nil {
		slog.Error(err.Error())
		c.JSON(http.StatusInternalServerError, schema.MessageResponseSchema{Status: false, Message: err.Error()})
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, schema.MessageResponseSchema{Status: false, Message: "Saved blog not found"})
		return
	}
	c.Status(http.StatusNoContent)
}
