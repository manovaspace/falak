package identity

import (
	"strconv"
	"testing"
)

func int64Ptr(v int64) *int64 { return &v }

func TestResolveEffectiveMaxAmount(t *testing.T) {
	const constant = DefaultCashierMaxAmountMinorUnits
	tests := []struct {
		name     string
		role     string
		source   string
		explicit *int64
		defaults roleLimitDefaults
		want     *int64
	}{
		{name: "explicit number wins over the default", role: "cashier", source: MaxAmountSourceExplicit,
			explicit: int64Ptr(5), defaults: roleLimitDefaults{"cashier": int64Ptr(200)}, want: int64Ptr(5)},
		{name: "explicit no limit wins over the default", role: "cashier", source: MaxAmountSourceExplicit,
			explicit: nil, defaults: roleLimitDefaults{"cashier": int64Ptr(200)}, want: nil},
		{name: "inherit uses the stored default", role: "cashier", source: MaxAmountSourceOrgDefault,
			explicit: int64Ptr(constant), defaults: roleLimitDefaults{"cashier": int64Ptr(200)}, want: int64Ptr(200)},
		{name: "inherit ignores the stored snapshot", role: "cashier", source: MaxAmountSourceOrgDefault,
			explicit: int64Ptr(7), defaults: roleLimitDefaults{"cashier": int64Ptr(200)}, want: int64Ptr(200)},
		{name: "inherit with an organization no-limit default", role: "cashier", source: MaxAmountSourceOrgDefault,
			explicit: int64Ptr(constant), defaults: roleLimitDefaults{"cashier": nil}, want: nil},
		{name: "inherit without a stored row falls back to the code constant", role: "cashier", source: MaxAmountSourceOrgDefault,
			explicit: nil, defaults: roleLimitDefaults{}, want: int64Ptr(constant)},
		{name: "inherit for a role without the concept is no limit", role: "staff", source: MaxAmountSourceOrgDefault,
			explicit: nil, defaults: roleLimitDefaults{}, want: nil},
		{name: "empty source is explicit", role: "cashier", source: "",
			explicit: int64Ptr(9), defaults: roleLimitDefaults{"cashier": int64Ptr(200)}, want: int64Ptr(9)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := resolveEffectiveMaxAmount(tc.role, tc.source, tc.explicit, tc.defaults)
			if !equalInt64Ptr(got, tc.want) {
				t.Fatalf("resolveEffectiveMaxAmount = %v, want %v", fmtPtr(got), fmtPtr(tc.want))
			}
		})
	}
}

// TestInheritingLimitFollowsDefaultChange proves the resolution is evaluated at
// check time: the same stored snapshot resolves to the new default after the
// default changes, and an explicit assignment does not move.
func TestInheritingLimitFollowsDefaultChange(t *testing.T) {
	inherit := AssignmentEntry{Role: "cashier", MaxAmountSource: MaxAmountSourceOrgDefault, MaxAmountMinorUnits: int64Ptr(100)}
	explicit := AssignmentEntry{Role: "cashier", MaxAmountSource: MaxAmountSourceExplicit, MaxAmountMinorUnits: int64Ptr(50)}

	before := roleLimitDefaults{"cashier": int64Ptr(100)}
	after := roleLimitDefaults{"cashier": int64Ptr(300)}
	if got := inherit.effectiveMaxAmount(before); !equalInt64Ptr(got, int64Ptr(100)) {
		t.Fatalf("inherit before change = %v, want 100", fmtPtr(got))
	}
	if got := inherit.effectiveMaxAmount(after); !equalInt64Ptr(got, int64Ptr(300)) {
		t.Fatalf("inherit after change = %v, want 300", fmtPtr(got))
	}
	if got := explicit.effectiveMaxAmount(after); !equalInt64Ptr(got, int64Ptr(50)) {
		t.Fatalf("explicit after change = %v, want 50", fmtPtr(got))
	}
}

