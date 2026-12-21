package sales

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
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
