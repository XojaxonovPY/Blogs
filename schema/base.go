package schema

type BaseUser struct {
	FirstName *string `json:"first_name" binding:"omitempty"`
	LastName  *string `json:"last_name" binding:"omitempty"`
	Username  string  `json:"username" binding:"required"`
}

type BaseBlog struct {
	Title   string  `json:"title" binding:"required"`
	Content string  `json:"content" binding:"required"`
	Tags    *string `json:"tags"`
}

type BlogRelationSchema struct {
	BlogId uint `json:"blog_id" binding:"required"`
}
