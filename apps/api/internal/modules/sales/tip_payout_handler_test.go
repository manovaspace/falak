package sales

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
)

type stubTipPayoutStore struct {
	balances TipBalancesView
	err      error
}

func (s stubTipPayoutStore) TipBalances(_ context.Context, _ uuid.UUID) (TipBalancesView, error) {
	return s.balances, s.err
}

func (s stubTipPayoutStore) PayTips(_ context.Context, _ TipPayoutRequest, _ TipPayoutFinance) (TipPayout, bool, error) {
	return TipPayout{}, false, s.err
}

type stubTipPartyReader struct {
	names map[uuid.UUID]string
}

func (s stubTipPartyReader) PartyExists(_ context.Context, _ uuid.UUID) (bool, error) {
	return true, nil
}

func (s stubTipPartyReader) PartyNames(_ context.Context, _ []uuid.UUID) (map[uuid.UUID]string, error) {
	return s.names, nil
}

type stubTipHoursReader struct {
	minutes map[uuid.UUID]int64
	err     error
}

func (s stubTipHoursReader) WorkMinutesByParty(_ context.Context, _ uuid.UUID, _ string) (map[uuid.UUID]int64, error) {
	return s.minutes, s.err
}

type panicTipFinance struct{}

func (panicTipFinance) PostTipPayout(_ context.Context, _ TipPayoutPostInput) ([]uuid.UUID, error) {
	panic("PostTipPayout must not be called during split-preview")
}

func newTipSplitPreviewTestApp(t *testing.T, h Handler, siteID uuid.UUID, subject string, grant bool) *fiber.App {
	t.Helper()
	catalog, err := identity.NewCatalog()
	if err != nil {
		t.Fatal(err)
	}
	orgID := uuid.NewString()
	store := memstore.New()
	store.SetRoles(orgID, identity.SystemRoles())
	if grant {
		store.SetAssignments(orgID, subject, []authorization.Assignment{
			{OrgID: orgID, Subject: subject, RoleKey: string(identity.RoleSiteManager), Scope: identity.SiteScope(siteID.String())},
		})
	}
	authz := authorization.NewRBAC(catalog, store)

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c fiber.Ctx, err error) error {
			var ae *apierr.Failure
			if errors.As(err, &ae) {
				return c.Status(ae.Status).JSON(fiber.Map{"code": ae.Code, "message": ae.Message})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
		},
	})
	app.Use(func(c fiber.Ctx) error {
		c.SetContext(identity.WithAuthorization(c.Context(), authz, authorization.Principal{Subject: subject, OrgID: orgID}))
		return c.Next()
	})
	app.Post("/api/v1/sales/tips/split-preview", h.previewTipSplit)
	return app
}

func TestSalesErrorMapsTipPayoutErrors(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   apierr.Code
	}{
		{
			name:       "tip box not found",
			err:        ErrTipBoxNotFound,
			wantStatus: fiber.StatusBadRequest,
			wantCode:   apierr.SalesTipBoxNotFound,
		},
		{
			name:       "closed fiscal period",
			err:        ErrPeriodClosed,
			wantStatus: fiber.StatusForbidden,
			wantCode:   apierr.PeriodClosed,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := salesError(tc.err)
			var ae *apierr.Failure
			if !errors.As(got, &ae) {
				t.Fatalf("salesError(%v) = %T, want *apierr.Failure", tc.err, got)
			}
			if ae.Status != tc.wantStatus || ae.Code != tc.wantCode {
				t.Fatalf("salesError(%v) = (%d, %s), want (%d, %s)", tc.err, ae.Status, ae.Code, tc.wantStatus, tc.wantCode)
			}
		})
	}
}

func TestGetTipBalancesOmitsZeroBalancePersons(t *testing.T) {
	siteID := uuid.New()
	owedID := uuid.New()
	settledID := uuid.New()

	h := Handler{
		TipPayouts: stubTipPayoutStore{
			balances: TipBalancesView{
				SharedMinor: 5000,
				Persons: map[uuid.UUID]int64{
					owedID:    12000,
					settledID: 0,
				},
			},
		},
		Parties: stubTipPartyReader{
			names: map[uuid.UUID]string{
				owedID:    "Ali",
				settledID: "Reza",
			},
		},
	}

	app := fiber.New()
	app.Get("/api/v1/sales/tips/balances", h.getTipBalances)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/sales/tips/balances?site_id="+siteID.String(), nil)
	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.StatusCode)
	}
	var body tipBalancesBody
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.SharedMinor != 5000 {
		t.Fatalf("shared_minor = %d, want 5000", body.SharedMinor)
	}
	if len(body.Persons) != 1 || body.Persons[0].PartyID != owedID || body.Persons[0].AmountMinor != 12000 {
		t.Fatalf("persons = %+v, want only owedID (%s) with 12000", body.Persons, owedID)
	}
}

