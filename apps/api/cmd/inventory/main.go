package main

import (
	"os"

	"github.com/manovaspace/fryto-ops/apps/api/internal/app"
	orbit "github.com/manovaspace/orbit-observability"
)

func main() {
	if err := app.Run(app.ModeInventory); err != nil {
		orbit.Logger().Error("inventory service stopped", "reason", err.Error())
		os.Exit(1)
	}
}
