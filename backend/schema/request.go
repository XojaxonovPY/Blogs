package schema

type BaseAuth struct {
	Email    string `json:"email" binding:"required" binding:"email"`
	Password string `json:"password" binding:"required" binding:"min=5" binding:"max=20"`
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
