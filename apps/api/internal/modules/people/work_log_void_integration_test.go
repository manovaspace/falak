package people

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/jalali"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// voidFixture is one hourly engagement at a site, with a rate of 500000 from 2000-01-01.
// The organization is the shared test organization, so the HTTP tests can sign in as it.
type voidFixture struct {
	t          *testing.T
	db         *sql.DB
	store      *Store
	ctx        context.Context
	org        uuid.UUID
	siteA      uuid.UUID
	siteB      uuid.UUID
	party      uuid.UUID
	engagement uuid.UUID
}

var voidDay = time.Date(2026, 6, 3, 0, 0, 0, 0, time.UTC)

func newVoidFixture(t *testing.T) voidFixture {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	org := testutil.OrgID
	ctx := orgCtx(org)
	siteA, err := structure.NewPostgresStore(db).DefaultSite(ctx)
	if err != nil {
		t.Fatalf("default site: %v", err)
	}
	siteB, err := structure.NewPostgresStore(db).CreateSite(ctx, structure.CreateSiteInput{
		Name: "Void second site", Type: structure.SiteBranch, ActorSubject: "setup",
	})
	if err != nil {
		t.Fatalf("second site: %v", err)
	}
	siteAID := siteA.ID
	party, err := parties.NewPostgresStore(db).CreateParty(ctx, parties.CreatePartyInput{
		Kind: parties.KindPerson, DisplayName: "Void Worker", ActorSubject: "setup",
		Roles:       []parties.RoleInput{{Role: parties.RoleStaff}},
		Engagements: []parties.EngagementInput{{SiteID: &siteAID, Type: parties.EngagementHourly, ActorSubject: "setup"}},
	})
	if err != nil {
		t.Fatalf("create hourly party: %v", err)
	}
	if len(party.Engagements) != 1 {
		t.Fatalf("engagements = %d, want 1", len(party.Engagements))
	}
	store := NewStore(db)
	fx := voidFixture{
		t: t, db: db, store: store, ctx: ctx, org: org,
		siteA: siteA.ID, siteB: siteB.ID, party: party.ID, engagement: party.Engagements[0].ID,
	}
	if err := store.RecordEngagementRate(ctx, NewEngagementRate{
		EngagementID: fx.engagement, EffectiveFrom: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), RateMinor: 500000,
	}, "setup"); err != nil {
		t.Fatalf("record rate: %v", err)
	}
	return fx
}

// record stores one live hourly log at site A on day.
func (fx voidFixture) record(day time.Time, minutes int64) WorkLog {
	fx.t.Helper()
	log, err := fx.store.RecordWorkLog(fx.ctx, NewWorkLog{
		EngagementID: fx.engagement, PartyID: fx.party, SiteID: fx.siteA, LogDate: day, Minutes: &minutes,
	}, "recorder-1")
	if err != nil {
		fx.t.Fatalf("record log on %s: %v", day.Format("2006-01-02"), err)
	}
	return log
}

// rowState reads the void columns of one log straight from the table.
func (fx voidFixture) rowState(id uuid.UUID) (voided bool, by, reason sql.NullString, minutes sql.NullInt32) {
	fx.t.Helper()
	tx, err := fx.db.BeginTx(context.Background(), nil)
	if err != nil {
		fx.t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`SELECT set_config('app.org_id', $1, true)`, fx.org.String()); err != nil {
		fx.t.Fatal(err)
	}
	var voidedAt sql.NullTime
	if err := tx.QueryRow(`SELECT voided_at, voided_by_subject, void_reason, minutes FROM people.work_logs WHERE id = $1`, id).
		Scan(&voidedAt, &by, &reason, &minutes); err != nil {
		fx.t.Fatalf("read log %s: %v", id, err)
	}
	return voidedAt.Valid, by, reason, minutes
}

func (fx voidFixture) countRows(query string, args ...any) int {
	fx.t.Helper()
	tx, err := fx.db.BeginTx(context.Background(), nil)
	if err != nil {
		fx.t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`SELECT set_config('app.org_id', $1, true)`, fx.org.String()); err != nil {
		fx.t.Fatal(err)
	}
	var n int
	if err := tx.QueryRow(query, args...).Scan(&n); err != nil {
		fx.t.Fatalf("count: %v", err)
	}
	return n
}

