package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/app"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestPartySiteScopedManagerAndExpenseSync verifies ADR-089 site-manager scoping
// on party engagements and the one-release sync from /api/v1/providers and
// /api/v1/accounts into the parties directory.
func TestPartySiteScopedManagerAndExpenseSync(t *testing.T) {
	mode := newModeServer(t, app.ModeAll)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	siteStore := structure.NewPostgresStore(mode.db)
	siteA, err := siteStore.DefaultSite(ctx)
	if err != nil {
		t.Fatalf("default site: %v", err)
	}
	siteB, err := siteStore.CreateSite(ctx, structure.CreateSiteInput{
		Name: "سایت دیگر " + uuid.NewString()[:8],
		Type: structure.SiteBranch,
	})
	if err != nil {
		t.Fatalf("create site B: %v", err)
	}

	// Admin creates a staff party via API.
	createPartyResp := mode.requestAs(t, mode.token, http.MethodPost, "/api/v1/parties",
		`{"kind":"person","display_name":"Site Staff Member","roles":[{"role":"staff"}]}`,
		"application/json")
	defer func() { _ = createPartyResp.Body.Close() }()
	if createPartyResp.StatusCode != fiber.StatusCreated {
		body, _ := io.ReadAll(createPartyResp.Body)
		t.Fatalf("create party status = %d, body = %s", createPartyResp.StatusCode, body)
	}
	var staffParty parties.Party
	if err := json.NewDecoder(createPartyResp.Body).Decode(&staffParty); err != nil {
		t.Fatal(err)
	}

	// Admin attaches an engagement at site B that the site-A manager must not see or edit.
	addBResp := mode.requestAs(t, mode.token, http.MethodPost, fmt.Sprintf("/api/v1/parties/%s/engagements", staffParty.ID),
		fmt.Sprintf(`{"site_id":%q,"type":"part_time","label":"Site B shift"}`, siteB.ID),
		"application/json")
	defer func() { _ = addBResp.Body.Close() }()
	if addBResp.StatusCode != fiber.StatusCreated {
		body, _ := io.ReadAll(addBResp.Body)
		t.Fatalf("admin create site B engagement = %d, body = %s", addBResp.StatusCode, body)
	}
	var engB parties.Engagement
	if err := json.NewDecoder(addBResp.Body).Decode(&engB); err != nil {
		t.Fatal(err)
	}

	// Grant site_manager on site A.
	allMode := &apiMode{identity: mode, inventory: mode, expenses: mode, token: mode.token, noRole: mode.noRoleToken}
	managerToken := signModeToken(t, allMode, "party-site-mgr")
	accessStore := identity.NewPostgresAccessStore(mode.db)
	if err := accessStore.TouchSubject(ctx, "party-site-mgr"); err != nil {
		t.Fatal(err)
	}
	if _, err := accessStore.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
		Subject:      "party-site-mgr",
		Role:         string(identity.RoleSiteManager),
		ScopeType:    string(identity.ScopeSite),
		ScopeID:      siteA.ID.String(),
		ActorSubject: "test-setup",
	}); err != nil {
		t.Fatal(err)
	}

	// Site-A manager can add an engagement on site A.
	addAResp := mode.requestAs(t, managerToken, http.MethodPost, fmt.Sprintf("/api/v1/parties/%s/engagements", staffParty.ID),
		fmt.Sprintf(`{"site_id":%q,"type":"full_time","label":"Site A lead"}`, siteA.ID),
		"application/json")
	defer func() { _ = addAResp.Body.Close() }()
	if addAResp.StatusCode != fiber.StatusCreated {
		body, _ := io.ReadAll(addAResp.Body)
		t.Fatalf("site_manager create site A engagement = %d, body = %s", addAResp.StatusCode, body)
	}
	var engA parties.Engagement
	if err := json.NewDecoder(addAResp.Body).Decode(&engA); err != nil {
		t.Fatal(err)
	}

	// Site-A manager is refused when creating on site B.
	denyCreateB := mode.requestAs(t, managerToken, http.MethodPost, fmt.Sprintf("/api/v1/parties/%s/engagements", staffParty.ID),
		fmt.Sprintf(`{"site_id":%q,"type":"daily"}`, siteB.ID),
		"application/json")
	_ = denyCreateB.Body.Close()
	if denyCreateB.StatusCode != fiber.StatusForbidden {
		t.Fatalf("site_manager create on site B = %d, want 403", denyCreateB.StatusCode)
	}

	// Site-A manager is refused when updating site B engagement.
	denyPatchB := mode.requestAs(t, managerToken, http.MethodPatch, fmt.Sprintf("/api/v1/parties/%s/engagements/%s", staffParty.ID, engB.ID),
		`{"label":"Hijacked"}`,
		"application/json")
	_ = denyPatchB.Body.Close()
	if denyPatchB.StatusCode != fiber.StatusForbidden {
		t.Fatalf("site_manager patch site B engagement = %d, want 403", denyPatchB.StatusCode)
	}

	// Site-A manager lists engagements and sees only site A's engagement.
	listEngResp := mode.requestAs(t, managerToken, http.MethodGet, fmt.Sprintf("/api/v1/parties/%s/engagements", staffParty.ID), "", "")
	defer func() { _ = listEngResp.Body.Close() }()
	if listEngResp.StatusCode != fiber.StatusOK {
		t.Fatalf("list engagements status = %d", listEngResp.StatusCode)
	}
	var visibleEngs []parties.Engagement
	if err := json.NewDecoder(listEngResp.Body).Decode(&visibleEngs); err != nil {
		t.Fatal(err)
	}
	if len(visibleEngs) != 1 || visibleEngs[0].ID != engA.ID {
		t.Fatalf("visible engagements for site_manager = %+v, want only %s", visibleEngs, engA.ID)
	}

	// One-release /api/v1/providers syncs same-ID supplier party.
	provResp := mode.requestAs(t, mode.token, http.MethodPost, "/api/v1/providers",
		`{"name":"Sync Supplier Co","description":"Wholesale","phone":"+982188776655"}`,
		"application/json")
	defer func() { _ = provResp.Body.Close() }()
	if provResp.StatusCode != fiber.StatusCreated {
		body, _ := io.ReadAll(provResp.Body)
		t.Fatalf("POST /api/v1/providers status = %d, body = %s", provResp.StatusCode, body)
	}
	var provider struct {
		ID          string  `json:"id"`
		Name        string  `json:"name"`
		Description *string `json:"description"`
		Phone       *string `json:"phone"`
		IsActive    bool    `json:"is_active"`
	}
	if err := json.NewDecoder(provResp.Body).Decode(&provider); err != nil {
		t.Fatal(err)
	}
	if provider.Name != "Sync Supplier Co" || !provider.IsActive {
		t.Fatalf("unexpected provider response: %+v", provider)
	}

	patchProv := mode.requestAs(t, mode.token, http.MethodPatch, "/api/v1/providers/"+provider.ID,
		`{"name":"Sync Supplier Updated","phone":"+982199001122"}`,
		"application/json")
	_ = patchProv.Body.Close()
	if patchProv.StatusCode != fiber.StatusOK {
		t.Fatalf("PATCH /api/v1/providers status = %d", patchProv.StatusCode)
	}

	syncedPartyResp := mode.requestAs(t, mode.token, http.MethodGet, "/api/v1/parties/"+provider.ID, "", "")
	defer func() { _ = syncedPartyResp.Body.Close() }()
	if syncedPartyResp.StatusCode != fiber.StatusOK {
		body, _ := io.ReadAll(syncedPartyResp.Body)
		t.Fatalf("GET synced supplier party = %d, body = %s", syncedPartyResp.StatusCode, body)
	}
	var syncedParty parties.Party
	if err := json.NewDecoder(syncedPartyResp.Body).Decode(&syncedParty); err != nil {
		t.Fatal(err)
	}
	if syncedParty.ID.String() != provider.ID || syncedParty.DisplayName != "Sync Supplier Updated" || syncedParty.Mobile == nil || *syncedParty.Mobile != "+982199001122" {
		t.Fatalf("synced supplier party = %+v, want id %s", syncedParty, provider.ID)
	}
	if len(syncedParty.Roles) != 1 || syncedParty.Roles[0].Role != parties.RoleSupplier {
		t.Fatalf("synced supplier party roles = %+v, want [supplier]", syncedParty.Roles)
	}
	var expProvCount, partyRowCount int
	if err := mode.db.QueryRow(`SELECT COUNT(*) FROM expenses.providers WHERE org_id = $1 AND id = $2`, testutil.OrgID, provider.ID).Scan(&expProvCount); err != nil {
		t.Fatal(err)
	}
	if err := mode.db.QueryRow(`SELECT COUNT(*) FROM parties.parties WHERE org_id = $1 AND id = $2`, testutil.OrgID, provider.ID).Scan(&partyRowCount); err != nil {
		t.Fatal(err)
	}
	if expProvCount != 1 || partyRowCount != 1 {
		t.Fatalf("synced row counts for %s = providers:%d parties:%d, want 1/1", provider.ID, expProvCount, partyRowCount)
	}

	// Two accounts with the same holder_name produce one holder party.
	for _, bank := range []string{"Mellat", "Saman"} {
		accResp := mode.requestAs(t, mode.token, http.MethodPost, "/api/v1/accounts",
			fmt.Sprintf(`{"holder_name":"Shared Account Holder","bank_name":%q}`, bank),
			"application/json")
		_ = accResp.Body.Close()
		if accResp.StatusCode != fiber.StatusCreated {
			t.Fatalf("POST /api/v1/accounts (%s) status = %d", bank, accResp.StatusCode)
		}
	}
	searchResp := mode.requestAs(t, mode.token, http.MethodGet, "/api/v1/parties?q="+strings.ReplaceAll("Shared Account Holder", " ", "%20"), "", "")
	defer func() { _ = searchResp.Body.Close() }()
	if searchResp.StatusCode != fiber.StatusOK {
		t.Fatalf("search holder party status = %d", searchResp.StatusCode)
	}
	var searchPage struct {
		Items []parties.Party `json:"items"`
		Total int             `json:"total"`
	}
	if err := json.NewDecoder(searchResp.Body).Decode(&searchPage); err != nil {
		t.Fatal(err)
	}
	if searchPage.Total != 1 || len(searchPage.Items) != 1 {
		t.Fatalf("shared holder party count = %d, want 1", searchPage.Total)
	}
}
