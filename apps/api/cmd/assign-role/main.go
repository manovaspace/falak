package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func main() {
	subject := flag.String("subject", "", "Orbit Auth subject ID")
	role := flag.String("role", "admin", "Fryto role: developer, admin, supervisor, or staff")
	flag.Parse()
	if *subject == "" {
		fmt.Fprintln(os.Stderr, "-subject is required")
		os.Exit(2)
	}
	if *role != "developer" && *role != "admin" && *role != "supervisor" && *role != "staff" {
		fmt.Fprintln(os.Stderr, "-role must be developer, admin, supervisor, or staff")
		os.Exit(2)
	}
	databaseURL, err := config.DatabaseURLFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	db, err := database.Open(context.Background(), databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	orgID, err := config.OrganizationIDFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	// The bootstrap has no request to inherit an organization from.
	ctx := tenancy.WithOrg(context.Background(), orgID)
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, `INSERT INTO identity.fryto_access_subjects(subject_id) VALUES($1) ON CONFLICT(subject_id) DO NOTHING`, *subject); err != nil {
		log.Fatal(err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO identity.fryto_user_roles(subject_id,role,assigned_by) VALUES($1,$2,'bootstrap') ON CONFLICT(subject_id,role) DO NOTHING`, *subject, *role); err != nil {
		log.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("assigned %s to %s\n", *role, *subject)
}
