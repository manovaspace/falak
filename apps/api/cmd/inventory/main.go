package main

import (
	"os"

	"github.com/manovaspace/falak/apps/api/internal/app"
	orbit "github.com/manovaspace/orbit-kit/observability"
)

func main() {
	if err := app.Run(app.ModeInventory); err != nil {
		orbit.Logger().Error("inventory service stopped", "reason", err.Error())
		os.Exit(1)
	}
}
