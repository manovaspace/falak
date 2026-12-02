package sales_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/sales"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
	"github.com/manovaspace/orbit-auth/token"
)

type stubChannelStore struct {
	channels map[uuid.UUID]sales.Channel
}

func (s *stubChannelStore) ListChannels(_ context.Context, includeInactive bool) ([]sales.Channel, error) {
	out := make([]sales.Channel, 0, len(s.channels))
	for _, ch := range s.channels {
		if !includeInactive && !ch.IsActive {
			continue
		}
		out = append(out, ch)
	}
	return out, nil
}

func (s *stubChannelStore) GetChannel(_ context.Context, id uuid.UUID) (sales.Channel, error) {
	ch, ok := s.channels[id]
	if !ok {
		return sales.Channel{}, sales.ErrNotFound
	}
	return ch, nil
}

func (s *stubChannelStore) CreateChannel(_ context.Context, in sales.CreateChannelInput) (sales.Channel, error) {
	now := time.Now().UTC()
	active := true
	if in.IsActive != nil {
		active = *in.IsActive
	}
	ch := sales.Channel{
		ID:                    uuid.New(),
		Kind:                  in.Kind,
		Name:                  in.Name,
		PartyID:               in.PartyID,
		CommissionBasisPoints: in.CommissionBasisPoints,
		SettlementDelayDays:   in.SettlementDelayDays,
		IsActive:              active,
		CreatedAt:             now,
		UpdatedAt:             now,
	}
	s.channels[ch.ID] = ch
	return ch, nil
}

func (s *stubChannelStore) UpdateChannel(_ context.Context, id uuid.UUID, in sales.UpdateChannelInput) (sales.Channel, error) {
	ch, ok := s.channels[id]
	if !ok {
		return sales.Channel{}, sales.ErrNotFound
	}
	if in.Kind != nil {
		ch.Kind = *in.Kind
	}
	if in.Name != nil {
		ch.Name = *in.Name
	}
	if in.SetPartyID {
		ch.PartyID = in.PartyID
	}
	if in.SetCommissionBasisPoints {
		ch.CommissionBasisPoints = in.CommissionBasisPoints
	}
	if in.SetSettlementDelayDays {
		ch.SettlementDelayDays = in.SettlementDelayDays
	}
	if in.IsActive != nil {
		ch.IsActive = *in.IsActive
	}
	ch.UpdatedAt = time.Now().UTC()
	s.channels[id] = ch
	return ch, nil
}

type stubPartyReader struct {
	parties map[uuid.UUID]string
}

func (r stubPartyReader) PartyExists(_ context.Context, id uuid.UUID) (bool, error) {
	_, ok := r.parties[id]
	return ok, nil
}

func (r stubPartyReader) PartyNames(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := make(map[uuid.UUID]string, len(ids))
	for _, id := range ids {
		if name, ok := r.parties[id]; ok {
			out[id] = name
		}
	}
	return out, nil
}

type stubPaymentMethodProvider struct{}

func (stubPaymentMethodProvider) PaymentMethods() []sales.PaymentMethod {
	raw := expenses.ClosedPaymentMethods()
	out := make([]sales.PaymentMethod, len(raw))
	for i, m := range raw {
		out[i] = sales.PaymentMethod{
			Key:    m.Key,
			NameFA: m.NameFA,
			NameEN: m.NameEN,
		}
	}
	return out
}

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

func newSalesTestApp(t *testing.T, store *stubChannelStore, parties sales.PartyReader) *fiber.App {
	t.Helper()
	orgID := uuid.New()
	ms := memstore.New()
	ms.SetRoles(orgID.String(), []authorization.RoleDef{
		{Key: "reader", Permissions: []authorization.Permission{identity.PermSalesChannelsRead}},
		{Key: "day_close_reader", Permissions: []authorization.Permission{identity.PermSalesDayCloseRead}},
		{Key: "manager", Permissions: []authorization.Permission{identity.PermSalesChannelsManage}},
		{Key: "none", Permissions: nil},
	})
	for _, role := range []string{"reader", "day_close_reader", "manager", "none"} {
		ms.SetAssignments(orgID.String(), role, []authorization.Assignment{
			{OrgID: orgID.String(), Subject: role, RoleKey: role},
		})
	}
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
	sales.Handler{
		Store:          store,
		Parties:        parties,
		PaymentMethods: stubPaymentMethodProvider{},
		Auth:           auth,
	}.RegisterRoutes(app.Group("/api/v1"))
	return app
}

