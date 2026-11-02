package main

import (
	"os"

	"github.com/manovaspace/fryto-ops/apps/api/internal/app"
	orbit "github.com/manovaspace/orbit-observability"
)

// cmd/server is the historical entrypoint. It runs the same all-in-one wiring
// as cmd/all so existing Dockerfiles, Makefiles and documentation keep working.
func main() {
	if err := app.Run(app.ModeAll); err != nil {
		orbit.Logger().Error("server stopped", "reason", err.Error())
		os.Exit(1)
	}
}
