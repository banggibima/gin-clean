package delivery

import "github.com/gin-gonic/gin"

func AuthRouter(
	router *gin.RouterGroup,
	authHandler *AuthHandler,
) {
	auth := router.Group("/auth")

	auth.POST("/register", authHandler.Register)
	auth.POST("/login", authHandler.Login)
}
