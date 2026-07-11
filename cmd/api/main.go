package main

import (
	"context"
	"net/http"
	"strconv"

	"github.com/banggibima/gin-clean/config"
	authapplication "github.com/banggibima/gin-clean/internal/auth/application"
	authdelivery "github.com/banggibima/gin-clean/internal/auth/delivery"
	userapplication "github.com/banggibima/gin-clean/internal/user/application"
	userdelivery "github.com/banggibima/gin-clean/internal/user/delivery"
	userinfrastructure "github.com/banggibima/gin-clean/internal/user/infrastructure"
	"github.com/banggibima/gin-clean/pkg/cache"
	"github.com/banggibima/gin-clean/pkg/database"
	"github.com/banggibima/gin-clean/pkg/logger"
	"github.com/banggibima/gin-clean/pkg/messaging"
	"github.com/banggibima/gin-clean/pkg/middleware"
	"github.com/banggibima/gin-clean/pkg/storage"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	if err := logger.New(); err != nil {
		panic(err)
	}

	defer logger.Sync()

	ctx := context.Background()

	if err := database.NewPostgres(ctx); err != nil {
		logger.Log.Fatal(
			"failed connect postgres",
			zap.Error(err),
		)
	}

	defer database.ClosePostgres()

	if err := cache.NewRedis(ctx); err != nil {
		logger.Log.Fatal(
			"failed connect redis",
			zap.Error(err),
		)
	}

	if err := messaging.NewRabbitMQ(ctx); err != nil {
		logger.Log.Fatal(
			"failed connect rabbitmq",
			zap.Error(err),
		)
	}

	defer messaging.DisconnectRabbitMQ()

	if err := storage.NewMinIO(ctx); err != nil {
		logger.Log.Fatal(
			"failed connect minio",
			zap.Error(err),
		)
	}

	gin.SetMode(gin.ReleaseMode)

	app := gin.New()

	app.Use(
		gin.Recovery(),
		middleware.Logger(),
		middleware.Error(),
	)

	userRepository := userinfrastructure.NewPostgresUserRepository(database.Pool)

	userService := userapplication.NewUserService(userRepository)
	userHandler := userdelivery.NewUserHandler(userService)

	authService := authapplication.NewAuthService(userRepository)
	authHandler := authdelivery.NewAuthHandler(authService)

	api := app.Group("/api")

	userdelivery.UserRouter(api, userHandler)
	authdelivery.AuthRouter(api, authHandler)

	server := &http.Server{
		Addr:    ":" + strconv.Itoa(config.Env.AppPort),
		Handler: app,
	}

	logger.Log.Info(
		"server running",
		zap.String(
			"port",
			strconv.Itoa(config.Env.AppPort),
		),
	)

	if err := server.ListenAndServe(); err != nil {
		logger.Log.Fatal(
			"server stopped",
			zap.Error(err),
		)
	}
}