func TestLimitForCreate(t *testing.T) {
	tests := []struct {
		name       string
		role       string
		maxSet     bool
		max        *int64
		source     string
		wantSource string
		wantValue  *int64
		wantErr    bool
	}{
		{name: "omitted cashier inherits", role: "cashier", wantSource: MaxAmountSourceOrgDefault},
		{name: "explicit number", role: "cashier", maxSet: true, max: int64Ptr(5), wantSource: MaxAmountSourceExplicit, wantValue: int64Ptr(5)},
		{name: "explicit null is no limit", role: "cashier", maxSet: true, wantSource: MaxAmountSourceExplicit},
		{name: "omitted role without the concept is explicit no limit", role: "staff", wantSource: MaxAmountSourceExplicit},
		{name: "org_default with a value is refused", role: "cashier", maxSet: true, max: int64Ptr(5), source: MaxAmountSourceOrgDefault, wantErr: true},
		{name: "explicit source without a value is refused", role: "cashier", source: MaxAmountSourceExplicit, wantErr: true},
		{name: "org_default for a role without the concept is refused", role: "staff", source: MaxAmountSourceOrgDefault, wantErr: true},
		{name: "unknown source is refused", role: "cashier", source: "bogus", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source, value, err := limitForCreate(tc.role, tc.maxSet, tc.max, tc.source)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("limitForCreate error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("limitForCreate: %v", err)
			}
			if source != tc.wantSource || !equalInt64Ptr(value, tc.wantValue) {
				t.Fatalf("limitForCreate = (%q, %v), want (%q, %v)", source, fmtPtr(value), tc.wantSource, fmtPtr(tc.wantValue))
			}
		})
	}
}

func TestLimitForPatch(t *testing.T) {
	inherit := AssignmentEntry{Role: "cashier", MaxAmountSource: MaxAmountSourceOrgDefault}
	explicit := AssignmentEntry{Role: "cashier", MaxAmountSource: MaxAmountSourceExplicit, MaxAmountMinorUnits: int64Ptr(50)}
	tests := []struct {
		name       string
		current    AssignmentEntry
		setMax     bool
		max        *int64
		setSource  bool
		source     string
		wantSource string
		wantValue  *int64
		wantSet    bool
		wantErr    bool
	}{
		{name: "value makes an inheriting grant explicit", current: inherit, setMax: true, max: int64Ptr(7), wantSource: MaxAmountSourceExplicit, wantValue: int64Ptr(7), wantSet: true},
		{name: "null makes an inheriting grant explicit no limit", current: inherit, setMax: true, wantSource: MaxAmountSourceExplicit, wantSet: true},
		{name: "org_default returns an explicit grant to inheriting", current: explicit, setSource: true, source: MaxAmountSourceOrgDefault, wantSource: MaxAmountSourceOrgDefault, wantSet: true},
		{name: "explicit source keeps an explicit value", current: explicit, setSource: true, source: MaxAmountSourceExplicit, wantSource: MaxAmountSourceExplicit},
		{name: "explicit source alone on an inheriting grant is refused", current: inherit, setSource: true, source: MaxAmountSourceExplicit, wantErr: true},
		{name: "org_default with a value is refused", current: explicit, setMax: true, max: int64Ptr(1), setSource: true, source: MaxAmountSourceOrgDefault, wantErr: true},
		{name: "org_default for a role without the concept is refused", current: AssignmentEntry{Role: "staff", MaxAmountSource: MaxAmountSourceExplicit}, setSource: true, source: MaxAmountSourceOrgDefault, wantErr: true},
		{name: "no change keeps the source", current: inherit, wantSource: MaxAmountSourceOrgDefault},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			next, value, setValue, err := limitForPatch(tc.current, tc.setMax, tc.max, tc.setSource, tc.source)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("limitForPatch error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatalf("limitForPatch: %v", err)
			}
			if next != tc.wantSource || setValue != tc.wantSet || (tc.wantSet && !equalInt64Ptr(value, tc.wantValue)) {
				t.Fatalf("limitForPatch = (%q, %v, %v), want (%q, %v, %v)", next, fmtPtr(value), setValue, tc.wantSource, fmtPtr(tc.wantValue), tc.wantSet)
			}
		})
	}
}

func equalInt64Ptr(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func fmtPtr(v *int64) string {
	if v == nil {
		return "nil"
	}
	return strconv.FormatInt(*v, 10)
}
