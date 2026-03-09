package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Logging(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		statusCode := c.Writer.Status()

		fields := []zap.Field{
			zap.Int("status", statusCode),
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", query),
			zap.String("ip", c.ClientIP()),
			zap.Duration("latency", latency),
			zap.String("user_agent", c.Request.UserAgent()),
		}

		if traceID, exists := c.Get("trace_id"); exists {
			fields = append(fields, zap.String("trace_id", traceID.(string)))
		}

		if len(c.Errors) > 0 {
			logger.Error(c.Errors.String(), fields...)
		} else if statusCode >= 500 {
			logger.Error(path, fields...)
		} else if statusCode >= 400 {
			logger.Warn(path, fields...)
		} else {
			logger.Info(path, fields...)
		}
	}
}
