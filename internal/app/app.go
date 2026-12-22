package app

import (
	asynqfx "github.com/your-org/go-boilerplate/internal/asynq"
	"github.com/your-org/go-boilerplate/internal/config"
	"github.com/your-org/go-boilerplate/internal/modules/auth"
	"github.com/your-org/go-boilerplate/internal/modules/user"
	"github.com/your-org/go-boilerplate/internal/repository"
	"github.com/your-org/go-boilerplate/pkg/ORM"
	"github.com/your-org/go-boilerplate/pkg/logger"
	"github.com/your-org/go-boilerplate/pkg/redis"
	"github.com/your-org/go-boilerplate/pkg/s3client"
	"go.uber.org/fx"
)

func BaseModules() fx.Option {
	return fx.Options(
		// infra
		config.Module,
		logger.Module,
		redis.Module,
		s3client.Module,

		// async / integrations
		asynqfx.Module,

		// data + domain
		repository.Module,

		// business modules
		auth.Module,
		user.Module,

		fx.Provide(
			ORM.Init,
		),
	)
}
