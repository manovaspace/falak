package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/manovaspace/fryto-ops/apps/api/internal/modules/identity"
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
	// The role definitions are system data seeded from code; make sure they
	// exist before the assignment can be evaluated by the scoped authorizer.
	if err := identity.SyncSystemRoles(ctx, db, orgID); err != nil {
		log.Fatal(err)
	}
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, `INSERT INTO identity.fryto_access_subjects(subject_id,org_id) VALUES($1,$2) ON CONFLICT(org_id,subject_id) DO NOTHING`, *subject, orgID); err != nil {
		log.Fatal(err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO identity.fryto_user_roles(subject_id,role,assigned_by,org_id) VALUES($1,$2,'bootstrap',$3) ON CONFLICT(org_id,subject_id,role) DO NOTHING`, *subject, *role, orgID); err != nil {
		log.Fatal(err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO identity.role_assignments(org_id,subject,role_key) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, orgID, *subject, *role); err != nil {
		log.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("assigned %s to %s\n", *role, *subject)
}
