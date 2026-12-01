package structure_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/businessday"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
	"github.com/manovaspace/orbit-auth/token"
)

type stubStore struct {
	sites    map[uuid.UUID]structure.Site
	hasLocs  map[uuid.UUID]bool
	cutoff   string
	createFn func(context.Context, structure.CreateSiteInput) (structure.Site, error)
}

func (s *stubStore) ListSites(_ context.Context, includeInactive bool) ([]structure.Site, error) {
	out := make([]structure.Site, 0, len(s.sites))
	for _, site := range s.sites {
		if !includeInactive && !site.Active {
			continue
		}
		out = append(out, site)
	}
	return out, nil
}

func (s *stubStore) GetSite(_ context.Context, id uuid.UUID) (structure.Site, error) {
	site, ok := s.sites[id]
	if !ok {
		return structure.Site{}, structure.ErrNotFound
	}
	return site, nil
}

func (s *stubStore) CreateSite(ctx context.Context, input structure.CreateSiteInput) (structure.Site, error) {
	if s.createFn != nil {
		return s.createFn(ctx, input)
	}
	if !structure.ValidSiteType(input.Type) {
		return structure.Site{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidSiteType, "invalid site type")
	}
	now := time.Now().UTC()
	site := structure.Site{
		ID: uuid.New(), Name: input.Name, Type: input.Type, Active: true,
		CreatedAt: now, UpdatedAt: now,
	}
	s.sites[site.ID] = site
	return site, nil
}

func (s *stubStore) RenameSite(ctx context.Context, id uuid.UUID, input structure.RenameSiteInput) (structure.Site, error) {
	name := input.Name
	return s.UpdateSite(ctx, id, structure.UpdateSiteInput{Name: &name})
}

func (s *stubStore) UpdateSite(_ context.Context, id uuid.UUID, input structure.UpdateSiteInput) (structure.Site, error) {
	site, ok := s.sites[id]
	if !ok {
		return structure.Site{}, structure.ErrNotFound
	}
	if input.Name != nil {
		site.Name = *input.Name
	}
	if input.SetBusinessDayCutoff {
		if input.BusinessDayCutoff != nil {
			if _, err := businessday.ParseCutoff(*input.BusinessDayCutoff); err != nil {
				return structure.Site{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBusinessDayCutoff, "invalid business_day_cutoff")
			}
			val := *input.BusinessDayCutoff
			site.BusinessDayCutoff = &val
		} else {
			site.BusinessDayCutoff = nil
		}
	}
	s.sites[id] = site
	return site, nil
}

func (s *stubStore) GetOrgSettings(_ context.Context) (structure.OrgSettings, error) {
	if s.cutoff == "" {
		return structure.OrgSettings{BusinessDayCutoff: businessday.DefaultCutoffString}, nil
	}
	return structure.OrgSettings{BusinessDayCutoff: s.cutoff}, nil
}

func (s *stubStore) UpdateOrgSettings(_ context.Context, input structure.UpdateOrgSettingsInput) (structure.OrgSettings, error) {
	d, err := businessday.ParseCutoff(input.BusinessDayCutoff)
	if err != nil {
		return structure.OrgSettings{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBusinessDayCutoff, "invalid business_day_cutoff")
	}
	formatted, err := businessday.FormatCutoff(d)
	if err != nil {
		return structure.OrgSettings{}, apierr.New(fiber.StatusBadRequest, apierr.InvalidBusinessDayCutoff, "invalid business_day_cutoff")
	}
	s.cutoff = formatted
	return structure.OrgSettings{BusinessDayCutoff: formatted}, nil
}

func (s *stubStore) BusinessDayCutoff(_ context.Context, siteID uuid.UUID) (time.Duration, error) {
	if siteID != uuid.Nil {
		site, ok := s.sites[siteID]
		if !ok {
			return 0, structure.ErrNotFound
		}
		if site.BusinessDayCutoff != nil {
			return businessday.ParseCutoff(*site.BusinessDayCutoff)
		}
	}
	if s.cutoff == "" {
		return businessday.DefaultCutoff, nil
	}
	return businessday.ParseCutoff(s.cutoff)
}