// execAsOrg runs one statement as the owner, in the organization's scope, and returns its error.
func (fx voidFixture) execAsOrg(query string, args ...any) error {
	tx, err := fx.db.BeginTx(context.Background(), nil)
	if err != nil {
		fx.t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`SELECT set_config('app.org_id', $1, true)`, fx.org.String()); err != nil {
		fx.t.Fatal(err)
	}
	if _, err := tx.Exec(query, args...); err != nil {
		return err
	}
	return tx.Commit()
}

// voidHTTPApp mounts the People routes with the store and a permission checker that holds
// the work-log permission at the given sites. The signed-in subject is subject.
func voidHTTPApp(t *testing.T, store WorkLogPersister, org uuid.UUID, subject string, checker siteChecker) *fiber.App {
	t.Helper()
	auth := identity.Authenticator{
		Verifier:    gateVerifier{subject: subject, org: org.String()},
		Repository:  identity.Repository{Roles: gateRoles{}},
		Authorizer:  checker,
		FallbackOrg: org,
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	Handler{WorkLogs: store, Auth: auth}.RegisterRoutes(app.Group("/api/v1"))
	return app
}

// workLogGateApp mounts the People routes with a checker that holds exactly the given
// permissions, organization-wide, and the real store.
func workLogGateApp(t *testing.T, store WorkLogPersister, org uuid.UUID, held ...authorization.Permission) *fiber.App {
	t.Helper()
	granted := make(map[authorization.Permission]bool, len(held))
	for _, permission := range held {
		granted[permission] = true
	}
	auth := identity.Authenticator{
		Verifier:    gateVerifier{subject: "caller", org: org.String()},
		Repository:  identity.Repository{Roles: gateRoles{}},
		Authorizer:  gateChecker{held: granted},
		FallbackOrg: org,
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	Handler{WorkLogs: store, Auth: auth}.RegisterRoutes(app.Group("/api/v1"))
	return app
}

func voidBody(reason string) string {
	return fmt.Sprintf(`{"reason":%q}`, reason)
}

func voidURL(id uuid.UUID) string {
	return fmt.Sprintf("/api/v1/people/work-logs/%s/void", id)
}

func recordURL() string { return "/api/v1/people/work-logs" }

func logJSON(fx voidFixture, day string, minutes int64) string {
	return fmt.Sprintf(`{"engagement_id":%q,"party_id":%q,"site_id":%q,"log_date":%q,"minutes":%d}`,
		fx.engagement, fx.party, fx.siteA, day, minutes)
}

// TestVoidKeepsTheRowReasonAndActor: a void answers 200 with the void fields, the row stays,
// and the table holds the reason and the subject that voided it.
func TestVoidKeepsTheRowReasonAndActor(t *testing.T) {
	fx := newVoidFixture(t)
	log := fx.record(voidDay, 480)
	app := voidHTTPApp(t, fx.store, fx.org, "manager-1", siteChecker{all: true})

	status, body := siteRequest(t, app, http.MethodPost, voidURL(log.ID), voidBody("  wrong hours  "))
	if status != http.StatusOK {
		t.Fatalf("void = %d %s, want 200", status, body)
	}
	if !strings.Contains(body, `"void_reason":"wrong hours"`) || !strings.Contains(body, `"voided_by":"manager-1"`) || strings.Contains(body, `"voided_at":null`) {
		t.Fatalf("void response lacks the trace: %s", body)
	}
	voided, by, reason, minutes := fx.rowState(log.ID)
	if !voided || by.String != "manager-1" || reason.String != "wrong hours" {
		t.Fatalf("row after void: voided=%t by=%q reason=%q", voided, by.String, reason.String)
	}
	if !minutes.Valid || minutes.Int32 != 480 {
		t.Fatalf("void changed the recorded minutes: %+v", minutes)
	}
	if n := fx.countRows(`SELECT COUNT(*) FROM people.work_logs WHERE id = $1`, log.ID); n != 1 {
		t.Fatalf("rows for the voided log = %d, want 1: a void keeps the row", n)
	}
}

// TestVoidRefusals covers each refusal: a blank or long reason, no permission, a holder
// at another site, an unknown log, and a second void of the same log.
func TestVoidRefusals(t *testing.T) {
	fx := newVoidFixture(t)
	log := fx.record(voidDay, 480)
	owner := voidHTTPApp(t, fx.store, fx.org, "manager-1", siteChecker{all: true})

	cases := []struct {
		name    string
		app     *fiber.App
		id      uuid.UUID
		body    string
		want    int
		code    string
		wantRow bool
	}{
		{"blank reason", owner, log.ID, voidBody("   "), http.StatusBadRequest, "reason_required", false},
		{"missing reason", owner, log.ID, `{}`, http.StatusBadRequest, "reason_required", false},
		{"reason over 500 characters", owner, log.ID, voidBody(strings.Repeat("ر", 501)), http.StatusBadRequest, "invalid_reason", false},
		{"no work-log permission at any site", voidHTTPApp(t, fx.store, fx.org, "nobody", siteChecker{}), log.ID, voidBody("x"), http.StatusForbidden, "forbidden", false},
		{"holder at another site", voidHTTPApp(t, fx.store, fx.org, "other", siteChecker{sites: map[string]bool{fx.siteB.String(): true}}), log.ID, voidBody("x"), http.StatusForbidden, "forbidden", false},
		{"unknown log", owner, uuid.New(), voidBody("x"), http.StatusNotFound, "not_found", false},
		{"bad id", owner, uuid.Nil, voidBody("x"), http.StatusBadRequest, "invalid_request", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := voidURL(tc.id)
			if tc.name == "bad id" {
				target = "/api/v1/people/work-logs/not-a-uuid/void"
			}
			status, body := siteRequest(t, tc.app, http.MethodPost, target, tc.body)
			if status != tc.want || !strings.Contains(body, `"error":"`+tc.code+`"`) {
				t.Fatalf("void = %d %s, want %d %s", status, body, tc.want, tc.code)
			}
			if voided, _, _, _ := fx.rowState(log.ID); voided != tc.wantRow {
				t.Fatalf("refused void changed the row: voided=%t", voided)
			}
		})
	}

	// A second void of the same log is refused with 409, and the first void's reason stays.
	if status, body := siteRequest(t, owner, http.MethodPost, voidURL(log.ID), voidBody("first")); status != http.StatusOK {
		t.Fatalf("first void = %d %s", status, body)
	}
	status, body := siteRequest(t, owner, http.MethodPost, voidURL(log.ID), voidBody("second"))
	if status != http.StatusConflict || !strings.Contains(body, `"error":"conflict"`) {
		t.Fatalf("second void = %d %s, want 409 conflict", status, body)
	}
	if _, _, reason, _ := fx.rowState(log.ID); reason.String != "first" {
		t.Fatalf("second void overwrote the reason: %q", reason.String)
	}
}

// TestRecordTheSameDayAgainAfterVoid: after a void the engagement records that day again;
// a second live log for the day is still refused with 409.
func TestRecordTheSameDayAgainAfterVoid(t *testing.T) {
	fx := newVoidFixture(t)
	log := fx.record(voidDay, 480)
	app := voidHTTPApp(t, fx.store, fx.org, "manager-1", siteChecker{all: true})
	if status, body := siteRequest(t, app, http.MethodPost, voidURL(log.ID), voidBody("typo")); status != http.StatusOK {
		t.Fatalf("void = %d %s", status, body)
	}

	status, body := siteRequest(t, app, http.MethodPost, recordURL(), logJSON(fx, "2026-06-03", 450))
	if status != http.StatusCreated {
		t.Fatalf("record after void = %d %s, want 201", status, body)
	}
	status, body = siteRequest(t, app, http.MethodPost, recordURL(), logJSON(fx, "2026-06-03", 300))
	if status != http.StatusConflict {
		t.Fatalf("second live log on the same day = %d %s, want 409", status, body)
	}
	if n := fx.countRows(`SELECT COUNT(*) FROM people.work_logs WHERE engagement_id = $1 AND log_date = $2 AND voided_at IS NULL`, fx.engagement, voidDay); n != 1 {
		t.Fatalf("live logs for the day = %d, want 1", n)
	}
	if n := fx.countRows(`SELECT COUNT(*) FROM people.work_logs WHERE engagement_id = $1 AND log_date = $2`, fx.engagement, voidDay); n != 2 {
		t.Fatalf("rows for the day = %d, want 2 (the voided one and the new one)", n)
	}
}

// TestVoidLeavesRatesAndPayAlone: a void changes no rate row, and the voided log is out of
// the period's logs and out of its pay.
func TestVoidLeavesRatesAndPayAlone(t *testing.T) {
	fx := newVoidFixture(t)
	log := fx.record(voidDay, 480)
	ratesBefore := fx.countRows(`SELECT COUNT(*) FROM people.engagement_rates WHERE engagement_id = $1`, fx.engagement)
	period := jalali.MonthOf(voidDay).Key()

	if logs, err := fx.store.ListWorkLogs(fx.ctx, period, WorkLogSites{All: true}); err != nil || len(logs) != 1 {
		t.Fatalf("list before void = %d logs, %v; want 1", len(logs), err)
	}
	pay := func() WorkPayByParty {
		t.Helper()
		var out WorkPayByParty
		err := fx.store.withOrgTx(fx.ctx, true, func(q *sqlcgen.Queries) error {
			var loadErr error
			out, _, loadErr = loadWorkPay(fx.ctx, q, fx.org, period)
			return loadErr
		})
		if err != nil {
			t.Fatalf("load work pay: %v", err)
		}
		return out
	}
	if got := pay(); len(got[fx.party]) != 1 || got[fx.party][0].Minutes != 480 {
		t.Fatalf("pay before void = %+v, want 480 minutes", got)
	}

	app := voidHTTPApp(t, fx.store, fx.org, "manager-1", siteChecker{all: true})
	if status, body := siteRequest(t, app, http.MethodPost, voidURL(log.ID), voidBody("duplicate")); status != http.StatusOK {
		t.Fatalf("void = %d %s", status, body)
	}

	if logs, err := fx.store.ListWorkLogs(fx.ctx, period, WorkLogSites{All: true}); err != nil || len(logs) != 0 {
		t.Fatalf("list after void = %d logs, %v; want none", len(logs), err)
	}
	if got := pay(); len(got) != 0 {
		t.Fatalf("pay after void = %+v, want no entry for the voided log", got)
	}
	if ratesAfter := fx.countRows(`SELECT COUNT(*) FROM people.engagement_rates WHERE engagement_id = $1`, fx.engagement); ratesAfter != ratesBefore {
		t.Fatalf("rate rows changed by a void: %d -> %d", ratesBefore, ratesAfter)
	}
}

// TestWorkLogRowsOnlyChangeByVoid: the database refuses every change except a void of a
// live log, and refuses delete, so no edit or un-void can be written past the handler.
func TestWorkLogRowsOnlyChangeByVoid(t *testing.T) {
	fx := newVoidFixture(t)
	live := fx.record(voidDay, 480)
	voided := fx.record(voidDay.AddDate(0, 0, 1), 420)
	if err := fx.execAsOrg(`UPDATE people.work_logs SET voided_at = now(), voided_by_subject = 'x', void_reason = 'r' WHERE id = $1`, voided.ID); err != nil {
		t.Fatalf("void by SQL: %v", err)
	}

	refused := []struct {
		name  string
		query string
		args  []any
		want  string
	}{
		{"edit minutes of a live log", `UPDATE people.work_logs SET minutes = 60 WHERE id = $1`, []any{live.ID}, "changes only by a void"},
		{"edit the note of a live log", `UPDATE people.work_logs SET note = 'x' WHERE id = $1`, []any{live.ID}, "changes only by a void"},
		{"void and edit minutes in one statement", `UPDATE people.work_logs SET voided_at = now(), voided_by_subject = 'x', void_reason = 'r', minutes = 60 WHERE id = $1`, []any{live.ID}, "can only change its void columns"},
		{"void with no reason", `UPDATE people.work_logs SET voided_at = now(), voided_by_subject = 'x' WHERE id = $1`, []any{live.ID}, "work_logs_void_state_check"},
		{"void a second time", `UPDATE people.work_logs SET voided_at = now(), voided_by_subject = 'y', void_reason = 'again' WHERE id = $1`, []any{voided.ID}, "is void and cannot change"},
		{"un-void", `UPDATE people.work_logs SET voided_at = NULL, voided_by_subject = NULL, void_reason = NULL WHERE id = $1`, []any{voided.ID}, "is void and cannot change"},
		{"delete a live log", `DELETE FROM people.work_logs WHERE id = $1`, []any{live.ID}, "DELETE is not allowed"},
		{"delete a voided log", `DELETE FROM people.work_logs WHERE id = $1`, []any{voided.ID}, "DELETE is not allowed"},
	}
	for _, tc := range refused {
		t.Run(tc.name, func(t *testing.T) {
			err := fx.execAsOrg(tc.query, tc.args...)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("statement error = %v, want one containing %q", err, tc.want)
			}
		})
	}
	if v, _, reason, minutes := fx.rowState(voided.ID); !v || reason.String != "r" || minutes.Int32 != 420 {
		t.Fatalf("voided row changed after refused statements: voided=%t reason=%q minutes=%+v", v, reason.String, minutes)
	}
	if v, _, _, minutes := fx.rowState(live.ID); v || minutes.Int32 != 480 {
		t.Fatalf("live row changed after refused statements: voided=%t minutes=%+v", v, minutes)
	}
}

