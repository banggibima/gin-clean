package delivery

import (
	"net/http"

	"github.com/banggibima/gin-clean-boilerplate/internal/user/application"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *application.UserService
}

func NewUserHandler(
	userService *application.UserService,
) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) FindAll(c *gin.Context) {
	users, err := h.userService.FindAll(
		c.Request.Context(),
	)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(
		http.StatusOK,
		users,
	)
}

func (h *UserHandler) FindByID(c *gin.Context) {
	user, err := h.userService.FindByID(
		c.Request.Context(),
		c.Param("id"),
	)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(
		http.StatusOK,
		user,
	)
}

func (h *UserHandler) Create(c *gin.Context) {
	var data application.CreateUserDTO

	if err := c.ShouldBindJSON(&data); err != nil {
		c.Error(err)
		return
	}

	user, err := h.userService.Create(
		c.Request.Context(),
		data,
	)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(
		http.StatusCreated,
		user,
	)
}

func (h *UserHandler) Update(c *gin.Context) {
	var data application.UpdateUserDTO

	if err := c.ShouldBindJSON(&data); err != nil {
		c.Error(err)
		return
	}

	user, err := h.userService.Update(
		c.Request.Context(),
		c.Param("id"),
		data,
	)

	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(
		http.StatusOK,
		user,
	)
}

func (h *UserHandler) Delete(c *gin.Context) {
	err := h.userService.Delete(
		c.Request.Context(),
		c.Param("id"),
	)

	if err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}