func (s *stubStore) SetSiteActive(_ context.Context, id uuid.UUID, active bool) error {
	site, ok := s.sites[id]
	if !ok {
		return structure.ErrNotFound
	}
	if !active && s.hasLocs[id] {
		return structure.ErrConflict
	}
	site.Active = active
	s.sites[id] = site
	return nil
}

func (s *stubStore) SiteExists(_ context.Context, id uuid.UUID) (bool, error) {
	_, ok := s.sites[id]
	return ok, nil
}

type stubLocSites map[uuid.UUID]uuid.UUID

type testVerifier struct{ orgID string }

func (v testVerifier) ParseAccessToken(raw string) (*token.AccessClaims, error) {
	claims := &token.AccessClaims{OrgID: v.orgID}
	claims.Subject = raw
	return claims, nil
}

type stubRoles struct{}

func (stubRoles) Roles(_ context.Context, subject string) ([]authorization.Role, error) {
	return []authorization.Role{authorization.Role(subject)}, nil
}

func (m stubLocSites) LocationSite(_ context.Context, locationID uuid.UUID) (uuid.UUID, bool, error) {
	siteID, ok := m[locationID]
	return siteID, ok, nil
}

func (m stubLocSites) LocationsBySite(_ context.Context, siteID uuid.UUID) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	for locID, ownerSiteID := range m {
		if ownerSiteID == siteID {
			ids = append(ids, locID)
		}
	}
	return ids, nil
}

func TestValidSiteType(t *testing.T) {
	for _, valid := range []structure.SiteType{
		structure.SiteBranch, structure.SiteProduction, structure.SiteWarehouse, structure.SiteOffice, structure.SiteVirtual,
	} {
		if !structure.ValidSiteType(valid) {
			t.Errorf("ValidSiteType(%q) = false, want true", valid)
		}
	}
	for _, invalid := range []structure.SiteType{"", "store", "BRANCH", "kiosk"} {
		if structure.ValidSiteType(invalid) {
			t.Errorf("ValidSiteType(%q) = true, want false", invalid)
		}
	}
}

func TestPortSiteOfLocation(t *testing.T) {
	locID := uuid.New()
	siteID := uuid.New()
	store := &stubStore{sites: map[uuid.UUID]structure.Site{siteID: {ID: siteID, Name: "سلمان", Type: structure.SiteBranch, Active: true}}}

	port := structure.NewPort(store, stubLocSites{locID: siteID})
	gotSite, ok, err := port.SiteOfLocation(context.Background(), locID)
	if err != nil || !ok || gotSite != siteID {
		t.Fatalf("SiteOfLocation(known) = (%s, %v, %v), want (%s, true, nil)", gotSite, ok, err, siteID)
	}
	if _, ok, err := port.SiteOfLocation(context.Background(), uuid.New()); err != nil || ok {
		t.Fatalf("SiteOfLocation(unknown) = (%v, %v), want (false, nil)", ok, err)
	}

	nilLookupPort := structure.NewPort(store, nil)
	if _, ok, err := nilLookupPort.SiteOfLocation(context.Background(), locID); err != nil || ok {
		t.Fatalf("SiteOfLocation(nil lookup) = (%v, %v), want (false, nil)", ok, err)
	}
}

