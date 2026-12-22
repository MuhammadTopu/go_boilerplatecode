package server

import (
	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
	"github.com/your-org/go-boilerplate/internal/app"
	"github.com/your-org/go-boilerplate/internal/config"
	"github.com/your-org/go-boilerplate/internal/middleware"
	"github.com/your-org/go-boilerplate/internal/routes"
	"github.com/your-org/go-boilerplate/pkg/ratelimiter"
	"go.uber.org/fx"
)

var ServerCmd = &cobra.Command{
	Use:   "server",
	Short: "Start the HTTP server",
	Run: func(cmd *cobra.Command, args []string) {
		StartServer()
	},
}

func StartServer() {
	fx.New(
		app.BaseModules(),
		app.BaseHTTPModules(),
		fx.Provide(GinServer),
		fx.Invoke(routes.SetupRouter),
	).Run()
}

// GinServer builds the engine and its global middleware. Middleware added
// here runs before every route, including the ones modules register.
func GinServer(cfg *config.Config, rateLimiter *ratelimiter.RateLimiter) *gin.Engine {
	r := gin.Default()

	r.Use(middleware.CorsMiddleware())
	if cfg.RateLimit.Enabled {
		r.Use(rateLimiter.Limit())
	}

	return r
}
