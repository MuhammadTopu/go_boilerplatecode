package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/your-org/go-boilerplate/internal/config"
	"github.com/your-org/go-boilerplate/internal/utils"
)

type AuthMiddleware struct {
	cfg *config.Config
}

func NewAuthMiddleware(cfg *config.Config) *AuthMiddleware {
	return &AuthMiddleware{cfg: cfg}
}

func (m *AuthMiddleware) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "You are not authorized. Please login",
				"success": false,
			})
			return
		}

		claims, err := utils.ParseAccessClaims(m.cfg.Security.JWTSecret, utils.BearerToken(authHeader))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "Invalid token",
				"success": false,
			})
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("user_type", claims.Type)
		c.Next()
	}
}

// RequireType lets the request through only when the logged-in user's type
// is one of types. It must run after AuthMiddleware.Handle.
func RequireType(types ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userType := c.GetString("user_type")
		for _, t := range types {
			if userType == t {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"message": "You are not allowed to access this resource",
			"success": false,
		})
	}
}
