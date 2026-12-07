package parties

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// lookupBody decodes a lookup response twice: once as the raw top-level and item
// key sets, and once as the item values.
func lookupBody(t *testing.T, raw []byte) (topKeys []string, items []map[string]json.RawMessage, names []string) {
	t.Helper()
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		t.Fatalf("decode top level (%s): %v", raw, err)
	}
	for k := range top {
		topKeys = append(topKeys, k)
	}
	sort.Strings(topKeys)
	var body struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("decode items (%s): %v", raw, err)
	}
	for _, item := range body.Items {
		var name string
		if err := json.Unmarshal(item["name"], &name); err != nil {
			t.Fatalf("decode item name: %v", err)
		}
		names = append(names, name)
	}
	return topKeys, body.Items, names
}

func lookupGet(t *testing.T, h *partyTestHarness, tok, query string) (int, []byte) {
	t.Helper()
	res := h.do(t, http.MethodGet, "/api/v1/parties/lookup"+query, tok, nil)
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, raw
}

func assignSystemRole(t *testing.T, h *partyTestHarness, subject, role, scopeType, scopeID string) {
	t.Helper()
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	if err := h.access.TouchSubject(ctx, subject); err != nil {
		t.Fatal(err)
	}
	if _, err := h.access.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
		Subject: subject, Role: role, ScopeType: scopeType, ScopeID: scopeID, ActorSubject: "test-setup",
	}); err != nil {
		t.Fatal(err)
	}
}

