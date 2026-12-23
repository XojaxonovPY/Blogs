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
	Id         uint       `json:"id"`
	FirstName  *string    `json:"first_name,omitempty"`
	LastName   *string    `json:"last_name,omitempty"`
	Email      string     `json:"email" binding:"email"`
	Username   string     `json:"username"`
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