func doSalesReq(t *testing.T, app *fiber.App, method, path, subject string, body any) *http.Response {
	t.Helper()
	var raw []byte
	if body != nil {
		var err error
		raw, err = json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(raw))
	if subject != "" {
		req.Header.Set("Authorization", "Bearer "+subject)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestPaymentMethodsEndpointReturnsExactlyNineClosedMethods(t *testing.T) {
	app := newSalesTestApp(t, &stubChannelStore{channels: map[uuid.UUID]sales.Channel{}}, stubPartyReader{})
	resp := doSalesReq(t, app, http.MethodGet, "/api/v1/sales/payment-methods", "reader", nil)
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var got []sales.PaymentMethod
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	want := expenses.ClosedPaymentMethods()
	if len(got) != 9 || len(want) != 9 {
		t.Fatalf("got %d methods, want 9 (expenses=%d)", len(got), len(want))
	}
	for i := range want {
		if got[i].Key != want[i].Key || got[i].NameFA != want[i].NameFA || got[i].NameEN != want[i].NameEN {
			t.Fatalf("method[%d] = %+v, want %+v", i, got[i], want[i])
		}
		if !expenses.ValidClosedPaymentMethod(got[i].Key) {
			t.Fatalf("method[%d] key %q is not valid in expenses", i, got[i].Key)
		}
	}
}

func TestChannelValidationRejectsInvalidInputs(t *testing.T) {
	partyID := uuid.New()
	store := &stubChannelStore{channels: map[uuid.UUID]sales.Channel{}}
	app := newSalesTestApp(t, store, stubPartyReader{parties: map[uuid.UUID]string{partyID: "اسنپ‌فود"}})

	cases := []struct {
		name string
		body map[string]any
	}{
		{
			name: "marketplace without party_id",
			body: map[string]any{"kind": "marketplace", "name": "اسنپ‌فود"},
		},
		{
			name: "negative commission basis points",
			body: map[string]any{"kind": "marketplace", "name": "اسنپ‌فود", "party_id": partyID, "commission_basis_points": -1},
		},
		{
			name: "commission basis points over 10000",
			body: map[string]any{"kind": "marketplace", "name": "اسنپ‌فود", "party_id": partyID, "commission_basis_points": 10001},
		},
		{
			name: "invalid kind",
			body: map[string]any{"kind": "wholesale", "name": "عمده"},
		},
		{
			name: "negative settlement_delay_days",
			body: map[string]any{"kind": "marketplace", "name": "اسنپ‌فود", "party_id": partyID, "settlement_delay_days": -1},
		},
		{
			name: "blank name",
			body: map[string]any{"kind": "dine_in", "name": "   "},
		},
		{
			name: "overlong name",
			body: map[string]any{"kind": "dine_in", "name": strings.Repeat("آ", 121)},
		},
	}

	for _, tc := range cases {
		t.Run("create_"+tc.name, func(t *testing.T) {
			resp := doSalesReq(t, app, http.MethodPost, "/api/v1/sales/channels", "manager", tc.body)
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("POST %s status = %d, want 400", tc.name, resp.StatusCode)
			}
		})
	}

	// Create valid dine_in and marketplace channels, then verify PATCH guards.
	createResp := doSalesReq(t, app, http.MethodPost, "/api/v1/sales/channels", "manager", map[string]any{
		"kind": "dine_in", "name": "سالن",
	})
	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("create valid dine_in status = %d, want 201", createResp.StatusCode)
	}
	var created sales.Channel
	if err := json.NewDecoder(createResp.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	_ = createResp.Body.Close()

	// Switching kind to marketplace without party_id is refused with 400.
	patchNoParty := doSalesReq(t, app, http.MethodPatch, "/api/v1/sales/channels/"+created.ID.String(), "manager", map[string]any{
		"kind": "marketplace",
	})
	_ = patchNoParty.Body.Close()
	if patchNoParty.StatusCode != http.StatusBadRequest {
		t.Fatalf("PATCH kind=marketplace without party status = %d, want 400", patchNoParty.StatusCode)
	}

	// Commission bounds 0 and 10000 and delay 0 are accepted.
	mpResp := doSalesReq(t, app, http.MethodPost, "/api/v1/sales/channels", "manager", map[string]any{
		"kind":                    "marketplace",
		"name":                    "دلینو",
		"party_id":                partyID,
		"commission_basis_points": 10000,
		"settlement_delay_days":   0,
	})
	if mpResp.StatusCode != http.StatusCreated {
		t.Fatalf("create valid marketplace status = %d, want 201", mpResp.StatusCode)
	}
	var mp sales.Channel
	if err := json.NewDecoder(mpResp.Body).Decode(&mp); err != nil {
		t.Fatal(err)
	}
	_ = mpResp.Body.Close()

	// Clearing party_id on a marketplace channel is refused with 400.
	clearPartyResp := doSalesReq(t, app, http.MethodPatch, "/api/v1/sales/channels/"+mp.ID.String(), "manager", map[string]any{
		"party_id": nil,
	})
	_ = clearPartyResp.Body.Close()
	if clearPartyResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("PATCH marketplace party_id=null status = %d, want 400", clearPartyResp.StatusCode)
	}

	// Updating commission outside 0..10000 or negative delay is refused with 400.
	badComm := doSalesReq(t, app, http.MethodPatch, "/api/v1/sales/channels/"+mp.ID.String(), "manager", map[string]any{
		"commission_basis_points": 10001,
	})
	_ = badComm.Body.Close()
	if badComm.StatusCode != http.StatusBadRequest {
		t.Fatalf("PATCH commission=10001 status = %d, want 400", badComm.StatusCode)
	}

	badDelay := doSalesReq(t, app, http.MethodPatch, "/api/v1/sales/channels/"+mp.ID.String(), "manager", map[string]any{
		"settlement_delay_days": -2,
	})
	_ = badDelay.Body.Close()
	if badDelay.StatusCode != http.StatusBadRequest {
		t.Fatalf("PATCH delay=-2 status = %d, want 400", badDelay.StatusCode)
	}
}

