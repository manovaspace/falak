package identity

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/config"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/migrations"
	"github.com/manovaspace/fryto-ops/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestInternalIdentityReadsThroughOrganizationScopedStore keeps the
// service-to-service API on a real Postgres store after the contract and RLS
// migrations. The X-Org-ID header must reach the store context so the
// connection wrapper sets app.org_id for the read.
func TestInternalIdentityReadsThroughOrganizationScopedStore(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	store := NewPostgresAccessStore(db)
	ctx := tenancy.WithOrg(context.Background(), config.DefaultOrganizationID)
	if err := store.TouchSubject(ctx, "internal-user"); err != nil {
		t.Fatalf("touch subject: %v", err)
	}
	if err := store.SetDisplayName(ctx, "internal-user", "Internal User"); err != nil {
		t.Fatalf("set display name: %v", err)
	}

	app := newInternalTestApp(store, internalTestToken)
	org := config.DefaultOrganizationID.String()

	roles := internalRequestWithOrg(t, app, http.MethodGet, "/internal/identity/v1/roles?subject=internal-user", internalTestToken, org, "")
	if roles.StatusCode != http.StatusOK {
		t.Fatalf("roles status = %d", roles.StatusCode)
	}
	var rolesBody struct {
		Subject string   `json:"subject"`
		Roles   []string `json:"roles"`
	}
	if err := json.NewDecoder(roles.Body).Decode(&rolesBody); err != nil {
		t.Fatal(err)
	}
	_ = roles.Body.Close()
	if rolesBody.Subject != "internal-user" || len(rolesBody.Roles) != 0 {
		t.Fatalf("roles body = %+v", rolesBody)
	}

	name := internalRequestWithOrg(t, app, http.MethodGet, "/internal/identity/v1/display-name?subject=internal-user", internalTestToken, org, "")
	if name.StatusCode != http.StatusOK {
		t.Fatalf("display-name status = %d", name.StatusCode)
	}
	var nameBody struct {
		DisplayName string `json:"display_name"`
	}
	if err := json.NewDecoder(name.Body).Decode(&nameBody); err != nil {
		t.Fatal(err)
	}
	_ = name.Body.Close()
	if nameBody.DisplayName != "Internal User" {
		t.Fatalf("display name = %q, want Internal User", nameBody.DisplayName)
	}
}
