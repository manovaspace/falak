package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/modules/tenantdata"
	"github.com/manovaspace/falak/apps/api/internal/platform/config"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/falak/apps/api/internal/platform/storage"
	"github.com/manovaspace/orbit-auth/tenancy"
)

var (
	previewSeedNamespace  = uuid.MustParse("8f9b4a10-2c3d-4e5f-9a1b-7c8d9e0f1a2b")
	expensesSeedNamespace = uuid.MustParse("6a34b7d1-9e2c-4f58-8d17-2f0c5b9e4a63")
)

type seedOptions struct {
	Mode              string
	ReferenceDate     time.Time
	UploadAttachments bool
}

func main() {
	dateFlag := flag.String("date", "", "Asia/Tehran reference date YYYY-MM-DD (default: today)")
	modeFlag := flag.String("mode", "full", "seed mode: full (default, all modules) or m1 (legacy M1 fixture)")
	uploadFlag := flag.Bool("upload-attachments", false, "upload placeholder attachment bytes to configured S3 storage")
	offsetDays := flag.Int("offset-days", 0, "days relative to -date (or today)")
	profile := flag.String("profile", "restaurant", "seed profile for m1/tenantdata: restaurant or generic")
	primarySite := flag.String("primary-site", "", "override primary site name (m1/tenantdata)")
	secondarySite := flag.String("secondary-site", "", "override secondary site name (m1/tenantdata)")
	resetFirst := flag.Bool("reset", false, "factory-reset tenant data before seeding")
	flag.Parse()

	var refDate time.Time
	if strings.TrimSpace(*dateFlag) != "" {
		parsed, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(*dateFlag), tehranLoc())
		if err != nil {
			log.Fatalf("invalid -date %q (want YYYY-MM-DD): %v", *dateFlag, err)
		}
		refDate = parsed
	} else {
		now := time.Now().In(tehranLoc())
		refDate = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, tehranLoc())
	}
	if *offsetDays != 0 {
		refDate = refDate.AddDate(0, 0, *offsetDays)
	}

	mode := strings.ToLower(strings.TrimSpace(*modeFlag))
	if mode != "full" && mode != "m1" {
		log.Fatalf("invalid -mode %q (want full or m1)", *modeFlag)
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
	orgID, err := config.RequiredOrganizationIDFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	// The seed has no request to inherit an organization from.
	ctx := tenancy.WithOrg(context.Background(), orgID)

	if *resetFirst {
		svc := &tenantdata.Service{DB: db}
		if _, err := svc.Reset(ctx, orgID, "cli:seed", "cmd/seed --reset"); err != nil {
			log.Fatal(err)
		}
	}

	if mode == "m1" && (strings.TrimSpace(*profile) != "restaurant" || strings.TrimSpace(*primarySite) != "" || strings.TrimSpace(*secondarySite) != "") {
		partyStore := parties.NewPostgresStore(db)
		rateStore := rates.NewPostgresStore(db)
		svc := &tenantdata.Service{
			DB:        db,
			PartyRead: httpapi.NewPartyReaderPort(partyStore),
			RateRead:  httpapi.NewRatePort(rateStore),
			Now:       func() time.Time { return refDate },
		}
		res, err := svc.Seed(ctx, orgID, tenantdata.SeedOptions{
			Profile:           *profile,
			PrimarySiteName:   *primarySite,
			SecondarySiteName: *secondarySite,
		}, "cli:seed", "cmd/seed")
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("tenant seed completed: action=%s org=%s profile=%s anchor=%s sites=%v", res.Action, res.OrgID, res.Profile, res.AnchorDate, res.Sites)
		return
	}

	if err := runSeed(ctx, db, seedOptions{
		Mode:              mode,
		ReferenceDate:     refDate,
		UploadAttachments: *uploadFlag,
	}); err != nil {
		log.Fatal(err)
	}
	log.Printf("seed completed (mode=%s, ref_date=%s); schema migration remains a separate command", mode, refDate.Format("2006-01-02"))
}

