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

type RelationUserSchema struct {
	Id       uint   `json:"id"`
	Username string `json:"username"`
}
type FollowerResponseSchema struct {
	Users []RelationUserSchema `json:"users"`
}

type BlogResponseSchema struct {
	Id uint `json:"id"`
	BaseBlog
	LikeCount uint                  `json:"like_count"`
	AuthorId  uint                  `json:"-"`
	Author    *RelationUserSchema   `json:"author,omitempty" gorm:"foreignKey:AuthorId"`
	CreatedAt time.Time             `json:"created_at"`
	Images    []ImageResponseSchema `json:"images,omitempty" gorm:"foreignKey:BlogId"`
}

type CommentResponseSchema struct {
	BlogRelationSchema
	Id       uint                `json:"id"`
	Content  string              `json:"content"`
	AuthorId uint                `json:"-"`
	Author   *RelationUserSchema `json:"author,omitempty"`
}

type ImageResponseSchema struct {
	BlogId    uint      `json:"-"`
	Id        uint      `json:"id"`
	Url       string    `json:"image_url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (i ImageResponseSchema) TableName() string {
	return "blog_images"
}

func (u RelationUserSchema) TableName() string {
	return "users"
}

type SaveResponseSchema struct {
	Id uint `json:"id"`
	BlogRelationSchema
	Blog   *BaseBlog `json:"blog,omitempty"`
	UserId uint      `json:"user_id"`
}

type LikeResponseSchema struct {
	UserId uint                `json:"-"`
	User   *RelationUserSchema `json:"user" gorm:"foreignKey:UserId"`
}
