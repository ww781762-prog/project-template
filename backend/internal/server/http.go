package server

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"go-backend/internal/middleware"
	"go-backend/internal/pkg/config"
)

// NewHTTPServer 创建并配置 HTTP 服务器
func NewHTTPServer(cfg *config.Config, logger *zap.Logger) *gin.Engine {
	if cfg.App.Mode == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	r.Use(
		middleware.Trace(),
		middleware.Cors(),
		middleware.Logging(logger),
		middleware.Recovery(logger),
	)

	registerRoutes(r)

	return r
}