func runSeed(ctx context.Context, db *sql.DB, opts seedOptions) error {
	identityClient := identity.NewClient(identity.NewPostgresAccessStore(db))
	demoSites, err := structure.SeedDemoSites(ctx, db)
	if err != nil {
		return fmt.Errorf("seed demo sites: %w", err)
	}
	siteStore := structure.NewPostgresStore(db)
	sitesAdapter := seedSiteReader{store: siteStore}
	partyStore := parties.NewPostgresStore(db).WithSites(sitesAdapter)
	rateStore := rates.NewPostgresStore(db)

	expDeps := expenses.DemoSeedDeps{
		Sites:     expenses.DemoSites{QarenID: demoSites.QarenID, SalmanID: demoSites.SalmanID},
		Subjects:  identityClient,
		Parties:   seedPartyWriter{store: partyStore},
		PartyRead: httpapi.NewPartyReaderPort(partyStore),
		Rates:     seedRateWriter{store: rateStore},
		RateRead:  httpapi.NewRatePort(rateStore),
	}

	if opts.Mode == "m1" {
		if err := inventory.NewPostgresStore(db, identityClient).WithSites(sitesAdapter).SeedDemoData(ctx); err != nil {
			return err
		}
		return expenses.SeedDemoExpenses(ctx, db, expDeps)
	}

	if err := seedPreviewEntitlementsAndBranding(ctx, db); err != nil {
		return err
	}
	if err := inventory.NewPostgresStore(db, identityClient).WithSites(sitesAdapter).SeedDemoDataAt(ctx, opts.ReferenceDate); err != nil {
		return err
	}
	if err := expenses.SeedDemoExpensesAt(ctx, db, expDeps, opts.ReferenceDate); err != nil {
		return err
	}
	orgID := tenancy.MustOrg(ctx)
	itemRefs := expenses.PreviewInventoryItemRefs{
		WholeChickenID: inventory.DemoItemIDForOrg(orgID, "PRO-CHK-WHL"),
		ChickenThighID: inventory.DemoItemIDForOrg(orgID, "PRO-CHK-THG"),
		FryingOilID:    inventory.DemoItemIDForOrg(orgID, "OIL-SUN-FRY"),
	}
	if err := expenses.SeedPreviewFinanceDepth(ctx, db, expDeps, itemRefs, opts.ReferenceDate); err != nil {
		return err
	}
	if err := seedPreviewSales(ctx, db, demoSites, partyStore, rateStore, identityClient, opts.ReferenceDate); err != nil {
		return err
	}
	discStore := discrepancies.NewPostgresStore(db)
	if err := seedPreviewAssets(ctx, db, demoSites, discStore, opts.ReferenceDate); err != nil {
		return err
	}
	if err := seedPreviewPeople(ctx, db, demoSites, partyStore, rateStore, identityClient, opts.ReferenceDate); err != nil {
		return err
	}
	if err := seedPreviewOps(ctx, db, demoSites, discStore, identityClient, opts.ReferenceDate); err != nil {
		return err
	}
	if err := seedPreviewLedgerAndFiscalPeriod(ctx, db, opts.ReferenceDate); err != nil {
		return err
	}
	if opts.UploadAttachments {
		if err := uploadSeedAttachmentPlaceholders(ctx, db); err != nil {
			return err
		}
	}
	return nil
}

