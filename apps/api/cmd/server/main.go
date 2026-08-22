package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"git.dev.manova.space/manova/fryto-ops-api/internal/handlers"
	"git.dev.manova.space/manova/fryto-ops-api/internal/middleware"
	"git.dev.manova.space/manova/fryto-ops-api/internal/store"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	port := os.Getenv("PORT")
	if port == "" {
		port = "16000"
	}

	s, err := store.NewStore(dbURL)
	if err != nil {
		log.Fatalf("❌ Failed to initialize store: %v", err)
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.ErrorHandler,
		AppName:      "Fryto Ops API v1.0",
		BodyLimit:    4 * 1024 * 1024, // 4MB maximum payload size
	})

	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, X-Operator-Id, X-Operator-Name, X-Request-ID",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))

	h := handlers.NewInventoryHandler(s)
	h.RegisterRoutes(app)

	log.Printf("🚀 Fryto Ops Fiber API server listening on :%s (inMemory: %v)", port, s.IsInMemory())
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("❌ Server error: %v", err)
	}
}