// TestPartyLookupCashierAndAccountantGetNamesOnly: the real cashier and
// accountant templates reach the lookup, and every item carries exactly the five
// name-level keys. Contact, identifier and payment values never appear in the body.
func TestPartyLookupCashierAndAccountantGetNamesOnly(t *testing.T) {
	h := newPartyTestHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	if _, err := h.store.CreateParty(ctx, CreatePartyInput{
		Kind: KindPerson, DisplayName: "Reza Lookup", NationalCode: strPtr("0088771234"),
		Mobile: strPtr("09123456789"), Email: strPtr("reza.lookup@example.test"),
		ActorSubject: "setup", Roles: []RoleInput{{Role: RoleStaff}},
	}); err != nil {
		t.Fatal(err)
	}
	supplier, err := h.store.CreateParty(ctx, CreatePartyInput{
		Kind: KindOrganization, DisplayName: "Supplier Lookup", ActorSubject: "setup",
		Roles: []RoleInput{{Role: RoleSupplier}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.AddPaymentDetail(ctx, supplier.ID, PaymentDetailInput{
		Kind: PaymentKindIBAN, Value: "IR820540102680020817909876", ActorSubject: "setup",
	}); err != nil {
		t.Fatal(err)
	}

	assignSystemRole(t, h, "lookup-cashier", string(identity.RoleCashier), "", "")
	assignSystemRole(t, h, "lookup-accountant", string(identity.RoleAccountant), "", "")

	for _, subject := range []string{"lookup-cashier", "lookup-accountant"} {
		status, raw := lookupGet(t, h, h.token(t, testutil.OrgID, subject), "?q=Lookup")
		if status != http.StatusOK {
			t.Fatalf("%s lookup status = %d body=%s", subject, status, raw)
		}
		top, items, names := lookupBody(t, raw)
		if strings.Join(top, ",") != "items" {
			t.Fatalf("%s top-level keys = %v, want [items]", subject, top)
		}
		if strings.Join(names, ",") != "Reza Lookup,Supplier Lookup" {
			t.Fatalf("%s names = %v", subject, names)
		}
		for _, item := range items {
			keys := make([]string, 0, len(item))
			for k := range item {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			if strings.Join(keys, ",") != "id,name,roles,status,type" {
				t.Fatalf("%s item keys = %v, want exactly id,name,roles,status,type", subject, keys)
			}
		}
		for _, leaked := range []string{"0088771234", "09123456789", "reza.lookup@example.test", "IR820540102680020817909876", "national", "iban", "card", "mobile", "email", "payment"} {
			if strings.Contains(string(raw), leaked) {
				t.Fatalf("%s lookup body leaks %q: %s", subject, leaked, raw)
			}
		}
	}

	// Role and type values come back as the directory stores them.
	_, raw := lookupGet(t, h, h.token(t, testutil.OrgID, "lookup-cashier"), "?type=person&role=staff")
	_, items, names := lookupBody(t, raw)
	if strings.Join(names, ",") != "Reza Lookup" {
		t.Fatalf("type=person&role=staff names = %v", names)
	}
	var roles []string
	if err := json.Unmarshal(items[0]["roles"], &roles); err != nil || strings.Join(roles, ",") != "staff" {
		t.Fatalf("roles = %s (%v), want [\"staff\"]", items[0]["roles"], err)
	}
	var kind string
	if err := json.Unmarshal(items[0]["type"], &kind); err != nil || kind != "person" {
		t.Fatalf("type = %s, want person", items[0]["type"])
	}
}

// TestPartyLookupRequiresNamesOrReadPermission: a role holding neither
// permission is refused; a role holding only parties.read is accepted.
func TestPartyLookupRequiresNamesOrReadPermission(t *testing.T) {
	h := newPartyTestHarness(t)
	h.grantPermissions(t, testutil.OrgID, "lookup-unrelated", "lookup_unrelated",
		authorization.Permission("finance.entries.read"))
	h.grantPermissions(t, testutil.OrgID, "lookup-read-only", "lookup_read_only",
		identity.PermPartiesRead)

	status, raw := lookupGet(t, h, h.token(t, testutil.OrgID, "lookup-unrelated"), "?q=a")
	if status != http.StatusForbidden {
		t.Fatalf("role without party permissions status = %d body=%s, want 403", status, raw)
	}
	status, raw = lookupGet(t, h, h.token(t, testutil.OrgID, "lookup-read-only"), "?q=a")
	if status != http.StatusOK {
		t.Fatalf("parties.read-only status = %d body=%s, want 200", status, raw)
	}
}

// TestPartyLookupSiteScoped: a caller with a site-scoped cashier grant sees the
// parties engaged at that site when they name it, and is refused for any other site.
func TestPartyLookupSiteScoped(t *testing.T) {
	h := newPartyTestHarness(t)
	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	siteA, err := structure.NewPostgresStore(h.db).DefaultSite(orgCtx)
	if err != nil {
		t.Fatalf("default site: %v", err)
	}
	siteB, err := structure.NewPostgresStore(h.db).CreateSite(orgCtx, structure.CreateSiteInput{
		Name: "Lookup second site", Type: structure.SiteBranch, ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("second site: %v", err)
	}
	siteAID, siteBID := siteA.ID, siteB.ID
	for _, p := range []CreatePartyInput{
		{Kind: KindPerson, DisplayName: "Scope Staff A", ActorSubject: "setup", Roles: []RoleInput{{Role: RoleStaff}},
			Engagements: []EngagementInput{{SiteID: &siteAID, Type: EngagementFullTime, ActorSubject: "setup"}}},
		{Kind: KindPerson, DisplayName: "Scope Staff B", ActorSubject: "setup", Roles: []RoleInput{{Role: RoleStaff}},
			Engagements: []EngagementInput{{SiteID: &siteBID, Type: EngagementFullTime, ActorSubject: "setup"}}},
		{Kind: KindOrganization, DisplayName: "Scope Supplier", ActorSubject: "setup", Roles: []RoleInput{{Role: RoleSupplier}}},
	} {
		if _, err := h.store.CreateParty(orgCtx, p); err != nil {
			t.Fatal(err)
		}
	}
	assignSystemRole(t, h, "lookup-site-a", string(identity.RoleCashier), string(identity.ScopeSite), siteA.ID.String())
	tok := h.token(t, testutil.OrgID, "lookup-site-a")

	status, raw := lookupGet(t, h, tok, "?q=Scope&site_id="+siteA.ID.String())
	if status != http.StatusOK {
		t.Fatalf("site A lookup status = %d body=%s", status, raw)
	}
	if _, _, names := lookupBody(t, raw); strings.Join(names, ",") != "Scope Staff A" {
		t.Fatalf("site A names = %v, want only Scope Staff A", names)
	}

	status, raw = lookupGet(t, h, tok, "?q=Scope&site_id="+siteB.ID.String())
	if status != http.StatusForbidden {
		t.Fatalf("site B lookup status = %d body=%s, want 403", status, raw)
	}

	// Without site_id the names come back org-wide, as the list does for a site-scoped grant.
	status, raw = lookupGet(t, h, tok, "?q=Scope")
	if status != http.StatusOK {
		t.Fatalf("unscoped lookup status = %d body=%s", status, raw)
	}
}

// TestPartyLookupPersianNameSearch: Arabic and Persian letter variants match each other in both directions.
func TestPartyLookupPersianNameSearch(t *testing.T) {
	h := newPartyTestHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	for _, name := range []string{"فروشگاه كيك", "علي یزدی", "Other Name"} {
		if _, err := h.store.CreateParty(ctx, CreatePartyInput{
			Kind: KindOrganization, DisplayName: name, ActorSubject: "setup", Roles: []RoleInput{{Role: RoleSupplier}},
		}); err != nil {
			t.Fatal(err)
		}
	}
	assignSystemRole(t, h, "lookup-persian", string(identity.RoleCashier), "", "")
	tok := h.token(t, testutil.OrgID, "lookup-persian")

	cases := []struct {
		query string
		want  string
	}{
		{"?q=" + "کیک", "فروشگاه كيك"}, // Persian kaf and yeh against Arabic in the stored name
		{"?q=" + "كيك", "فروشگاه كيك"}, // Arabic against Arabic
		{"?q=" + "علی", "علي یزدی"},    // Persian yeh against Arabic yeh
		{"?q=" + "يزدي", "علي یزدی"},   // Arabic yeh against Persian yeh
	}
	for _, tc := range cases {
		status, raw := lookupGet(t, h, tok, tc.query)
		if status != http.StatusOK {
			t.Fatalf("%s status = %d body=%s", tc.query, status, raw)
		}
		if _, _, names := lookupBody(t, raw); len(names) != 1 || names[0] != tc.want {
			t.Fatalf("%s names = %v, want [%s]", tc.query, names, tc.want)
		}
	}

	status, raw := lookupGet(t, h, tok, "?q=zzz-no-match")
	if status != http.StatusOK || !strings.Contains(string(raw), `"items":[]`) {
		t.Fatalf("no-match body = %s (status %d), want items as an empty array", raw, status)
	}
}

// TestPartyLookupFiltersLimitsAndInactive covers validation, the default and
// capped limit, and inactive parties being left out.
func TestPartyLookupFiltersLimitsAndInactive(t *testing.T) {
	h := newPartyTestHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	for i := 0; i < 55; i++ {
		if _, err := h.store.CreateParty(ctx, CreatePartyInput{
			Kind: KindPerson, DisplayName: fmt.Sprintf("Bulk %02d", i), ActorSubject: "setup",
			Roles: []RoleInput{{Role: RoleCustomer}},
		}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.store.CreateParty(ctx, CreatePartyInput{
		Kind: KindPerson, DisplayName: "Bulk Inactive", ActorSubject: "setup", IsActive: boolPtr(false),
	}); err != nil {
		t.Fatal(err)
	}
	assignSystemRole(t, h, "lookup-limits", string(identity.RoleCashier), "", "")
	tok := h.token(t, testutil.OrgID, "lookup-limits")

	_, raw := lookupGet(t, h, tok, "?q=Bulk")
	if _, items, _ := lookupBody(t, raw); len(items) != lookupDefaultLimit {
		t.Fatalf("default limit returned %d items, want %d", len(items), lookupDefaultLimit)
	}
	_, raw = lookupGet(t, h, tok, "?q=Bulk&limit=500")
	if _, items, _ := lookupBody(t, raw); len(items) != lookupMaxLimit {
		t.Fatalf("limit=500 returned %d items, want cap %d", len(items), lookupMaxLimit)
	}
	_, raw = lookupGet(t, h, tok, "?q=Inactive")
	if _, _, names := lookupBody(t, raw); len(names) != 0 {
		t.Fatalf("inactive party returned: %v", names)
	}

	for _, query := range []string{
		"?type=bogus", "?role=bogus", "?limit=0", "?limit=abc", "?site_id=not-a-uuid",
	} {
		if status, raw := lookupGet(t, h, tok, query); status != http.StatusBadRequest {
			t.Fatalf("%s status = %d body=%s, want 400", query, status, raw)
		}
	}
}

func boolPtr(v bool) *bool { return &v }