func uploadSeedAttachmentPlaceholders(ctx context.Context, db *sql.DB) error {
	s3Endpoint := strings.TrimRight(strings.TrimSpace(os.Getenv("S3_ENDPOINT")), "/")
	s3Region := strings.TrimSpace(os.Getenv("S3_REGION"))
	s3Bucket := strings.TrimSpace(os.Getenv("S3_BUCKET"))
	s3AccessKeyID := strings.TrimSpace(os.Getenv("S3_ACCESS_KEY_ID"))
	s3SecretAccessKey := strings.TrimSpace(os.Getenv("S3_SECRET_ACCESS_KEY"))
	if s3Endpoint == "" || s3Bucket == "" || s3AccessKeyID == "" || s3SecretAccessKey == "" {
		return errors.New("S3_ENDPOINT, S3_BUCKET, S3_ACCESS_KEY_ID, and S3_SECRET_ACCESS_KEY are required when -upload-attachments is set")
	}
	objStore, err := storage.NewS3Store(ctx, storage.S3Config{
		Endpoint:        s3Endpoint,
		Region:          s3Region,
		Bucket:          s3Bucket,
		AccessKeyID:     s3AccessKeyID,
		SecretAccessKey: s3SecretAccessKey,
	})
	if err != nil {
		return fmt.Errorf("open s3 store: %w", err)
	}
	org := tenancy.MustOrg(ctx)
	rows, err := db.QueryContext(ctx, `SELECT object_key, media_type, size_bytes FROM expenses.attachments WHERE org_id = $1 AND object_key LIKE 'seed/%'`, org)
	if err != nil {
		return fmt.Errorf("list seed attachments: %w", err)
	}
	defer func() { _ = rows.Close() }()
	type attRow struct {
		key       string
		mediaType string
		sizeBytes int64
	}
	var items []attRow
	for rows.Next() {
		var r attRow
		var size sql.NullInt64
		if err := rows.Scan(&r.key, &r.mediaType, &size); err != nil {
			return err
		}
		r.sizeBytes = size.Int64
		items = append(items, r)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, it := range items {
		payload := seedAttachmentPlaceholder(it.mediaType, it.sizeBytes)
		if err := objStore.Put(ctx, it.key, bytes.NewReader(payload), int64(len(payload)), it.mediaType); err != nil {
			return fmt.Errorf("upload %s: %w", it.key, err)
		}
	}
	return nil
}

func seedAttachmentPlaceholder(mediaType string, size int64) []byte {
	if size < 0 {
		size = 0
	}
	if strings.Contains(strings.ToLower(mediaType), "pdf") {
		return paddedPDF(int(size))
	}
	return paddedJPEG(int(size))
}

func paddedPDF(size int) []byte {
	const header = "%PDF-1.4\n"
	const footer = "%%EOF\n"
	const minSize = len(header) + len(footer)
	if size < minSize {
		size = minSize
	}
	buf := make([]byte, 0, size)
	buf = append(buf, header...)
	remaining := size - minSize
	for remaining >= 2 {
		chunk := remaining
		if chunk > 1016 {
			chunk = 1016
		}
		buf = append(buf, '%')
		buf = append(buf, bytes.Repeat([]byte(" "), chunk-2)...)
		buf = append(buf, '\n')
		remaining -= chunk
	}
	if remaining == 1 {
		buf = append(buf, '\n')
	}
	buf = append(buf, footer...)
	return buf
}

func paddedJPEG(size int) []byte {
	const baseSize = 22
	if size < baseSize {
		size = baseSize
	}
	// SOI, JFIF APP0 (length 16, 14-byte payload) and EOI form the smallest
	// valid placeholder. Extra bytes become COM segments so the file stays
	// structurally valid for any requested size.
	app0 := []byte{0xff, 0xe0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00, 0x01, 0x01, 0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00}
	buf := make([]byte, 0, size)
	buf = append(buf, 0xff, 0xd8)
	extras := size - baseSize
	if extras > 3 {
		buf = append(buf, app0...)
		for extras > 0 {
			take := extras
			if take > 65537 {
				take = 65537
			}
			if rest := extras - take; rest > 0 && rest < 4 {
				take = extras - 4
			}
			space := take - 4
			segLen := space + 2
			buf = append(buf, 0xff, 0xfe, byte(segLen>>8), byte(segLen))
			buf = append(buf, bytes.Repeat([]byte(" "), space)...)
			extras -= take
		}
	} else {
		app0[3] = byte(16 + extras)
		buf = append(buf, app0...)
		buf = append(buf, bytes.Repeat([]byte(" "), extras)...)
	}
	buf = append(buf, 0xff, 0xd9)
	return buf
}

func tehranLoc() *time.Location {
	return time.FixedZone("Asia/Tehran", 3*3600+30*60)
}

func previewSeedID(parts ...string) uuid.UUID {
	return uuid.NewSHA1(previewSeedNamespace, []byte(strings.Join(parts, "|")))
}

func previewExpensesSeedID(parts ...string) uuid.UUID {
	return uuid.NewSHA1(expensesSeedNamespace, []byte(strings.Join(parts, "|")))
}

func strPtr(s string) *string { return &s }

type seedSiteReader struct{ store *structure.PostgresStore }

func (a seedSiteReader) ListStructureSites(ctx context.Context) ([]inventory.SiteRef, error) {
	sites, err := a.store.ListSites(ctx, false)
	if err != nil {
		return nil, err
	}
	out := make([]inventory.SiteRef, 0, len(sites))
	for _, s := range sites {
		out = append(out, inventory.SiteRef{ID: s.ID, Name: s.Name, Active: s.Active})
	}
	return out, nil
}

func (a seedSiteReader) StructureSiteExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return a.store.SiteExists(ctx, id)
}

