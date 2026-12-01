package sales_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/sales"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type partyPortAdapter struct{ store parties.Store }

func (a partyPortAdapter) PartyExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return a.store.PartyExists(ctx, id)
}

func (a partyPortAdapter) PartyNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	return a.store.PartyNames(ctx, ids)
}

func TestProvisioningSeedsDefaultSalesChannelsIdempotently(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	orgID := uuid.New()
	prov := provisioning.NewStore(db, []entitlements.Module{entitlements.ModuleInventory, entitlements.ModuleFinance}, "pilot")
	if err := prov.ProvisionOrg(context.Background(), orgID); err != nil {
		t.Fatalf("ProvisionOrg: %v", err)
	}
	if err := prov.ProvisionOrg(context.Background(), orgID); err != nil {
		t.Fatalf("second ProvisionOrg: %v", err)
	}

	orgCtx := tenancy.WithOrg(context.Background(), orgID)
	store := sales.NewPostgresStore(db)
	channels, err := store.ListChannels(orgCtx, true)
	if err != nil {
		t.Fatalf("ListChannels: %v", err)
	}
	if len(channels) != 2 {
		t.Fatalf("seeded channels count = %d, want 2: %+v", len(channels), channels)
	}
	byKind := make(map[sales.ChannelKind]sales.Channel, len(channels))
	for _, ch := range channels {
		byKind[ch.Kind] = ch
	}
	if ch, ok := byKind[sales.KindDineIn]; !ok || ch.Name != "سالن" || !ch.IsActive {
		t.Fatalf("dine_in channel = %+v (ok=%t), want active سالن", ch, ok)
	}
	if ch, ok := byKind[sales.KindTakeaway]; !ok || ch.Name != "بیرون‌بر" || !ch.IsActive {
		t.Fatalf("takeaway channel = %+v (ok=%t), want active بیرون‌بر", ch, ok)
	}
}

