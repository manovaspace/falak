package httpapi

import (
	"context"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestPartyReaderSearchPartyIDsContract pins the cross-module PartyReader.SearchPartyIDs
// adapter contract (ADR-052): nil-store safety, search_norm matching, literal LIKE
// wildcards, inactive party inclusion, and strict org isolation.
func TestPartyReaderSearchPartyIDsContract(t *testing.T) {
	nilPort := NewPartyReaderPort(nil)
	gotNil, err := nilPort.SearchPartyIDs(context.Background(), "test")
	if err != nil || gotNil != nil {
		t.Fatalf("nil store SearchPartyIDs = (%v, %v), want (nil, nil)", gotNil, err)
	}

	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	orgA := testutil.OrgID
	orgB := uuid.MustParse("00000000-0000-4000-8000-000000000099")
	if _, err := db.Exec(`INSERT INTO provisioning.orgs (org_id, source, name, slug) VALUES ($1, 'test', 'Org B', 'org-b-port') ON CONFLICT (org_id) DO NOTHING`, orgB); err != nil {
		t.Fatalf("seed org B: %v", err)
	}

	store := parties.NewPostgresStore(db)
	ctxA := tenancy.WithOrg(context.Background(), orgA)
	ctxB := tenancy.WithOrg(context.Background(), orgB)

	p1, err := store.CreateParty(ctxA, parties.CreatePartyInput{
		Kind: parties.KindOrganization, DisplayName: "تامین‌کننده بهار", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	p2, err := store.CreateParty(ctxA, parties.CreatePartyInput{
		Kind: parties.KindPerson, DisplayName: "شرکت 100% پارس", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	isFalse := false
	if _, err := store.UpdateParty(ctxA, p2.ID, parties.UpdatePartyInput{
		ExpectedVersion: p2.Version,
		IsActive:        &isFalse,
		ActorSubject:    "setup",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateParty(ctxB, parties.CreatePartyInput{
		Kind: parties.KindOrganization, DisplayName: "تامین‌کننده بهار", ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}

	port := NewPartyReaderPort(store)

	blank, err := port.SearchPartyIDs(ctxA, "   ")
	if err != nil || len(blank) != 0 {
		t.Fatalf("blank search = (%v, %v), want empty", blank, err)
	}

	normMatch, err := port.SearchPartyIDs(ctxA, "تامينكننده")
	if err != nil || !slices.Equal(normMatch, []uuid.UUID{p1.ID}) {
		t.Fatalf("norm search = (%v, %v), want [%s]", normMatch, err, p1.ID)
	}

	wildcardMatch, err := port.SearchPartyIDs(ctxA, "100%")
	if err != nil || !slices.Equal(wildcardMatch, []uuid.UUID{p2.ID}) {
		t.Fatalf("wildcard search = (%v, %v), want [%s]", wildcardMatch, err, p2.ID)
	}
}