// TestEngagementRateHistoryAndInEffect: the rate in effect is the latest row on or before the
// day asked for, the history is in date order, and a rate from another organization is not seen.
func TestEngagementRateHistoryAndInEffect(t *testing.T) {
	fx := newVoidFixture(t)
	ctx := fx.ctx
	if err := fx.store.RecordEngagementRate(ctx, NewEngagementRate{
		EngagementID: fx.engagement, EffectiveFrom: time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC), RateMinor: 700000,
	}, "setup"); err != nil {
		t.Fatalf("second rate: %v", err)
	}

	on := time.Date(2026, 6, 3, 12, 0, 0, 0, time.UTC)
	history, err := fx.store.EngagementRates(ctx, fx.engagement, on)
	if err != nil {
		t.Fatal(err)
	}
	if len(history.History) != 2 {
		t.Fatalf("history = %+v, want 2 rows", history)
	}
	if history.History[0].RateMinor != 500000 || history.History[1].RateMinor != 700000 {
		t.Fatalf("history rates = %+v, want 500000 then 700000", history.History)
	}
	if history.InEffect == nil || history.InEffect.RateMinor != 500000 {
		t.Fatalf("in effect on 2026-06-03 = %+v, want 500000", history.InEffect)
	}

	later, err := fx.store.EngagementRates(ctx, fx.engagement, time.Date(2026, 6, 11, 0, 0, 0, 0, time.UTC))
	if err != nil || later.InEffect == nil || later.InEffect.RateMinor != 700000 {
		t.Fatalf("in effect on 2026-06-11 = %+v, %v; want 700000", later.InEffect, err)
	}

	before, err := fx.store.EngagementRates(ctx, fx.engagement, time.Date(1999, 12, 1, 0, 0, 0, 0, time.UTC))
	if err != nil || before.InEffect != nil || len(before.History) != 2 {
		t.Fatalf("before any rate = %+v, %v; want no rate in effect and the history kept", before, err)
	}

	other, err := fx.store.EngagementRates(orgCtx(uuid.New()), fx.engagement, on)
	if err != nil || other.InEffect != nil || len(other.History) != 0 {
		t.Fatalf("other organization = %+v, %v; want no rows", other, err)
	}
}