func TestSalesChannelPermissions(t *testing.T) {
	store := &stubChannelStore{channels: map[uuid.UUID]sales.Channel{}}
	app := newSalesTestApp(t, store, stubPartyReader{})

	// Reader and day_close_reader can read channels & payment methods (and manager gets read via implies).
	for _, subj := range []string{"reader", "day_close_reader", "manager"} {
		resp := doSalesReq(t, app, http.MethodGet, "/api/v1/sales/channels", subj, nil)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s GET /channels = %d, want 200", subj, resp.StatusCode)
		}
		pmResp := doSalesReq(t, app, http.MethodGet, "/api/v1/sales/payment-methods", subj, nil)
		_ = pmResp.Body.Close()
		if pmResp.StatusCode != http.StatusOK {
			t.Fatalf("%s GET /payment-methods = %d, want 200", subj, pmResp.StatusCode)
		}
	}

	// Reader cannot create or update channels.
	resp := doSalesReq(t, app, http.MethodPost, "/api/v1/sales/channels", "reader", map[string]any{"kind": "online", "name": "وب‌سایت"})
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("reader POST /channels = %d, want 403", resp.StatusCode)
	}

	// Role without permissions cannot read payment methods or channels.
	noneResp := doSalesReq(t, app, http.MethodGet, "/api/v1/sales/payment-methods", "none", nil)
	_ = noneResp.Body.Close()
	if noneResp.StatusCode != http.StatusForbidden {
		t.Fatalf("none GET /payment-methods = %d, want 403", noneResp.StatusCode)
	}
}
