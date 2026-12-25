package schema

import (
	"time"
)

type TokenResponseSchema struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	Type         string `json:"type"`
}

type UserResponseSchema struct {
	Id uint `json:"id"`
	BaseUser
	Email      string     `json:"email" binding:"email"`
	Bio        *string    `json:"bio,omitempty"`
	Reputation uint32     `json:"reputation,omitempty"`
	Role       string     `json:"role" enums:"'client','admin'"`
	LastLogin  *time.Time `gorm:"type:timestamp" json:"last_login,omitempty"`
	CityID     *uint      `gorm:"index" json:"city_id,omitempty"`
}

type MessageResponseSchema struct {
	Status  bool
	Message string
}

type FollowerUserSchema struct {
	Id       uint   `json:"id"`
	Username string `json:"username"`
}
type FollowerResponseSchema struct {
	Users []FollowerUserSchema `json:"users"`
}

type BlogResponseSchema struct {
	Id uint `json:"id"`
	BaseBlog
	AuthorId  uint      `json:"author_id"`
	CreatedAt time.Time `json:"created_at"`
}

type CommentResponseSchema struct {
	Id       uint               `json:"id"`
	Content  string             `json:"content"`
	BlogId   uint               `json:"blog_id"`
	AuthorId uint               `json:"author_id"`
	Author   FollowerUserSchema `json:"author"`
}
