package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func registerRoutes(r *gin.Engine) {
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// 在此注册业务路由
	// 示例：
	//
	//   apiV1 := r.Group("/api/v1")
	//   {
	//       users := apiV1.Group("/users")
	//       {
	//           users.POST("", userHandler.CreateUser)
	//           users.GET("", userHandler.ListUsers)
	//           users.GET("/:id", userHandler.GetUser)
	//           users.PUT("/:id", userHandler.UpdateUser)
	//           users.DELETE("/:id", userHandler.DeleteUser)
	//       }
	//   }
}
