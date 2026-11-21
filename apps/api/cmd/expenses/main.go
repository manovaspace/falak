package main

import (
	"os"

	"github.com/manovaspace/falak/apps/api/internal/app"
	orbit "github.com/manovaspace/orbit-kit/observability"
)

func main() {
	if err := app.Run(app.ModeExpenses); err != nil {
		orbit.Logger().Error("expenses service stopped", "reason", err.Error())
		os.Exit(1)
	}
}
