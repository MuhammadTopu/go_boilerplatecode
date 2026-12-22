package app

import (
	"github.com/your-org/go-boilerplate/internal/middleware"
	"github.com/your-org/go-boilerplate/internal/modules/auth"
	"github.com/your-org/go-boilerplate/internal/modules/user"
	"github.com/your-org/go-boilerplate/pkg/ratelimiter"
	"go.uber.org/fx"
)

func BaseHTTPModules() fx.Option {
	return fx.Options(
		middleware.Module,
		ratelimiter.Module,

		auth.HTTPModule,
		user.HTTPModule,
	)
}
