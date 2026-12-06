package apps

import "github.com/gin-gonic/gin"

func RegisterRouters(app *gin.Engine) {
	router_public := app.Group("api/v1")
	{
		router_public.POST("/send/verify/code", VerifyCodeHandler)
		router_public.POST("/login/", LoginHandler)
		router_public.POST("/register/", RegisterHandler)
	}
}
