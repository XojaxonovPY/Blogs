package schema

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
