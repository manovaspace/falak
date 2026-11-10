// Command backfill-orgs reconciles display names and slugs in provisioning.orgs
// from the upstream Orbit Auth resolver.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/tenantentry"
	"github.com/manovaspace/falak/apps/api/internal/platform/config"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
)

func main() {
	dryRun := flag.Bool("dry-run", false, "inspect missing metadata without writing updates")
	flag.Parse()

	databaseURL, err := config.DatabaseURLFromEnv()
	if err != nil {
		log.Fatalf("database url: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	db, err := database.Open(ctx, databaseURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer func() { _ = db.Close() }()

	resolverBase := strings.TrimRight(os.Getenv("ORBIT_AUTH_GATEWAY_URL"), "/")
	if resolverBase == "" {
		resolverBase = strings.TrimRight(os.Getenv("TENANT_RESOLVER_URL"), "/")
	}
	var resolver tenantentry.Resolver
	if resolverBase != "" {
		resolver = tenantentry.NewGatewayResolver(resolverBase, &http.Client{Timeout: 5 * time.Second})
	}

	rows, err := db.QueryContext(ctx, `SELECT org_id, name, slug FROM provisioning.orgs ORDER BY org_id`)
	if err != nil {
		log.Fatalf("query orgs: %v", err)
	}
	defer func() { _ = rows.Close() }()

	type orgRow struct {
		orgID uuid.UUID
		name  string
		slug  string
	}
	var targets []orgRow
	for rows.Next() {
		var o orgRow
		if err := rows.Scan(&o.orgID, &o.name, &o.slug); err != nil {
			log.Fatalf("scan org: %v", err)
		}
		if o.name == "" || o.slug == "" {
			targets = append(targets, o)
		}
	}
	if err := rows.Err(); err != nil {
		log.Fatalf("iterate orgs: %v", err)
	}

	fmt.Printf("found %d organizations needing name or slug backfill (dry-run=%v)\n", len(targets), *dryRun)
	for _, target := range targets {
		fmt.Printf("org %s current name=%q slug=%q\n", target.orgID, target.name, target.slug)
		if resolver == nil {
			fmt.Printf("  -> skipped: no upstream resolver URL configured (ORBIT_AUTH_GATEWAY_URL or TENANT_RESOLVER_URL)\n")
			continue
		}
		if target.slug != "" {
			tenant, err := resolver.Resolve(ctx, target.slug)
			if err != nil {
				fmt.Printf("  -> resolve by slug %q failed: %v\n", target.slug, err)
				continue
			}
			if !*dryRun {
				if _, err := db.ExecContext(ctx, `UPDATE provisioning.orgs SET name=$2 WHERE org_id=$1`, target.orgID, tenant.Name); err != nil {
					log.Printf("update org %s name: %v", target.orgID, err)
				} else {
					fmt.Printf("  -> updated name to %q\n", tenant.Name)
				}
			} else {
				fmt.Printf("  -> would update name to %q\n", tenant.Name)
			}
		}
	}
}
