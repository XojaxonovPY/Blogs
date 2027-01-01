package schema

import (
	"errors"
	"mime/multipart"
)

type BaseAuth struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=4,max=20"`
}
type RegisterSchema struct {
	BaseUser
	BaseAuth
}

type LoginSchema struct {
	BaseAuth
}

type VerifyCodeSchema struct {
	Code string `json:"code" binding:"required"`
}

type ChangePasswordSchema struct {
	OldPassword    string `json:"old_password" binding:"required,min=4,max=20"`
	NewPassword    string `json:"new_password" binding:"required,min=4,max=20"`
	VerifyPassword string `json:"verify_password" binding:"required,min=4,max=20"`
}

type FollowerRequestSchema struct {
	FollowingId uint `json:"following_id" binding:"required"`
}

func (c ChangePasswordSchema) ValidatePassword() (err error) {
	if c.NewPassword != c.VerifyPassword {
		return errors.New("incorrect passwords")
	}
	return nil
}

type BlogRequestSchema struct {
	BaseBlog
}

type BlogUpdateSchema struct {
	Title   *string `json:"title"`
	Content *string `json:"content"`
	Tags    *string `json:"tags"`
}

func (b BlogUpdateSchema) FilterFields() map[string]any {
	updateData := make(map[string]any)
	if b.Title != nil {
		updateData["title"] = *b.Title
	}
	if b.Content != nil {
		updateData["content"] = *b.Content
	}
	if b.Tags != nil {
		updateData["tags"] = *b.Tags
	}
	return updateData
}

type CommentRequestSchema struct {
	BlogRelationSchema
	Content string `json:"content" binding:"required"`
}

type ImageRequestSchema struct {
	BlogId uint                 `form:"blog_id" binding:"required"`
	Image  multipart.FileHeader `form:"image" binding:"required"`
}

type SaveRequestSchema struct {
	BlogRelationSchema
}

type LikeRequestSchema struct {
	BlogId uint `json:"blog_id" binding:"required"`
}

type PaginationSchema struct {
	Page  int `form:"page,default=1" binding:"min=1"`
	Limit int `form:"limit,default=5" binding:"min=1,max=100"`
}
