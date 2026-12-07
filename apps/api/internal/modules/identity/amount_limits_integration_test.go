package identity

import (
	"context"
	"math/big"
	"net/http"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// cashierLimit reads the effective cashier limit the finance checks use, from
// the scoped authorizer's assignment details. nil is no limit.
func cashierLimit(t *testing.T, h iamHarness, subject string) *big.Int {
	t.Helper()
	details, err := NewPostgresAuthorizationStore(h.db).AssignmentDetails(context.Background(), testutil.OrgID.String(), subject)
	if err != nil {
		t.Fatalf("AssignmentDetails(%s): %v", subject, err)
	}
	var found *big.Int
	seen := false
	for _, d := range details {
		if d.RoleKey != string(RoleCashier) {
			continue
		}
		seen = true
		found = d.MaxAmountMinorUnits
	}
	if !seen {
		t.Fatalf("%s holds no cashier grant", subject)
	}
	return found
}

func wantLimit(t *testing.T, subject string, got *big.Int, want int64) {
	t.Helper()
	if got == nil || got.Int64() != want {
		t.Fatalf("%s effective limit = %v, want %d", subject, got, want)
	}
}

func TestAmountLimitDefaultRoutesAndInheritance(t *testing.T) {
	h := newIAMHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	// Seeded default is the old constant, and the GET lists it as stored.
	resp := h.request(t, http.MethodGet, "/api/v1/iam/amount-limits", "iam-admin", nil)
	iamStatus(t, resp, http.StatusOK)
	list := iamDecode[struct {
		Items []AmountLimitRow `json:"items"`
	}](t, resp)
	if len(list.Items) != 1 || list.Items[0].Role != string(RoleCashier) ||
		list.Items[0].MaxAmountMinorUnits == nil || *list.Items[0].MaxAmountMinorUnits != DefaultCashierMaxAmountMinorUnits || !list.Items[0].Stored {
		t.Fatalf("GET amount-limits = %+v, want the seeded cashier default", list.Items)
	}

	// An omitted limit inherits; a sent value is explicit.
	resp = h.request(t, http.MethodPost, "/api/v1/iam/assignments", "iam-admin", map[string]any{
		"subject": "limit-inherit", "role": "cashier", "reason": "amount limit test",
	})
	iamStatus(t, resp, http.StatusCreated)
	inherit := iamDecode[IAMAssignment](t, resp)
	if inherit.MaxAmountSource != MaxAmountSourceOrgDefault || inherit.MaxAmountMinorUnits != nil ||
		inherit.EffectiveMaxAmountMinorUnits == nil || *inherit.EffectiveMaxAmountMinorUnits != DefaultCashierMaxAmountMinorUnits {
		t.Fatalf("inheriting assignment = %+v", inherit)
	}
	resp = h.request(t, http.MethodPost, "/api/v1/iam/assignments", "iam-admin", map[string]any{
		"subject": "limit-explicit", "role": "cashier", "max_amount_minor_units": 5000, "reason": "amount limit test",
	})
	iamStatus(t, resp, http.StatusCreated)
	explicit := iamDecode[IAMAssignment](t, resp)
	if explicit.MaxAmountSource != MaxAmountSourceExplicit || explicit.MaxAmountMinorUnits == nil || *explicit.MaxAmountMinorUnits != 5000 {
		t.Fatalf("explicit assignment = %+v", explicit)
	}

	// Changing the default moves the inheriting cashier and not the explicit one.
	resp = h.request(t, http.MethodPut, "/api/v1/iam/amount-limits/cashier", "iam-admin", map[string]any{"reason": "amount limit test", "max_amount_minor_units": 7000})
	iamStatus(t, resp, http.StatusOK)
	wantLimit(t, "limit-inherit", cashierLimit(t, h, "limit-inherit"), 7000)
	wantLimit(t, "limit-explicit", cashierLimit(t, h, "limit-explicit"), 5000)

	// An organization no-limit default: the inheriting cashier is unlimited.
	resp = h.request(t, http.MethodPut, "/api/v1/iam/amount-limits/cashier", "iam-admin", map[string]any{"reason": "amount limit test", "max_amount_minor_units": nil})
	iamStatus(t, resp, http.StatusOK)
	if got := cashierLimit(t, h, "limit-inherit"); got != nil {
		t.Fatalf("inheriting cashier under a no-limit default = %v, want no limit", got)
	}
	wantLimit(t, "limit-explicit", cashierLimit(t, h, "limit-explicit"), 5000)

	// A PATCH makes the inheriting grant explicit; a source-only PATCH returns it.
	resp = h.request(t, http.MethodPatch, "/api/v1/iam/assignments/"+inherit.ID, "iam-admin", map[string]any{"reason": "amount limit test", "max_amount_minor_units": 3})
	iamStatus(t, resp, http.StatusOK)
	patched := iamDecode[IAMAssignment](t, resp)
	if patched.MaxAmountSource != MaxAmountSourceExplicit || patched.MaxAmountMinorUnits == nil || *patched.MaxAmountMinorUnits != 3 {
		t.Fatalf("PATCH explicit = %+v", patched)
	}
	resp = h.request(t, http.MethodPut, "/api/v1/iam/amount-limits/cashier", "iam-admin", map[string]any{"reason": "amount limit test", "max_amount_minor_units": 9000})
	iamStatus(t, resp, http.StatusOK)
	resp = h.request(t, http.MethodPatch, "/api/v1/iam/assignments/"+inherit.ID, "iam-admin", map[string]any{"reason": "amount limit test", "max_amount_source": MaxAmountSourceOrgDefault})
	iamStatus(t, resp, http.StatusOK)
	returned := iamDecode[IAMAssignment](t, resp)
	if returned.MaxAmountSource != MaxAmountSourceOrgDefault || returned.MaxAmountMinorUnits != nil ||
		returned.EffectiveMaxAmountMinorUnits == nil || *returned.EffectiveMaxAmountMinorUnits != 9000 {
		t.Fatalf("PATCH back to inherit = %+v", returned)
	}
	wantLimit(t, "limit-inherit", cashierLimit(t, h, "limit-inherit"), 9000)

	// A later provisioning replay never overwrites the stored default.
	if err := SyncSystemRoles(ctx, h.db, testutil.OrgID); err != nil {
		t.Fatalf("SyncSystemRoles: %v", err)
	}
	wantLimit(t, "limit-inherit", cashierLimit(t, h, "limit-inherit"), 9000)

	// Every change is audited with its before and after values.
	rows := auditRows(t, h, AuditActionAmountLimitUpdated, "cashier")
	if len(rows) != 3 {
		t.Fatalf("amount_limit.updated audit rows = %d, want 3", len(rows))
	}
	if rows[0].actorSubject != "iam-admin" {
		t.Fatalf("audit actor = %q, want iam-admin", rows[0].actorSubject)
	}
}

func TestAmountLimitDefaultRefusals(t *testing.T) {
	h := newIAMHarness(t)

	// 403 without iam.assignments.manage, for read and write.
	resp := h.request(t, http.MethodGet, "/api/v1/iam/amount-limits", "iam-supervisor", nil)
	iamStatus(t, resp, http.StatusForbidden)
	resp = h.request(t, http.MethodPut, "/api/v1/iam/amount-limits/cashier", "iam-supervisor", map[string]any{"reason": "amount limit test", "max_amount_minor_units": 1})
	iamStatus(t, resp, http.StatusForbidden)

	// Unknown role is 404; a role without the concept is 400.
	resp = h.request(t, http.MethodPut, "/api/v1/iam/amount-limits/no-such-role", "iam-admin", map[string]any{"reason": "amount limit test", "max_amount_minor_units": 1})
	iamStatus(t, resp, http.StatusNotFound)
	resp = h.request(t, http.MethodPut, "/api/v1/iam/amount-limits/staff", "iam-admin", map[string]any{"reason": "amount limit test", "max_amount_minor_units": 1})
	iamStatus(t, resp, http.StatusBadRequest)

	// Negative, missing and non-integer values are refused.
	resp = h.request(t, http.MethodPut, "/api/v1/iam/amount-limits/cashier", "iam-admin", map[string]any{"reason": "amount limit test", "max_amount_minor_units": -1})
	iamStatus(t, resp, http.StatusBadRequest)
	resp = h.request(t, http.MethodPut, "/api/v1/iam/amount-limits/cashier", "iam-admin", map[string]any{"reason": "amount limit test"})
	iamStatus(t, resp, http.StatusBadRequest)
	resp = h.request(t, http.MethodPut, "/api/v1/iam/amount-limits/cashier", "iam-admin", map[string]any{"reason": "amount limit test", "max_amount_minor_units": 1.5})
	iamStatus(t, resp, http.StatusBadRequest)

	// Nothing was written by the refused calls.
	if rows := auditRows(t, h, AuditActionAmountLimitUpdated, "cashier"); len(rows) != 0 {
		t.Fatalf("refused calls wrote %d audit rows", len(rows))
	}
}