func TestSiteHandlerAuthorizationAndRoutes(t *testing.T) {
	orgID := uuid.New()
	siteID := uuid.New()
	store := &stubStore{
		sites: map[uuid.UUID]structure.Site{
			siteID: {ID: siteID, Name: structure.DefaultSiteName, Type: structure.SiteBranch, Active: true},
		},
		hasLocs: map[uuid.UUID]bool{},
	}

	ms := memstore.New()
	ms.SetRoles(orgID.String(), []authorization.RoleDef{
		{Key: "reader", Permissions: []authorization.Permission{identity.PermStructureSitesRead}},
		{Key: "manager", Permissions: []authorization.Permission{identity.PermStructureSitesManage}},
	})
	ms.SetAssignments(orgID.String(), "reader", []authorization.Assignment{
		{OrgID: orgID.String(), Subject: "reader", RoleKey: "reader"},
	})
	ms.SetAssignments(orgID.String(), "manager", []authorization.Assignment{
		{OrgID: orgID.String(), Subject: "manager", RoleKey: "manager"},
	})
	authz, err := identity.NewAuthorizer(ms)
	if err != nil {
		t.Fatal(err)
	}

	auth := identity.Authenticator{
		Verifier:   testVerifier{orgID: orgID.String()},
		Repository: identity.Repository{Roles: stubRoles{}},
		Authorizer: authz,
	}

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	structure.Handler{Store: store, Auth: auth}.RegisterRoutes(app.Group("/api/v1"))

	req := func(method, path, subj string, body any) *http.Response {
		var raw []byte
		if body != nil {
			var merr error
			raw, merr = json.Marshal(body)
			if merr != nil {
				t.Fatal(merr)
			}
		}
		r := httptest.NewRequest(method, path, bytes.NewReader(raw))
		if subj != "" {
			r.Header.Set("Authorization", "Bearer "+subj)
		}
		if body != nil {
			r.Header.Set("Content-Type", "application/json")
		}
		resp, terr := app.Test(r, fiber.TestConfig{Timeout: 0})
		if terr != nil {
			t.Fatal(terr)
		}
		return resp
	}

	// Reader can list (and manager gets read via implies!).
	if resp := req(http.MethodGet, "/api/v1/structure/sites", "reader", nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("reader list status = %d, want 200", resp.StatusCode)
	}
	if resp := req(http.MethodGet, "/api/v1/structure/sites", "manager", nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("manager list status = %d, want 200 via implies", resp.StatusCode)
	}
	// Reader cannot create.
	if resp := req(http.MethodPost, "/api/v1/structure/sites", "reader", map[string]string{"name": "قارن", "type": "branch"}); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("reader create status = %d, want 403", resp.StatusCode)
	}
	// Manager can create, rename, deactivate when empty, and receives 409 when active locations exist.
	createdResp := req(http.MethodPost, "/api/v1/structure/sites", "manager", map[string]string{"name": "سلمان", "type": "branch"})
	if createdResp.StatusCode != http.StatusCreated {
		t.Fatalf("manager create status = %d, want 201", createdResp.StatusCode)
	}
	var created structure.Site
	if err := json.NewDecoder(createdResp.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	_ = createdResp.Body.Close()

	if resp := req(http.MethodPatch, "/api/v1/structure/sites/"+created.ID.String(), "manager", map[string]string{"name": "شعبه سلمان"}); resp.StatusCode != http.StatusOK {
		t.Fatalf("manager rename status = %d, want 200", resp.StatusCode)
	}

	store.hasLocs[created.ID] = true
	if resp := req(http.MethodPatch, "/api/v1/structure/sites/"+created.ID.String()+"/active", "manager", map[string]bool{"active": false}); resp.StatusCode != http.StatusConflict {
		t.Fatalf("deactivate with active locations status = %d, want 409", resp.StatusCode)
	}

	store.hasLocs[created.ID] = false
	if resp := req(http.MethodPatch, "/api/v1/structure/sites/"+created.ID.String()+"/active", "manager", map[string]bool{"active": false}); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("deactivate without locations status = %d, want 204", resp.StatusCode)
	}

	// Missing site -> 404
	if resp := req(http.MethodGet, "/api/v1/structure/sites/"+uuid.NewString(), "manager", nil); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("missing site get status = %d, want 404", resp.StatusCode)
	}
	_ = errors.New("")
}
