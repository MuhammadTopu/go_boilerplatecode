// Package authtask holds the background jobs the auth module enqueues.
// Copy this file as the template for a new job: a type name, a payload,
// a constructor that builds the asynq.Task, and a handler for the worker.
package authtask

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

// TypeWelcome is the task type. The worker's mux routes on it.
const TypeWelcome = "auth:welcome"

type WelcomePayload struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Name   string `json:"name"`
}

// NewWelcomeTask builds the task the API enqueues after a user registers.
func NewWelcomeTask(p WelcomePayload) (*asynq.Task, error) {
	b, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeWelcome, b), nil
}

type WelcomeHandler struct {
	logger *zap.Logger
}

func NewWelcomeHandler(logger *zap.Logger) *WelcomeHandler {
	return &WelcomeHandler{logger: logger}
}

// Handle runs in the worker. Returning an error makes asynq retry the task.
func (h *WelcomeHandler) Handle(ctx context.Context, t *asynq.Task) error {
	var p WelcomePayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		// a payload that does not parse will never parse: don't retry it
		return fmt.Errorf("welcome payload: %v: %w", err, asynq.SkipRetry)
	}

	// Send the welcome email here.
	h.logger.Info("welcome_task", zap.String("user_id", p.UserID), zap.String("email", p.Email))
	return nil
}