func TestPreviewTipSplitEqualUsesSplitSharedTipWithoutFinance(t *testing.T) {
	siteID := uuid.New()
	h := Handler{
		TipPayouts: stubTipPayoutStore{balances: TipBalancesView{SharedMinor: 100}},
		TipFinance: panicTipFinance{},
		Parties: stubTipPartyReader{
			names: map[uuid.UUID]string{
				tipPartyA: "Ali",
				tipPartyB: "Bina",
				tipPartyC: "Cyrus",
			},
		},
	}
	app := newTipSplitPreviewTestApp(t, h, siteID, "mgr", true)

	payload, _ := json.Marshal(map[string]any{
		"site_id":             siteID.String(),
		"split_mode":          "equal",
		"recipient_party_ids": []string{tipPartyC.String(), tipPartyA.String(), tipPartyB.String()},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/sales/tips/split-preview", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.StatusCode)
	}
	var got tipSplitPreviewBody
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.TotalMinor != 100 || got.SplitMode != TipSplitEqual || got.Period != nil {
		t.Fatalf("unexpected header: %+v", got)
	}
	if len(got.Allocations) != 3 {
		t.Fatalf("len(allocations) = %d, want 3", len(got.Allocations))
	}
	want := []struct {
		id     uuid.UUID
		name   string
		amount int64
	}{
		{tipPartyA, "Ali", 40},
		{tipPartyB, "Bina", 30},
		{tipPartyC, "Cyrus", 30},
	}
	for i, w := range want {
		if got.Allocations[i].RecipientPartyID != w.id || got.Allocations[i].PartyName != w.name || got.Allocations[i].AmountMinor != w.amount {
			t.Fatalf("allocation[%d] = %+v, want %+v", i, got.Allocations[i], w)
		}
		if got.Allocations[i].Minutes != nil {
			t.Fatalf("allocation[%d].minutes should be nil for equal split", i)
		}
	}
}

func TestPreviewTipSplitHoursWithExplicitTotal(t *testing.T) {
	siteID := uuid.New()
	h := Handler{
		TipFinance: panicTipFinance{},
		TipHours: stubTipHoursReader{
			minutes: map[uuid.UUID]int64{
				tipPartyA: 60,
				tipPartyB: 30,
				tipPartyC: 10,
			},
		},
		Parties: stubTipPartyReader{
			names: map[uuid.UUID]string{
				tipPartyA: "Ali",
				tipPartyB: "Bina",
				tipPartyC: "Cyrus",
			},
		},
	}
	app := newTipSplitPreviewTestApp(t, h, siteID, "mgr", true)

	payload, _ := json.Marshal(map[string]any{
		"site_id":             siteID.String(),
		"total_minor":         1000,
		"split_mode":          "hours",
		"period":              "2026-03",
		"recipient_party_ids": []string{tipPartyA.String(), tipPartyB.String(), tipPartyC.String()},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/sales/tips/split-preview", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.StatusCode)
	}
	var got tipSplitPreviewBody
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Period == nil || *got.Period != "2026-03" || got.TotalMinor != 1000 {
		t.Fatalf("unexpected header: %+v", got)
	}
	wantAmounts := []int64{600, 300, 100}
	wantMinutes := []int64{60, 30, 10}
	for i := range wantAmounts {
		if got.Allocations[i].AmountMinor != wantAmounts[i] {
			t.Fatalf("allocation[%d].amount_minor = %d, want %d", i, got.Allocations[i].AmountMinor, wantAmounts[i])
		}
		if got.Allocations[i].Minutes == nil || *got.Allocations[i].Minutes != wantMinutes[i] {
			t.Fatalf("allocation[%d].minutes = %v, want %d", i, got.Allocations[i].Minutes, wantMinutes[i])
		}
	}
}

func TestPreviewTipSplitErrorsAndPermissions(t *testing.T) {
	siteID := uuid.New()
	h := Handler{
		TipPayouts: stubTipPayoutStore{balances: TipBalancesView{SharedMinor: 15}},
		TipFinance: panicTipFinance{},
		Parties:    stubTipPartyReader{names: map[uuid.UUID]string{tipPartyA: "Ali", tipPartyB: "Bina"}},
	}

	t.Run("fractional_toman explicit total", func(t *testing.T) {
		app := newTipSplitPreviewTestApp(t, h, siteID, "mgr", true)
		payload, _ := json.Marshal(map[string]any{
			"site_id":             siteID.String(),
			"total_minor":         15,
			"split_mode":          "equal",
			"recipient_party_ids": []string{tipPartyA.String(), tipPartyB.String()},
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/sales/tips/split-preview", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		res, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test: %v", err)
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", res.StatusCode)
		}
		var errBody struct {
			Code apierr.Code `json:"code"`
		}
		if err := json.NewDecoder(res.Body).Decode(&errBody); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if errBody.Code != apierr.FractionalToman {
			t.Fatalf("code = %s, want %s", errBody.Code, apierr.FractionalToman)
		}
	})

	t.Run("fractional_toman balance total", func(t *testing.T) {
		app := newTipSplitPreviewTestApp(t, h, siteID, "mgr", true)
		payload, _ := json.Marshal(map[string]any{
			"site_id":             siteID.String(),
			"split_mode":          "equal",
			"recipient_party_ids": []string{tipPartyA.String(), tipPartyB.String()},
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/sales/tips/split-preview", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		res, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test: %v", err)
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", res.StatusCode)
		}
		var errBody struct {
			Code apierr.Code `json:"code"`
		}
		if err := json.NewDecoder(res.Body).Decode(&errBody); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if errBody.Code != apierr.FractionalToman {
			t.Fatalf("code = %s, want %s", errBody.Code, apierr.FractionalToman)
		}
	})

	t.Run("forbidden without site sales.tips.payout", func(t *testing.T) {
		app := newTipSplitPreviewTestApp(t, h, siteID, "no-perm", false)
		payload, _ := json.Marshal(map[string]any{
			"site_id":             siteID.String(),
			"total_minor":         100,
			"split_mode":          "equal",
			"recipient_party_ids": []string{tipPartyA.String()},
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/sales/tips/split-preview", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		res, err := app.Test(req)
		if err != nil {
			t.Fatalf("app.Test: %v", err)
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", res.StatusCode)
		}
	})
}
