package middleware

import (
	"net/http"
	"strings"

	"github.com/banggibima/gin-clean-boilerplate/pkg/utils"
	"github.com/gin-gonic/gin"
)

type AuthUser struct {
	UserID string
	Email  string
}

func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authorization := c.GetHeader("Authorization")

		if authorization == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "Unauthorized",
			})
			c.Abort()
			return
		}

		parts := strings.Split(authorization, " ")

		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "Invalid authorization format",
			})
			c.Abort()
			return
		}

		payload, err := utils.VerifyToken(parts[1])

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "Invalid token",
			})
			c.Abort()
			return
		}

		if payload.UserID == "" || payload.Email == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"message": "Invalid token payload",
			})
			c.Abort()
			return
		}

		c.Set("user", AuthUser{
			UserID: payload.UserID,
			Email:  payload.Email,
		})

		c.Next()
	}
}