// TestEngagementRateReadNeedsPayrollRead: the rate read needs people.payroll.read alone. A
// caller without it is refused and gets no amount; an unknown engagement gets an empty history.
func TestEngagementRateReadNeedsPayrollRead(t *testing.T) {
	fx := newVoidFixture(t)
	target := "/api/v1/people/engagement-rates?engagement_id=" + fx.engagement.String()

	cases := []struct {
		name string
		held []authorization.Permission
		want int
	}{
		{"people.manage and people.work_logs.record, no payroll read", []authorization.Permission{identity.PermPeopleManage, identity.PermPeopleWorkLogsRecord}, http.StatusForbidden},
		{"people.work_logs.record alone", []authorization.Permission{identity.PermPeopleWorkLogsRecord}, http.StatusForbidden},
		{"people.payroll.read alone", []authorization.Permission{identity.PermPeoplePayrollRead}, http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := workLogGateApp(t, fx.store, fx.org, tc.held...)
			status, body := siteRequest(t, app, http.MethodGet, target, "")
			if status != tc.want {
				t.Fatalf("GET = %d %s, want %d", status, body, tc.want)
			}
			if tc.want != http.StatusOK && (strings.Contains(body, "500000") || strings.Contains(body, "rate_in_effect")) {
				t.Fatalf("refused rate read leaked an amount: %s", body)
			}
			if tc.want == http.StatusOK {
				if !strings.Contains(body, `"rate_in_effect":{"effective_from":"2000-01-01","rate_minor_units":"500000"}`) ||
					!strings.Contains(body, `"history":[{"effective_from":"2000-01-01","rate_minor_units":"500000"}]`) {
					t.Fatalf("rate read body = %s", body)
				}
			}
		})
	}

	app := workLogGateApp(t, fx.store, fx.org, identity.PermPeoplePayrollRead)
	status, body := siteRequest(t, app, http.MethodGet, "/api/v1/people/engagement-rates?engagement_id="+uuid.NewString(), "")
	if status != http.StatusOK || !strings.Contains(body, `"history":[]`) || !strings.Contains(body, `"rate_in_effect":null`) {
		t.Fatalf("unknown engagement = %d %s, want 200 with an empty history", status, body)
	}
	status, body = siteRequest(t, app, http.MethodGet, "/api/v1/people/engagement-rates?engagement_id=nope", "")
	if status != http.StatusBadRequest {
		t.Fatalf("bad engagement_id = %d %s, want 400", status, body)
	}
}

