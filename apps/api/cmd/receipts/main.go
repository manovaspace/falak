package main

import (
	"os"

	"github.com/manovaspace/fryto-ops/apps/api/internal/app"
	orbit "github.com/manovaspace/orbit-observability"
)

func main() {
	if err := app.Run(app.ModeReceipts); err != nil {
		orbit.Logger().Error("receipts service stopped", "reason", err.Error())
		os.Exit(1)
	}
}
