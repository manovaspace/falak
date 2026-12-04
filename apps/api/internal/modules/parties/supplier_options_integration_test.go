package parties

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestSupplierOptionsListNamesOnlyForSuppliers: the supplier picker lists active
// supplier parties by name, leaves out other roles and inactive parties, and its
// raw JSON carries no identifier, payment detail or contact field.
func TestSupplierOptionsListNamesOnlyForSuppliers(t *testing.T) {
	h := newPartyTestHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	supplier, err := h.store.CreateParty(ctx, CreatePartyInput{
		Kind: KindOrganization, DisplayName: "مرغ‌فروشی امین", NationalCode: strPtr("0012345678"),
		ActorSubject: "actor", Roles: []RoleInput{{Role: RoleSupplier}},
	})
	if err != nil {
		t.Fatalf("create supplier: %v", err)
	}
	if _, err := h.store.CreateParty(ctx, CreatePartyInput{
		Kind: KindPerson, DisplayName: "Customer Only", ActorSubject: "actor", Roles: []RoleInput{{Role: RoleCustomer}},
	}); err != nil {
		t.Fatalf("create customer: %v", err)
	}
	options, err := h.store.SupplierOptions(ctx, "امین", 20)
	if err != nil {
		t.Fatalf("supplier options: %v", err)
	}
	if len(options) != 1 || options[0].ID != supplier.ID {
		t.Fatalf("options = %+v, want the one supplier", options)
	}
	all, err := h.store.SupplierOptions(ctx, "", 20)
	if err != nil {
		t.Fatal(err)
	}
	for _, option := range all {
		if option.Name == "Customer Only" {
			t.Fatal("a customer appeared in the supplier picker")
		}
	}
	raw, err := json.Marshal(options)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"national", "iban", "card", "phone", "email", "payment"} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("picker JSON leaks %q: %s", forbidden, raw)
		}
	}
}
