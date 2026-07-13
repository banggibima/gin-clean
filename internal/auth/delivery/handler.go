package delivery

import (
	"net/http"

	"github.com/banggibima/gin-clean-boilerplate/internal/auth/application"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *application.AuthService
}

func NewAuthHandler(authService *application.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var data application.RegisterDTO

	if err := c.ShouldBindJSON(&data); err != nil {
		c.Error(err)
		return
	}

	user, err := h.authService.Register(c.Request.Context(), data)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, user)
}

func (h *AuthHandler) Login(c *gin.Context) {
	println("handler")

	var data application.LoginDTO

	if err := c.ShouldBindJSON(&data); err != nil {
		println("bind error")
		c.Error(err)
		return
	}

	println("before service")

	token, err := h.authService.Login(c.Request.Context(), data)

	println("after service")

	if err != nil {
		println("service error")
		c.Error(err)
		return
	}

	println("success")

	c.JSON(http.StatusOK, token)
}
