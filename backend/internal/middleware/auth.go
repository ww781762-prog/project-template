package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"go-backend/internal/api/response"
	bizErr "go-backend/internal/pkg/errors"
)

// Auth JWT 认证中间件（预留，具体实现根据项目需要补充）
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, http.StatusUnauthorized, bizErr.ErrUnauthorized)
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Error(c, http.StatusUnauthorized, bizErr.ErrTokenInvalid)
			c.Abort()
			return
		}

		// TODO: 解析和验证 JWT Token
		_ = parts[1]

		c.Next()
	}
}
