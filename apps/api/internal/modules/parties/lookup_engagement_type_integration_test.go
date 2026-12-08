package parties

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestPartyLookupEngagementTypeFilter: engagement_type keeps parties with an active engagement of
// that type. With site_id too, the type and the site must match the same engagement, so a party
// hourly at site B and daily at site A is not listed for hourly at site A.
func TestPartyLookupEngagementTypeFilter(t *testing.T) {
	h := newPartyTestHarness(t)
	orgCtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	siteA, err := structure.NewPostgresStore(h.db).DefaultSite(orgCtx)
	if err != nil {
		t.Fatalf("default site: %v", err)
	}
	siteB, err := structure.NewPostgresStore(h.db).CreateSite(orgCtx, structure.CreateSiteInput{
		Name: "Engagement type second site", Type: structure.SiteBranch, ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("second site: %v", err)
	}
	aID, bID := siteA.ID, siteB.ID
	staff := func(name string, engagements ...EngagementInput) CreatePartyInput {
		return CreatePartyInput{Kind: KindPerson, DisplayName: name, ActorSubject: "setup",
			Roles: []RoleInput{{Role: RoleStaff}}, Engagements: engagements}
	}
	for _, p := range []CreatePartyInput{
		staff("EngType Daily A", EngagementInput{SiteID: &aID, Type: EngagementDaily, ActorSubject: "setup"}),
		staff("EngType Hourly B", EngagementInput{SiteID: &bID, Type: EngagementHourly, ActorSubject: "setup"}),
		staff("EngType Hourly A", EngagementInput{SiteID: &aID, Type: EngagementHourly, ActorSubject: "setup"}),
		staff("EngType Full A", EngagementInput{SiteID: &aID, Type: EngagementFullTime, ActorSubject: "setup"}),
		staff("EngType Mixed", EngagementInput{SiteID: &aID, Type: EngagementDaily, ActorSubject: "setup"},
			EngagementInput{SiteID: &bID, Type: EngagementHourly, ActorSubject: "setup"}),
	} {
		if _, err := h.store.CreateParty(orgCtx, p); err != nil {
			t.Fatal(err)
		}
	}
	assignSystemRole(t, h, "lookup-engtype", string(identity.RoleCashier), "", "")
	tok := h.token(t, testutil.OrgID, "lookup-engtype")

	cases := []struct {
		name  string
		query string
		want  string
	}{
		{"no filter keeps every party", "?q=EngType", "EngType Daily A,EngType Full A,EngType Hourly A,EngType Hourly B,EngType Mixed"},
		{"hourly anywhere", "?q=EngType&engagement_type=hourly", "EngType Hourly A,EngType Hourly B,EngType Mixed"},
		{"daily anywhere", "?q=EngType&engagement_type=daily", "EngType Daily A,EngType Mixed"},
		{"hourly at site A", "?q=EngType&engagement_type=hourly&site_id=" + aID.String(), "EngType Hourly A"},
		{"hourly at site B", "?q=EngType&engagement_type=hourly&site_id=" + bID.String(), "EngType Hourly B,EngType Mixed"},
		{"daily at site B", "?q=EngType&engagement_type=daily&site_id=" + bID.String(), ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, raw := lookupGet(t, h, tok, tc.query)
			if status != http.StatusOK {
				t.Fatalf("status = %d body=%s", status, raw)
			}
			_, _, names := lookupBody(t, raw)
			if strings.Join(names, ",") != tc.want {
				t.Fatalf("names = %v, want %q", names, tc.want)
			}
		})
	}

	for _, bad := range []string{"?engagement_type=full_time", "?engagement_type=HOURLY", "?engagement_type=contractor"} {
		status, raw := lookupGet(t, h, tok, bad)
		if status != http.StatusBadRequest || !strings.Contains(string(raw), `"error":"invalid_filter"`) {
			t.Fatalf("%s = %d %s, want 400 invalid_filter", bad, status, raw)
		}
	}
}
