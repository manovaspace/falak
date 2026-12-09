package discrepancies_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity/identitytest"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type staticRoles struct{}

func (staticRoles) Roles(context.Context, string) ([]authorization.Role, error) {
	return []authorization.Role{authorization.Role("admin")}, nil
}

type fakeConversionStore struct {
	discrepancies.Store
	items []discrepancies.SupplierUnitConversion
	last  discrepancies.UpsertUnitConversionInput
	delID uuid.UUID
}

func (f *fakeConversionStore) UpsertUnitConversion(_ context.Context, in discrepancies.UpsertUnitConversionInput) (discrepancies.SupplierUnitConversion, error) {
	f.last = in
	return discrepancies.SupplierUnitConversion{
		ID:              uuid.New(),
		SupplierPartyID: in.SupplierPartyID,
		ItemID:          in.ItemID,
		SupplierUnit:    in.SupplierUnit,
		StockUnit:       in.StockUnit,
		Factor:          in.Factor,
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}, nil
}
func (f *fakeConversionStore) ListUnitConversions(context.Context, discrepancies.UnitConversionFilter) ([]discrepancies.SupplierUnitConversion, error) {
	return f.items, nil
}
func (f *fakeConversionStore) DeleteUnitConversion(_ context.Context, id uuid.UUID) error {
	f.delID = id
	return nil
}

func newUnitConversionTestApp(t *testing.T, store discrepancies.Store, perms ...authorization.Permission) (*fiber.App, string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"conv-test-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	evaluator, err := identity.NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}
	grants := make([]identitytest.Grant, 0, len(perms))
	for _, p := range perms {
		grants = append(grants, identitytest.Grant{Permission: p})
	}
	orgID := uuid.New()
	auth := identity.Authenticator{
		FallbackOrg: orgID,
		Verifier:    verifier,
		Repository:  identity.Repository{Roles: staticRoles{}},
		Authorizer:  identitytest.Stub{Grants: grants},
		Evaluator:   evaluator,
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	api := app.Group("/api/v1")
	discrepancies.Handler{Store: store, Auth: auth}.RegisterRoutes(api)
	tok, err := orbittoken.SignAccessTokenWithOrg(key, "conv-test-key", "user-1", orgID.String(), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return app, tok
}

func TestUnitConversionsRoutesPermissionsAndValidation(t *testing.T) {
	store := &fakeConversionStore{
		items: []discrepancies.SupplierUnitConversion{},
	}
	supplierID := uuid.New()
	itemID := uuid.New()

	// Caller with only discrepancies.read may list, but PUT and DELETE return 403.
	readerApp, readerTok := newUnitConversionTestApp(t, store, identity.PermDiscrepanciesRead)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/discrepancies/unit-conversions", nil)
	req.Header.Set("Authorization", "Bearer "+readerTok)
	resp, err := readerApp.Test(req)
	if err != nil {
		t.Fatalf("GET unit-conversions: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("GET status = %d, want 200, body=%s", resp.StatusCode, string(b))
	}

	putBody := `{"supplier_party_id":"` + supplierID.String() + `","item_id":"` + itemID.String() + `","supplier_unit":"crate","stock_unit":"kg","factor":"12"}`
	putReq := httptest.NewRequest(http.MethodPut, "/api/v1/discrepancies/unit-conversions", strings.NewReader(putBody))
	putReq.Header.Set("Content-Type", "application/json")
	putReq.Header.Set("Authorization", "Bearer "+readerTok)
	putResp, err := readerApp.Test(putReq)
	if err != nil {
		t.Fatalf("PUT unit-conversions: %v", err)
	}
	if putResp.StatusCode != http.StatusForbidden {
		t.Fatalf("PUT without inventory.catalog.manage status = %d, want 403", putResp.StatusCode)
	}

	// Caller with inventory.catalog.manage may list, upsert, and delete.
	mgrApp, mgrTok := newUnitConversionTestApp(t, store, identity.PermInventoryCatalogManage, identity.PermInventoryCatalogRead)
	putReq2 := httptest.NewRequest(http.MethodPut, "/api/v1/discrepancies/unit-conversions", strings.NewReader(putBody))
	putReq2.Header.Set("Content-Type", "application/json")
	putReq2.Header.Set("Authorization", "Bearer "+mgrTok)
	putResp2, err := mgrApp.Test(putReq2)
	if err != nil {
		t.Fatalf("PUT unit-conversions as manager: %v", err)
	}
	if putResp2.StatusCode != http.StatusOK {
		t.Fatalf("PUT status = %d, want 200", putResp2.StatusCode)
	}
	if store.last.SupplierUnit != "crate" || store.last.Factor != "12" {
		t.Fatalf("stored = %+v, want crate/12", store.last)
	}

	delID := uuid.New()
	delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/discrepancies/unit-conversions/"+delID.String(), nil)
	delReq.Header.Set("Authorization", "Bearer "+mgrTok)
	delResp, err := mgrApp.Test(delReq)
	if err != nil {
		t.Fatalf("DELETE unit-conversions: %v", err)
	}
	if delResp.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE status = %d, want 204", delResp.StatusCode)
	}
	if store.delID != delID {
		t.Fatalf("deleted id = %s, want %s", store.delID, delID)
	}
}
