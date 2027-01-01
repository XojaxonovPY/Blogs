// @title Blog API
// @version 1.0
// @description Blog API
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8000
// @BasePath /api/v1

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

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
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
	cfg := core.LoadConfig()
	if cfg == nil {
		log.Fatal("Load Config Failed")
	}
	tokenTime := core.LoadTokenTime()
	filePath, err := core.LoadFilePaths()
	if err != nil {
		slog.Error(err.Error())
		log.Fatalf("Load FilePaths Failed %s", err)
	}
	database, err := db.ConnectionDB(nil)
	if err != nil {
		log.Fatalf("Error connecting to database: %s", err)
	}
	sqlDB, err := database.DB()
	if err != nil {
		log.Fatalf("Error getting sql.DB from gorm: %s", err)
	}
	defer func() {
		if err := sqlDB.Close(); err != nil {
			slog.Error("Database ulanishini yopishda xatolik", "err", err)
		}
	}()

	rdb, err := service.ConnectionRedis(cfg.RedisUrl, 0)
	if err != nil {
		log.Fatalf("Error connecting to redis: %s", err)
	}
	defer func() {
		if err := rdb.Close(); err != nil {
			slog.Error("Redis ulanishini yopishda xatolik", "err", err)
		}
	}()

	tokenService := service.NewTokenService(cfg.SecretKey, tokenTime.AccessTokenTime, tokenTime.RefreshTokenTime)
	emailService := service.NewEmailService(cfg)
	baseHandler := &apps.BaseHandler{DB: database}

	app := gin.Default()
	setupCORS(app)
	getSwagger(app)
	app.Use(apps.ErrorHandler())
	app.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"status": false, "message": "api not found"})
	})
	apps.RegisterRouters(app, baseHandler, rdb, tokenService, emailService, filePath)
	slog.Info("Starting Server")
	if err = app.Run(":8000"); err != nil {
		log.Fatalf("Error to run server: %s", err)
	}
}
