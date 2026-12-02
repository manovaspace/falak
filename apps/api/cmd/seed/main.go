package main

import (
	"context"
	"errors"
	"log"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/config"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func main() {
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
	identityClient := identity.NewClient(identity.NewPostgresAccessStore(db))
	demoSites, err := structure.SeedDemoSites(ctx, db)
	if err != nil {
		log.Fatal(err)
	}
	siteStore := structure.NewPostgresStore(db)
	sitesAdapter := seedSiteReader{store: siteStore}
	if err := inventory.NewPostgresStore(db, identityClient).WithSites(sitesAdapter).SeedDemoData(ctx); err != nil {
		log.Fatal(err)
	}
	partyStore := parties.NewPostgresStore(db).WithSites(sitesAdapter)
	rateStore := rates.NewPostgresStore(db)
	if err := expenses.SeedDemoExpenses(ctx, db, expenses.DemoSeedDeps{
		Sites:     expenses.DemoSites{QarenID: demoSites.QarenID, SalmanID: demoSites.SalmanID},
		Subjects:  identityClient,
		Parties:   seedPartyWriter{store: partyStore},
		PartyRead: httpapi.NewPartyReaderPort(partyStore),
		Rates:     seedRateWriter{store: rateStore},
		RateRead:  httpapi.NewRatePort(rateStore),
	}); err != nil {
		log.Fatal(err)
	}
	log.Print("development structure, inventory and expense samples inserted; schema migration remains a separate command")
}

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
