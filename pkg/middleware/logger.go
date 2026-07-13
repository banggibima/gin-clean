package middleware

import (
	"time"

	"github.com/banggibima/gin-clean-boilerplate/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		duration := float64(time.Since(start).Microseconds()) / 1000

		logger.Log.Info("request",
			zap.String("method", c.Request.Method),
			zap.String("url", c.Request.URL.Path),
			zap.Int("status_code", c.Writer.Status()),
			zap.Float64("duration_ms", duration),
		)
	}
}
