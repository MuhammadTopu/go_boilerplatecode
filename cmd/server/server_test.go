package server

import (
	"testing"

	"github.com/your-org/go-boilerplate/internal/app"
	"github.com/your-org/go-boilerplate/internal/routes"
	"go.uber.org/fx"
)

// The server's dependency graph must resolve.
// ValidateApp checks the wiring without connecting to Postgres or Redis.
func TestServerWiring(t *testing.T) {
	if err := fx.ValidateApp(
		app.BaseModules(),
		app.BaseHTTPModules(),
		fx.Provide(GinServer),
		fx.Invoke(routes.SetupRouter),
	); err != nil {
		t.Fatal(err)
	}
}
