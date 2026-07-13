package middleware

import (
	"net/http"

	"github.com/banggibima/gin-clean-boilerplate/pkg/errors"
	"github.com/banggibima/gin-clean-boilerplate/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Error() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err

		switch e := err.(type) {
		case *errors.ApplicationError:
			statusCode := http.StatusBadRequest

			switch e.Code {
			case "NOT_FOUND":
				statusCode = http.StatusNotFound
			case "CONFLICT":
				statusCode = http.StatusConflict
			case "UNAUTHORIZED":
				statusCode = http.StatusUnauthorized
			}

			c.JSON(statusCode, gin.H{
				"message": e.Message,
			})

		case *errors.InfrastructureError:
			logger.Log.Error(
				"infrastructure error",
				zap.Error(e),
			)

			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Internal server error",
			})

		default:
			logger.Log.Error(
				"unknown error",
				zap.Error(err),
			)

			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Internal server error",
			})
		}
	}
}
