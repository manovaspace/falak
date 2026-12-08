package people

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

type stubRefusalWorkLogs struct {
	workLogErr error
	rateErr    error
}

func (s stubRefusalWorkLogs) RecordWorkLog(context.Context, NewWorkLog, string) (WorkLog, error) {
	return WorkLog{}, s.workLogErr
}

func (s stubRefusalWorkLogs) ListWorkLogs(context.Context, string, WorkLogSites) ([]WorkLog, error) {
	return nil, nil
}

func (s stubRefusalWorkLogs) VoidWorkLog(context.Context, uuid.UUID, string, string, func(WorkLog) bool) (WorkLog, error) {
	return WorkLog{}, nil
}

func (s stubRefusalWorkLogs) RecordEngagementRate(context.Context, NewEngagementRate, string) error {
	return s.rateErr
}

func (s stubRefusalWorkLogs) EngagementRates(context.Context, uuid.UUID, time.Time) (EngagementRateHistory, error) {
	return EngagementRateHistory{}, nil
}

func TestWorkLogWriteErrorMapsDatabaseRefusals(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want error
	}{
		{
			name: "no rate",
			err:  &pgconn.PgError{Code: "P0001", Message: "work log for engagement x cannot be recorded: no rate is in effect on 2026-12-01"},
			want: ErrWorkLogNoRate,
		},
		{
			name: "outside engagement",
			err:  &pgconn.PgError{Code: "P0001", Message: "work log date 2026-12-01 is outside engagement x"},
			want: ErrWorkLogOutsideEngagement,
		},
		{
			name: "wrong engagement type",
			err:  &pgconn.PgError{Code: "P0001", Message: "engagement x is not hourly or daily and carries no rate"},
			want: ErrWorkLogWrongEngagementType,
		},
		{
			name: "day taken",
			err:  &pgconn.PgError{Code: "23505"},
			want: ErrWorkLogDayTaken,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := workLogWriteError(tc.err, ErrWorkLogDayTaken)
			if !errors.Is(got, tc.want) {
				t.Fatalf("workLogWriteError() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestWorkLogRefusalCodes(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   apierr.Code
	}{
		{"no rate", ErrWorkLogNoRate, http.StatusBadRequest, apierr.WorkLogNoRate},
		{"outside engagement", ErrWorkLogOutsideEngagement, http.StatusBadRequest, apierr.WorkLogOutsideEngagement},
		{"wrong engagement type", ErrWorkLogWrongEngagementType, http.StatusBadRequest, apierr.WorkLogWrongEngagementType},
		{"day taken", ErrWorkLogDayTaken, http.StatusConflict, apierr.WorkLogDayTaken},
	}
	siteID := uuid.NewString()
	body := fmt.Sprintf(`{"engagement_id":%q,"party_id":%q,"site_id":%q,"log_date":"2026-12-01","minutes":60}`,
		uuid.NewString(), uuid.NewString(), siteID)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := siteGateApp(t, stubRefusalWorkLogs{workLogErr: tc.err}, siteChecker{all: true})
			status, raw := siteRequest(t, app, http.MethodPost, "/api/v1/people/work-logs", body)
			if status != tc.wantStatus {
				t.Fatalf("status = %d, want %d: %s", status, tc.wantStatus, raw)
			}
			var env struct {
				Error apierr.Code `json:"error"`
			}
			if err := json.Unmarshal([]byte(raw), &env); err != nil {
				t.Fatal(err)
			}
			if env.Error != tc.wantCode {
				t.Fatalf("error code = %q, want %q: %s", env.Error, tc.wantCode, raw)
			}
		})
	}
}
