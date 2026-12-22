package auth

import (
	"github.com/gin-gonic/gin"
	"github.com/your-org/go-boilerplate/internal/middleware"
)

func RegisterRoutes(r *gin.Engine, c *AuthController, auth *middleware.AuthMiddleware) {
	routes := r.Group("/api/auth")

	routes.POST("/register", c.Register)
	routes.POST("/login", c.Login)
	routes.GET("/me", auth.Handle(), c.Me)
}
