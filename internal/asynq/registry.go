package asynqfx

import (
	authtask "github.com/your-org/go-boilerplate/internal/modules/auth/task"
	"go.uber.org/fx"
)

// Registry provides the task handlers. Only the worker loads it.
var Registry = fx.Module("asynqregistryfx",
	fx.Provide(
		authtask.NewWelcomeHandler,
	),
)
