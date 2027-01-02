package schema

import (
	"errors"
	"fmt"
	"mime/multipart"
	"regexp"
)

var nonAlphanumeric = regexp.MustCompile(`[^a-zA-Z0-9]+`)

func clearTags(tags *string) *string {
	if tags == nil {
		return nil
	}
	clean := nonAlphanumeric.ReplaceAllString(*tags, "")
	if clean == "" {
		return nil
	}
	result := fmt.Sprintf("#%s", clean)
	return &result
}

type RegisterSchema struct {
	FirstName *string `json:"first_name" binding:"omitempty"`
	LastName  *string `json:"last_name" binding:"omitempty"`
	BaseAuth
	Username string `json:"username" binding:"required"`
}

type UserRequestSchema struct {
	FirstName *string `json:"first_name"`
	LastName  *string `json:"last_name"`
	Username  *string `json:"username"`
	Bio       *string `json:"bio"`
}

func (u UserRequestSchema) FilterData() map[string]any {
	updateData := make(map[string]any)
	if u.FirstName != nil {
		updateData["first_name"] = *u.FirstName
	}
	if u.LastName != nil {
		updateData["last_name"] = *u.LastName
	}
	if u.Username != nil {
		updateData["username"] = *u.Username
	}
	if u.Bio != nil {
		updateData["bio"] = *u.Bio
	}
	return updateData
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

func (b *BlogRequestSchema) FormatTags() {
	b.Tags = clearTags(b.Tags)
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
		updateData["tags"] = clearTags(b.Tags)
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
