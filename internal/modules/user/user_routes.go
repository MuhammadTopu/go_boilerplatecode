package user

import (
	"github.com/gin-gonic/gin"
	"github.com/your-org/go-boilerplate/internal/middleware"
	"github.com/your-org/go-boilerplate/internal/model"
)

func RegisterRoutes(r *gin.Engine, c *UserController, auth *middleware.AuthMiddleware) {
	routes := r.Group("/api/users")
	// creating or listing users is a system admin job
	routes.Use(auth.Handle(), middleware.RequireType(model.UserTypeSystemAdmin))
	routes.POST("/", c.Create)
	routes.GET("/", c.GetAll)
}
