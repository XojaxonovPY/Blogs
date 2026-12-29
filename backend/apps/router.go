package apps

import (
	"backend/core"
	"backend/middleware"
	"backend/service"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type BaseHandler struct {
	DB *gorm.DB
}

func (h *BaseHandler) DBWithCtx(c *gin.Context) *gorm.DB {
	return h.DB.WithContext(c.Request.Context())
}

func RegisterRouters(
	app *gin.Engine,
	base *BaseHandler,
	rdb *redis.Client,
	tokenService *service.TokenService,
	emailService *service.EmailService,
	filePath *core.FilePaths,
) {
	authHandler := NewAuthHandler(base, rdb, tokenService, emailService)
	userHandler := NewUserHandler(base)
	followHandler := NewFollowHandler(base)
	blogHandler := NewBlogHandler(base, filePath)
	authMiddleware := middleware.NewMiddleware(tokenService)
	routerPublic := app.Group("api/v1")
	{
		routerPublic.POST("/send/verify/code", authHandler.VerifyCodeHandler)
		routerPublic.POST("/login", authHandler.LoginHandler)
		routerPublic.POST("/register", authHandler.RegisterHandler)
	}
	routerProtected := app.Group("api/v1")
	routerProtected.Use(authMiddleware.AuthMiddleware())
	{
		routerProtected.GET("/user", userHandler.GetUserHandler)
		routerProtected.POST("/change/password", userHandler.ChangePasswordHandler)
	}
	{
		routerProtected.POST("/create/follower", followHandler.CreateFollowerHandler)
		routerProtected.GET("/get/followers", followHandler.GetFollowersHandler)
		routerProtected.DELETE("/delete/following/:pk", followHandler.DeleteFollowHandler)
	}
	{
		routerProtected.POST("/create/blog", blogHandler.CreateBlogHandler)
		routerProtected.GET("/get/all/blogs", blogHandler.GetAllBlogsHandler)
		routerProtected.GET("/get/user/blogs", blogHandler.GetUserBlogsHandler)
		routerProtected.GET("/get/blog/:pk", blogHandler.GetBlogHandler)
		routerProtected.PATCH("/update/blog/:pk", blogHandler.UpdateBlogHandler)
		routerProtected.POST("/create/blog/comment", blogHandler.CreateCommentHandler)
		routerProtected.GET("/get/blog/comments/:pk", blogHandler.GetBlogCommentsHandler)
		routerProtected.DELETE("/delete/blog/comment/:pk", blogHandler.DeleteCommentHandler)
		routerProtected.POST("/create/blog/image", blogHandler.CreateImageHandler)
		routerProtected.POST("/create/blog/save", blogHandler.CreateSaveHandler)
		routerProtected.GET("/get/user/blog/saves", blogHandler.GetBlogSaveHandler)
		routerProtected.DELETE("/delete/user/blog/save/:pk", blogHandler.DeleteSaveHandler)
	}
}
