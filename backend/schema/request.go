package schema

import (
	"errors"
)

type BaseAuth struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=4,max=20"`
}
type RegisterSchema struct {
	BaseAuth
	FirstName *string `json:"first_name" binding:"omitempty"`
	LastName  *string `json:"last_name" binding:"omitempty"`
	Username  string  `json:"username" binding:"required"`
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
