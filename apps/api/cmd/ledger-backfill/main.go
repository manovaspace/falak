// Command ledger-backfill journals the existing money records of one organization
// (ADR-088, manovaspace/falak#834). It is re-runnable: a second run writes nothing.
// Records the ledger refuses are printed as gaps and the command exits 1.
//
//	ledger-backfill -org <uuid> [-page-size 200]
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/platform/config"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
)

func main() {
	os.Exit(run())
}

// run returns the process exit code: 0 when every record was journaled or skipped
// by design, 1 when the ledger refused some records (gaps), 2 on bad arguments.
func run() int {
	orgFlag := flag.String("org", "", "organization id (uuid) whose records are journaled (required)")
	pageSize := flag.Int("page-size", 200, "records read per page")
	flag.Parse()

	orgID, err := uuid.Parse(*orgFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ledger-backfill: -org must be a uuid: %v\n", err)
		return 2
	}

	databaseURL, err := config.DatabaseURLFromEnv()
	if err != nil {
		log.Fatalf("database url: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	db, err := database.Open(ctx, databaseURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer func() { _ = db.Close() }()

	stats, err := expenses.BackfillLedger(ctx, db, orgID, *pageSize)
	if err != nil {
		log.Fatalf("ledger backfill for org %s: %v", orgID, err)
	}
	fmt.Printf("org %s: entries visited %d, payments visited %d, journal entries written %d\n",
		orgID, stats.Entries, stats.Payments, stats.Written)
	reasons := make([]string, 0, len(stats.Skipped))
	for reason := range stats.Skipped {
		reasons = append(reasons, reason)
	}
	sort.Strings(reasons)
	for _, reason := range reasons {
		fmt.Printf("  skipped %d: %s\n", stats.Skipped[reason], reason)
	}
	if len(stats.Refusals) == 0 {
		return 0
	}
	fmt.Printf("GAPS: %d record(s) refused by the ledger; no journal entry exists for them\n", len(stats.Refusals))
	for _, gap := range stats.Refusals {
		fmt.Printf("  gap %s %s: %s\n", gap.RecordType, gap.RecordID, gap.Reason)
	}
	return 1
}