func TestSalesChannelsPostgresCRUDAndTenancyIsolation(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	orgA := uuid.New()
	orgB := uuid.New()
	prov := provisioning.NewStore(db, []entitlements.Module{entitlements.ModuleInventory, entitlements.ModuleFinance}, "pilot")
	if err := prov.ProvisionOrg(context.Background(), orgA); err != nil {
		t.Fatalf("provision orgA: %v", err)
	}
	if err := prov.ProvisionOrg(context.Background(), orgB); err != nil {
		t.Fatalf("provision orgB: %v", err)
	}

	ctxA := tenancy.WithOrg(context.Background(), orgA)
	ctxB := tenancy.WithOrg(context.Background(), orgB)

	partyStore := parties.NewPostgresStore(db)
	snappParty, err := partyStore.CreateParty(ctxA, parties.CreatePartyInput{
		Kind:         parties.KindOrganization,
		DisplayName:  "اسنپ‌فود",
		ActorSubject: "admin-a",
	})
	if err != nil {
		t.Fatalf("create orgA party: %v", err)
	}

	// Setup HTTP app with real Postgres + RLS + Authenticator for handler tenancy test.
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"sales-it-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	access := identity.NewPostgresAccessStore(db)
	authorizer, err := identity.NewAuthorizerWithScopes(identity.NewPostgresAuthorizationStore(db), nil)
	if err != nil {
		t.Fatal(err)
	}
	evaluator, err := identity.NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}
	if err := access.TouchSubject(ctxA, "owner-a"); err != nil {
		t.Fatal(err)
	}
	if _, err := access.CreateRoleAssignmentEntry(ctxA, identity.CreateRoleAssignmentInput{
		Subject:      "owner-a",
		Role:         string(identity.RoleOwner),
		ActorSubject: "test-setup",
	}); err != nil {
		t.Fatal(err)
	}
	if err := access.TouchSubject(ctxB, "owner-b"); err != nil {
		t.Fatal(err)
	}
	if _, err := access.CreateRoleAssignmentEntry(ctxB, identity.CreateRoleAssignmentInput{
		Subject:      "owner-b",
		Role:         string(identity.RoleOwner),
		ActorSubject: "test-setup",
	}); err != nil {
		t.Fatal(err)
	}

	tokenA, err := orbittoken.SignAccessTokenWithOrg(key, "sales-it-key", "owner-a", orgA.String(), time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	tokenB, err := orbittoken.SignAccessTokenWithOrg(key, "sales-it-key", "owner-b", orgB.String(), time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	auth := identity.Authenticator{
		Verifier:        verifier,
		RequireOrgClaim: true,
		Repository:      identity.Repository{Store: access, Roles: identity.NewClient(access)},
		Authorizer:      authorizer,
		Evaluator:       evaluator,
		Provisioning:    prov,
	}
	channelStore := sales.NewPostgresStore(db)
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	sales.Handler{
		Store:          channelStore,
		Parties:        partyPortAdapter{store: partyStore},
		PaymentMethods: stubPaymentMethodProvider{},
		Auth:           auth,
	}.RegisterRoutes(app.Group("/api/v1"))

	req := func(method, path, tok string, body any) *http.Response {
		var raw []byte
		if body != nil {
			var merr error
			raw, merr = json.Marshal(body)
			if merr != nil {
				t.Fatal(merr)
			}
		}
		r := httptest.NewRequest(method, path, bytes.NewReader(raw))
		r.Header.Set("Authorization", "Bearer "+tok)
		if body != nil {
			r.Header.Set("Content-Type", "application/json")
		}
		resp, terr := app.Test(r, fiber.TestConfig{Timeout: 0})
		if terr != nil {
			t.Fatal(terr)
		}
		return resp
	}

	// Create marketplace channel in orgA.
	createResp := req(http.MethodPost, "/api/v1/sales/channels", tokenA, map[string]any{
		"kind":                    "marketplace",
		"name":                    "اسنپ‌فود شعبه مرکز",
		"party_id":                snappParty.ID,
		"commission_basis_points": 1500,
		"settlement_delay_days":   3,
	})
	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("create marketplace channel status = %d, want 201", createResp.StatusCode)
	}
	var created sales.Channel
	if err := json.NewDecoder(createResp.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	_ = createResp.Body.Close()
	if created.PartyName == nil || *created.PartyName != "اسنپ‌فود" {
		t.Fatalf("created.PartyName = %v, want اسنپ‌فود", created.PartyName)
	}

	// Org B cannot see, get, or patch Org A's channel (handler + forced RLS).
	getCross := req(http.MethodGet, "/api/v1/sales/channels/"+created.ID.String(), tokenB, nil)
	_ = getCross.Body.Close()
	if getCross.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-org GET channel status = %d, want 404", getCross.StatusCode)
	}

	patchCross := req(http.MethodPatch, "/api/v1/sales/channels/"+created.ID.String(), tokenB, map[string]any{"name": "hacked"})
	_ = patchCross.Body.Close()
	if patchCross.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-org PATCH channel status = %d, want 404", patchCross.StatusCode)
	}

	// Org B cannot attach Org A's party_id to its own channel.
	crossParty := req(http.MethodPost, "/api/v1/sales/channels", tokenB, map[string]any{
		"kind":     "marketplace",
		"name":     "اسنپ‌فود ب",
		"party_id": snappParty.ID,
	})
	_ = crossParty.Body.Close()
	if crossParty.StatusCode != http.StatusNotFound && crossParty.StatusCode != http.StatusBadRequest {
		t.Fatalf("cross-org party_id create status = %d, want 404 or 400", crossParty.StatusCode)
	}

	// Org B list shows only Org B's 2 seeded channels.
	listBResp := req(http.MethodGet, "/api/v1/sales/channels", tokenB, nil)
	if listBResp.StatusCode != http.StatusOK {
		t.Fatalf("orgB list status = %d, want 200", listBResp.StatusCode)
	}
	var listB []sales.Channel
	if err := json.NewDecoder(listBResp.Body).Decode(&listB); err != nil {
		t.Fatal(err)
	}
	_ = listBResp.Body.Close()
	if len(listB) != 2 {
		t.Fatalf("orgB channels = %d, want 2", len(listB))
	}

	// Deactivate orgA's channel and verify ?include_inactive=true behavior.
	deactResp := req(http.MethodPatch, "/api/v1/sales/channels/"+created.ID.String(), tokenA, map[string]any{"is_active": false})
	if deactResp.StatusCode != http.StatusOK {
		t.Fatalf("deactivate channel status = %d, want 200", deactResp.StatusCode)
	}
	_ = deactResp.Body.Close()

	activeList, err := channelStore.ListChannels(ctxA, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(activeList) != 2 {
		t.Fatalf("orgA active channels = %d, want 2", len(activeList))
	}
	allList, err := channelStore.ListChannels(ctxA, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(allList) != 3 {
		t.Fatalf("orgA all channels = %d, want 3", len(allList))
	}

	// Direct store cross-org read also returns ErrNotFound.
	if _, err := channelStore.GetChannel(ctxB, created.ID); !errors.Is(err, sales.ErrNotFound) {
		t.Fatalf("direct cross-org GetChannel = %v, want ErrNotFound", err)
	}

	// Verify forced RLS is enabled on sales.channels.
	var rlsEnabled, rlsForced bool
	if err := db.QueryRowContext(context.Background(), `
		SELECT relrowsecurity, relforcerowsecurity
		FROM pg_class
		WHERE oid = 'sales.channels'::regclass`).Scan(&rlsEnabled, &rlsForced); err != nil {
		t.Fatal(err)
	}
	if !rlsEnabled || !rlsForced {
		t.Fatalf("sales.channels RLS = (enabled=%t, forced=%t), want (true, true)", rlsEnabled, rlsForced)
	}
}
