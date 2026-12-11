package expenses

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

func TestEntryListFilterFromQuery(t *testing.T) {
	tests := []struct {
		name              string
		query             string
		wantStatus        int
		wantDefaultPosted bool
		wantDerivedStatus string
		wantRecordStatus  string
		wantErrorCode     apierr.Code
	}{
		{
			name:              "no status sets DefaultPosted",
			query:             "",
			wantStatus:        http.StatusOK,
			wantDefaultPosted: true,
		},
		{
			name:              "status=unpaid sets DerivedStatus and DefaultPosted",
			query:             "?status=unpaid",
			wantStatus:        http.StatusOK,
			wantDefaultPosted: true,
			wantDerivedStatus: statusUnpaid,
		},
		{
			name:              "status=partial sets DerivedStatus and DefaultPosted",
			query:             "?status=partial",
			wantStatus:        http.StatusOK,
			wantDefaultPosted: true,
			wantDerivedStatus: statusPartial,
		},
		{
			name:              "status=paid sets DerivedStatus and DefaultPosted",
			query:             "?status=paid",
			wantStatus:        http.StatusOK,
			wantDefaultPosted: true,
			wantDerivedStatus: statusPaid,
		},
		{
			name:              "status=overdue sets DerivedStatus and DefaultPosted",
			query:             "?status=overdue",
			wantStatus:        http.StatusOK,
			wantDefaultPosted: true,
			wantDerivedStatus: statusFilterOverdue,
		},
		{
			name:              "status=void sets RecordStatus=void and leaves DefaultPosted false",
			query:             "?status=void",
			wantStatus:        http.StatusOK,
			wantDefaultPosted: false,
			wantRecordStatus:  "void",
		},
		{
			name:              "status=posted sets RecordStatus=posted and leaves DefaultPosted false",
			query:             "?status=posted",
			wantStatus:        http.StatusOK,
			wantDefaultPosted: false,
			wantRecordStatus:  "posted",
		},
		{
			name:          "status=bogus returns 400 invalid_status",
			query:         "?status=bogus",
			wantStatus:    http.StatusBadRequest,
			wantErrorCode: apierr.InvalidStatus,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got EntryListFilter
			app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
			app.Get("/entries", func(c fiber.Ctx) error {
				filter, err := entryListFilterFromQuery(c)
				if err != nil {
					return err
				}
				got = filter
				return c.SendStatus(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/entries"+tc.query, nil)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test: %v", err)
			}
			defer func() { _ = resp.Body.Close() }()

			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.wantStatus)
			}

			if tc.wantStatus != http.StatusOK {
				var body struct {
					Error string `json:"error"`
				}
				if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
					t.Fatalf("decode error body: %v", err)
				}
				if body.Error != string(tc.wantErrorCode) {
					t.Fatalf("error = %q, want %q", body.Error, tc.wantErrorCode)
				}
				return
			}

			if got.DefaultPosted != tc.wantDefaultPosted {
				t.Errorf("DefaultPosted = %v, want %v", got.DefaultPosted, tc.wantDefaultPosted)
			}

			gotDerived := ""
			if got.DerivedStatus != nil {
				gotDerived = *got.DerivedStatus
			}
			if gotDerived != tc.wantDerivedStatus {
				t.Errorf("DerivedStatus = %q, want %q", gotDerived, tc.wantDerivedStatus)
			}

			gotRecord := ""
			if got.RecordStatus != nil {
				gotRecord = *got.RecordStatus
			}
			if gotRecord != tc.wantRecordStatus {
				t.Errorf("RecordStatus = %q, want %q", gotRecord, tc.wantRecordStatus)
			}
		})
	}
}
