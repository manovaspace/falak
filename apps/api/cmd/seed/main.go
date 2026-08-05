package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/manovaspace/fryto-ops/apps/api/internal/store"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	fmt.Println("🌱 Initializing Fryto Ops Terminal Seed CLI...")

	s, err := store.NewStore(dbURL)
	if err != nil {
		log.Fatalf("❌ Failed to initialize store: %v", err)
	}

	if s.IsInMemory() {
		fmt.Println("ℹ️ Running in standalone in-memory mode. Pre-populating default seed data...")
	} else {
		fmt.Println("🐘 Connected to PostgreSQL. Seeding database schema and initial data...")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := s.SeedDatabase(ctx); err != nil {
		log.Fatalf("❌ Failed to seed database: %v", err)
	}

	fmt.Println("✅ Successfully seeded default categories:")
	fmt.Println("   - Raw Ingredients (مواد اولیه)")
	fmt.Println("   - Produce (میوه و سبزیجات)")
	fmt.Println("   - Sauces (سس‌ها و چاشنی‌ها)")
	fmt.Println("   - Packaging (بسته‌بندی)")
	fmt.Println("   - Beverages (نوشیدنی‌ها)")
	fmt.Println("✅ Successfully seeded hierarchical locations (ltree):")
	fmt.Println("   - Main Restaurant (رستوران مرکزی) [rest]")
	fmt.Println("   - └── Central Cold Room (سردخانه مرکزی) [rest.cold_room]")
	fmt.Println("   -     └── Freezer #1 (فریزر ۱) [rest.cold_room.freezer_1]")
	fmt.Println("   -         └── Shelf B (طبقه B فریزر ۱) [rest.cold_room.freezer_1.shelf_b]")
	fmt.Println("🎉 Seed process complete.")
}