// TestMigration00109VoidDownAndUp: Down refuses while a voided log exists and works on live
// logs; it puts the day key back, and Up restores the void columns and the live-day key.
func TestMigration00109VoidDownAndUp(t *testing.T) {
	fx := newVoidFixture(t)
	live := fx.record(voidDay, 480)
	if err := fx.execAsOrg(`UPDATE people.work_logs SET voided_at = now(), voided_by_subject = 'x', void_reason = 'r' WHERE id = $1`, live.ID); err != nil {
		t.Fatalf("void: %v", err)
	}
	if err := migrations.DownTo(fx.db, 108); err == nil || !strings.Contains(err.Error(), "voided rows") {
		t.Fatalf("Down with a voided log = %v, want refusal", err)
	}
	if fx.indexExists("work_logs_org_engagement_day_live_key") != true {
		t.Fatal("refused Down left the database without the live-day index")
	}

	// A void-free database rolls back and forward again.
	clean := newVoidFixture(t)
	clean.record(voidDay, 480)
	if err := migrations.DownTo(clean.db, 108); err != nil {
		t.Fatalf("Down without voided logs: %v", err)
	}
	if clean.indexExists("work_logs_org_engagement_day_live_key") || !clean.constraintExists("work_logs_org_engagement_day_key") {
		t.Fatal("Down did not restore the table-wide day key")
	}
	if err := migrations.Up(clean.db); err != nil {
		t.Fatalf("Up after Down: %v", err)
	}
	if !clean.indexExists("work_logs_org_engagement_day_live_key") || clean.constraintExists("work_logs_org_engagement_day_key") {
		t.Fatal("Up did not restore the live-day index")
	}
}

func (fx voidFixture) indexExists(name string) bool {
	fx.t.Helper()
	var n int
	if err := fx.db.QueryRow(`SELECT COUNT(*) FROM pg_indexes WHERE schemaname = 'people' AND indexname = $1`, name).Scan(&n); err != nil {
		fx.t.Fatal(err)
	}
	return n == 1
}

func (fx voidFixture) constraintExists(name string) bool {
	fx.t.Helper()
	var n int
	if err := fx.db.QueryRow(`SELECT COUNT(*) FROM pg_constraint WHERE conname = $1`, name).Scan(&n); err != nil {
		fx.t.Fatal(err)
	}
	return n == 1
}
