package asynqfx

import (
	"github.com/hibiken/asynq"
	authtask "github.com/your-org/go-boilerplate/internal/modules/auth/task"
)

// NewMux maps task types to handlers. Add a line here for every new job,
// and provide its handler in registry.go.
func NewMux(welcome *authtask.WelcomeHandler) *asynq.ServeMux {
	mux := asynq.NewServeMux()
	mux.HandleFunc(authtask.TypeWelcome, welcome.Handle)
	return mux
}
