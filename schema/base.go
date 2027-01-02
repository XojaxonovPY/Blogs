package schema

type BaseAuth struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=4,max=20"`
}

type BaseBlog struct {
	Title   string  `json:"title" binding:"required"`
	Content string  `json:"content" binding:"required"`
	Tags    *string `json:"tags"`
}

type BlogRelationSchema struct {
	BlogId uint `json:"blog_id" binding:"required"`
}