type seedPartyWriter struct{ store *parties.PostgresStore }

func (a seedPartyWriter) EnsureSeedParty(ctx context.Context, spec expenses.FrytoPartySpec) error {
	_, err := a.store.GetParty(ctx, spec.ID)
	if err == nil {
		return nil
	}
	if !errors.Is(err, parties.ErrNotFound) {
		return err
	}
	roles := make([]parties.RoleInput, 0, len(spec.Roles))
	for _, r := range spec.Roles {
		roles = append(roles, parties.RoleInput{
			Role:  parties.PartyRole(r.Role),
			Since: r.Since,
			Until: r.Until,
		})
	}
	details := make([]parties.PaymentDetailInput, 0, len(spec.PaymentDetails))
	for _, pd := range spec.PaymentDetails {
		id := pd.ID
		details = append(details, parties.PaymentDetailInput{
			ID:           &id,
			Kind:         parties.PaymentDetailKind(pd.Kind),
			Value:        pd.Value,
			BankCode:     pd.BankCode,
			HolderName:   pd.HolderName,
			IsDefault:    pd.IsDefault,
			ActorSubject: "seed-finance",
		})
	}
	engagements := make([]parties.EngagementInput, 0, len(spec.Engagements))
	for _, eg := range spec.Engagements {
		engagements = append(engagements, parties.EngagementInput{
			SiteID:       eg.SiteID,
			Type:         parties.EngagementType(eg.Type),
			Label:        eg.Label,
			Position:     eg.Position,
			StartsOn:     eg.StartsOn,
			ActorSubject: "seed-finance",
		})
	}
	_, err = a.store.CreateParty(ctx, parties.CreatePartyInput{
		ID:             &spec.ID,
		Kind:           parties.PartyKind(spec.Kind),
		DisplayName:    spec.DisplayName,
		FirstName:      spec.FirstName,
		LastName:       spec.LastName,
		NationalCode:   spec.NationalCode,
		Mobile:         spec.Mobile,
		Description:    spec.Description,
		Roles:          roles,
		PaymentDetails: details,
		Engagements:    engagements,
		ActorSubject:   "seed-finance",
	})
	return err
}

type seedRateWriter struct{ store *rates.PostgresStore }

func (a seedRateWriter) EnsureSeedManualQuote(ctx context.Context, q expenses.FrytoRateQuoteSpec) error {
	_, err := a.store.InsertManualQuote(ctx, rates.ManualQuoteInput{
		UnitCode:  q.UnitCode,
		RateInIRR: q.RateInIRR,
		QuotedAt:  q.QuotedAt,
		Actor:     q.Actor,
		Reason:    q.Reason,
	})
	if errors.Is(err, rates.ErrQuoteConflict) {
		return nil
	}
	return err
}
