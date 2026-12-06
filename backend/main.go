package main

import (
	"backend/apps"
	"backend/core"
	"backend/db"
	"backend/docs"
	"backend/service"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func init() {
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	slog.SetDefault(slog.New(handler))
}
func setupCORS(app *gin.Engine) {
	app.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		AllowMethods:    []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:    []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:   []string{"Content-Length"},
		//AllowCredentials: true,
		MaxAge: 12 * time.Hour,
	}))
}

func getSwagger(app *gin.Engine) {
	docs.SwaggerInfo.Title = "Blog API"
	docs.SwaggerInfo.Description = "Blog API"
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Schemes = []string{"http", "https"}

	app.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	app.GET("/docs/*any", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/swagger/index.html")
	})
}

func main() {
	loadConfig := core.LoadConfig()
	if loadConfig == nil {
		log.Fatal("Load Config Failed")
	}
	_, err := db.ConnectionDB(nil)
	_ = service.ConnectionRedis(loadConfig.RedisUrl, 0)
	if err != nil {
		log.Fatalf("Error connection to database:%s", err)
	}
	app := gin.Default()
	setupCORS(app)
	getSwagger(app)
	app.Use(apps.ErrorHandler())
	app.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"status": false, "message": "api not found"})
	})
	apps.RegisterRouters(app)
	slog.Info("Starting Server")
	if err = app.Run(":8000"); err != nil {
		log.Fatalf("Error to run server:%s", err)
	}
}
