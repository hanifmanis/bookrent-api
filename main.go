package main

import (
	"bookrent-api/config"
	"bookrent-api/handler"
	"bookrent-api/middleware"
	"bookrent-api/repository"
	"bookrent-api/usecase"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "bookrent-api/docs"
)

func setupLogger() {
	logrus.SetOutput(os.Stdout)
	logrus.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})

	level, err := logrus.ParseLevel(os.Getenv("LOG_LEVEL"))
	if err != nil {
		level = logrus.InfoLevel
	}
	logrus.SetLevel(level)
}

// @title GYM API
// @version 1.0
// @description bookrent API with smtp gmail integration
// @BasePath /
// @schemes http https

// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Masukkan token dengan format: Bearer <token>
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("file .env tidak ditemukan, memakai environment bawaan")
	}

	setupLogger()
	config.ConnectDB()

	userRepo := repository.NewUserRepository(config.DB)
	// gymRepo := repository.NewGymRepository(config.DB)

	authUsecase := usecase.NewAuthUsecase(userRepo)
	// gymUsecase := usecase.NewGymUsecase(gymRepo, userRepo)

	authHandler := handler.NewAuthHandler(authUsecase)
	// gymHandler := handler.NewGymHandler(gymUsecase)

	r := gin.New()
	r.Use(gin.Recovery(), middleware.Logger())
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("")
	{
		users := api.Group("/users")
		{
			users.POST("/register", authHandler.RegisterUser)
			users.POST("/login", authHandler.LoginUser)
		}
		api.GET("/books", authHandler.GetBook)

		protected := api.Group("")
		protected.Use(middleware.RequiredAuth())
		{
			protected.GET("customers/profile", authHandler.GetCustomerByID)
			protected.POST("customers/topup", authHandler.TopUpDeposit)
		}
	}

	// r.POST("/email", handler.EmailHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8089"
	}
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
