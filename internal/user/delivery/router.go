package delivery

import (
	"github.com/banggibima/gin-clean-boilerplate/pkg/middleware"
	"github.com/gin-gonic/gin"
)

func UserRouter(
	router *gin.RouterGroup,
	userHandler *UserHandler,
) {
	users := router.Group("/users")

	users.Use(middleware.Auth())

	users.GET("/", userHandler.FindAll)
	users.POST("/", userHandler.Create)
	users.GET("/:id", userHandler.FindByID)
	users.PUT("/:id", userHandler.Update)
	users.DELETE("/:id", userHandler.Delete)
}
