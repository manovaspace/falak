package discrepancies_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/businessday"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

type discInboxItemJSON struct {
	ID              uuid.UUID  `json:"id"`
	SiteID          *uuid.UUID `json:"site_id,omitempty"`
	Kind            string     `json:"kind"`
	Status          string     `json:"status"`
	Difference      string     `json:"difference"`
	DetectedAt      time.Time  `json:"detected_at"`
	AssignedRole    string     `json:"assigned_role"`
	AssigneeSubject *string    `json:"assignee_subject,omitempty"`
	DueOn           *string    `json:"due_on,omitempty"`
	ResolutionKind  *string    `json:"resolution_kind,omitempty"`
	ResolutionNote  *string    `json:"resolution_note,omitempty"`
	AllowedActions  []string   `json:"allowed_actions"`
}

type discHistoryEntryJSON struct {
	ID                      uuid.UUID `json:"id"`
	DiscrepancyID           uuid.UUID `json:"discrepancy_id"`
	EventKind               string    `json:"event_kind"`
	ActorSubject            *string   `json:"actor_subject,omitempty"`
	PreviousAssignedRole    *string   `json:"previous_assigned_role,omitempty"`
	NewAssignedRole         *string   `json:"new_assigned_role,omitempty"`
	PreviousAssigneeSubject *string   `json:"previous_assignee_subject,omitempty"`
	NewAssigneeSubject      *string   `json:"new_assignee_subject,omitempty"`
	PreviousDueOn           *string   `json:"previous_due_on,omitempty"`
	NewDueOn                *string   `json:"new_due_on,omitempty"`
	ResolutionKind          *string   `json:"resolution_kind,omitempty"`
	Note                    *string   `json:"note,omitempty"`
	CreatedAt               time.Time `json:"created_at"`
}

type discHistoryPageJSON struct {
	Items []discHistoryEntryJSON `json:"items"`
}

func tehranTodayCivil() time.Time {
	now := time.Now().In(businessday.TehranLocation())
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

func TestDiscrepancyInboxDefaultsSortSearchAndDuePresets(t *testing.T) {
	h := newDiscrepancyHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	h.grantRole(t, testutil.OrgID, "inbox-user", "inbox_user", nil,
		identity.PermDiscrepanciesRead,
		identity.PermDiscrepanciesResolve,
	)
	tok := h.token(t, testutil.OrgID, "inbox-user")
	site, err := h.structureStore.DefaultSite(ctx)
	if err != nil {
		t.Fatal(err)
	}

	today := tehranTodayCivil()
	yesterday := today.AddDate(0, 0, -1)
	tomorrow := today.AddDate(0, 0, 1)

	t1 := time.Date(2026, 10, 1, 8, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 10, 2, 8, 0, 0, 0, time.UTC)
	t3 := time.Date(2026, 10, 3, 8, 0, 0, 0, time.UTC)
	t4 := time.Date(2026, 10, 4, 8, 0, 0, 0, time.UTC)

	assigneeAli := "user-ali"
	srcOverdue := uuid.New()

	dOverdue, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:          &site.ID,
		Kind:            discrepancies.KindCashOverShort,
		SourceRefs:      []refs.Ref{{Module: "sales", Type: "day_close", ID: srcOverdue, Version: 1}},
		Expected:        "1000",
		Actual:          "900",
		Difference:      "-100",
		Unit:            "IRR",
		DetectedAt:      &t1,
		AssigneeSubject: &assigneeAli,
		DueOn:           &yesterday,
	})
	if err != nil {
		t.Fatal(err)
	}
	dToday, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:     &site.ID,
		Kind:       discrepancies.KindQuantityShort,
		SourceRefs: []refs.Ref{{Module: "inventory", Type: "receive_batch", ID: uuid.New(), Version: 1}},
		Expected:   "50",
		Actual:     "20",
		Difference: "-30",
		Unit:       "کیلوگرم",
		DetectedAt: &t2,
		DueOn:      &today,
	})
	if err != nil {
		t.Fatal(err)
	}
	dUpcoming, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:     &site.ID,
		Kind:       discrepancies.KindPriceVariance,
		SourceRefs: []refs.Ref{{Module: "finance", Type: "entry", ID: uuid.New(), Version: 1}},
		Expected:   "1000",
		Actual:     "1500",
		Difference: "500",
		Unit:       "IRR",
		DetectedAt: &t3,
		DueOn:      &tomorrow,
	})
	if err != nil {
		t.Fatal(err)
	}
	dResolved, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:     &site.ID,
		Kind:       discrepancies.KindSettlementMismatch,
		SourceRefs: []refs.Ref{{Module: "finance", Type: "settlement", ID: uuid.New(), Version: 1}},
		Expected:   "200",
		Actual:     "100",
		Difference: "-100",
		Unit:       "IRR",
		DetectedAt: &t4,
	})
	if err != nil {
		t.Fatal(err)
	}
	note := "تصحیح حساب با کلمه کلیدی یگانه"
	if _, err := h.store.Resolve(ctx, dResolved.ID, discrepancies.ResolveInput{
		ResolutionKind: "corrected",
		ResolutionNote: &note,
		ActorSubject:   "inbox-user",
	}); err != nil {
		t.Fatal(err)
	}

	assertIDs := func(query string, wantIDs []uuid.UUID) {
		t.Helper()
		resp := h.do(t, http.MethodGet, "/api/v1/discrepancies"+query, tok, nil)
		if resp.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			t.Fatalf("GET %s status = %d, want 200; body = %s", query, resp.StatusCode, raw)
		}
		page := decodeJSON[pagination.Result[discInboxItemJSON]](t, resp)
		gotIDs := make([]uuid.UUID, len(page.Items))
		for i, item := range page.Items {
			gotIDs[i] = item.ID
		}
		if !slices.Equal(gotIDs, wantIDs) {
			t.Fatalf("GET %s IDs = %v, want %v", query, gotIDs, wantIDs)
		}
	}

	// Default inbox: status=open, sorted oldest first (detected_at ASC).
	assertIDs("", []uuid.UUID{dOverdue.ID, dToday.ID, dUpcoming.ID})

	// Explicit sort options.
	assertIDs("?status=open&sort=oldest", []uuid.UUID{dOverdue.ID, dToday.ID, dUpcoming.ID})
	assertIDs("?status=open&sort=newest", []uuid.UUID{dUpcoming.ID, dToday.ID, dOverdue.ID})
	assertIDs("?status=open&sort=due_asc", []uuid.UUID{dOverdue.ID, dToday.ID, dUpcoming.ID})
	assertIDs("?status=open&sort=difference_desc", []uuid.UUID{dUpcoming.ID, dOverdue.ID, dToday.ID})
	assertIDs("?status=all&sort=oldest", []uuid.UUID{dOverdue.ID, dToday.ID, dUpcoming.ID, dResolved.ID})

	// Invalid sort returns 400.
	badSort := h.do(t, http.MethodGet, "/api/v1/discrepancies?sort=random", tok, nil)
	_ = badSort.Body.Close()
	if badSort.StatusCode != http.StatusBadRequest {
		t.Fatalf("GET ?sort=random status = %d, want 400", badSort.StatusCode)
	}

	// Due presets.
	assertIDs("?due=overdue", []uuid.UUID{dOverdue.ID})
	assertIDs("?due=due_today", []uuid.UUID{dToday.ID})
	assertIDs("?due=upcoming", []uuid.UUID{dUpcoming.ID})
	assertIDs("?due=all", []uuid.UUID{dOverdue.ID, dToday.ID, dUpcoming.ID})
	assertIDs("?due="+yesterday.Format("2006-01-02"), []uuid.UUID{dOverdue.ID})

	// Invalid due returns 400.
	badDue := h.do(t, http.MethodGet, "/api/v1/discrepancies?due=next_century", tok, nil)
	_ = badDue.Body.Close()
	if badDue.StatusCode != http.StatusBadRequest {
		t.Fatalf("GET ?due=next_century status = %d, want 400", badDue.StatusCode)
	}

	// Server search (q) matches assignee, Arabic/Persian normalized unit/note, kind, source record ID.
	assertIDs("?q=user-ali", []uuid.UUID{dOverdue.ID})
	assertIDs("?q="+srcOverdue.String(), []uuid.UUID{dOverdue.ID})
	assertIDs("?q=كيلوگرم", []uuid.UUID{dToday.ID}) // Arabic kaf/yeh matches Persian کیلوگرم via search_norm
	assertIDs("?status=all&q=يگانه", []uuid.UUID{dResolved.ID})
}

func TestDiscrepancyHistoryAndDetailEdits(t *testing.T) {
	h := newDiscrepancyHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	siteA, err := h.structureStore.DefaultSite(ctx)
	if err != nil {
		t.Fatal(err)
	}
	siteB, err := h.structureStore.CreateSite(ctx, structure.CreateSiteInput{
		Name: "Branch B",
		Type: structure.SiteBranch,
	})
	if err != nil {
		t.Fatal(err)
	}

	h.grantRole(t, testutil.OrgID, "mgr-a", "mgr_a",
		&identity.AssignmentScope{Type: string(identity.ScopeSite), ID: siteA.ID.String()},
		identity.PermDiscrepanciesRead,
		identity.PermDiscrepanciesResolve,
	)
	h.grantRole(t, testutil.OrgID, "mgr-b", "mgr_b",
		&identity.AssignmentScope{Type: string(identity.ScopeSite), ID: siteB.ID.String()},
		identity.PermDiscrepanciesRead,
		identity.PermDiscrepanciesResolve,
	)
	tokA := h.token(t, testutil.OrgID, "mgr-a")
	tokB := h.token(t, testutil.OrgID, "mgr-b")

	initialDue := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	initialAssignee := "staff-1"
	disc, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:          &siteA.ID,
		Kind:            discrepancies.KindCashOverShort,
		SourceRefs:      []refs.Ref{{Module: "sales", Type: "day_close", ID: uuid.New(), Version: 1}},
		Expected:        "1000",
		Actual:          "900",
		Unit:            "IRR",
		AssigneeSubject: &initialAssignee,
		DueOn:           &initialDue,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Edit both assignee_subject and due_on via PATCH /discrepancies/:id.
	patchResp := h.do(t, http.MethodPatch, "/api/v1/discrepancies/"+disc.ID.String(), tokA, map[string]any{
		"assignee_subject": "staff-2",
		"due_on":           "2026-12-20",
	})
	if patchResp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(patchResp.Body)
		_ = patchResp.Body.Close()
		t.Fatalf("PATCH /discrepancies/:id status = %d, want 200; body = %s", patchResp.StatusCode, raw)
	}
	patched := decodeJSON[discInboxItemJSON](t, patchResp)
	if patched.AssigneeSubject == nil || *patched.AssigneeSubject != "staff-2" {
		t.Fatalf("patched assignee_subject = %v, want staff-2", patched.AssigneeSubject)
	}
	if patched.DueOn == nil || *patched.DueOn != "2026-12-20" {
		t.Fatalf("patched due_on = %v, want 2026-12-20", patched.DueOn)
	}

	// Also allow due_on via POST /discrepancies/:id/reassign and clearing via PATCH null.
	reassignResp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/discrepancies/%s/reassign", disc.ID), tokA, map[string]any{
		"assigned_role": "accountant",
		"due_on":        "2026-12-25",
	})
	if reassignResp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(reassignResp.Body)
		_ = reassignResp.Body.Close()
		t.Fatalf("POST /reassign with due_on status = %d, want 200; body = %s", reassignResp.StatusCode, raw)
	}
	reassigned := decodeJSON[discInboxItemJSON](t, reassignResp)
	if reassigned.AssignedRole != "accountant" || reassigned.AssigneeSubject != nil {
		t.Fatalf("reassigned role/assignee = (%s, %v), want (accountant, nil)", reassigned.AssignedRole, reassigned.AssigneeSubject)
	}
	if reassigned.DueOn == nil || *reassigned.DueOn != "2026-12-25" {
		t.Fatalf("reassigned due_on = %v, want 2026-12-25", reassigned.DueOn)
	}

	// Clear due_on via PATCH null.
	clearResp := h.do(t, http.MethodPatch, "/api/v1/discrepancies/"+disc.ID.String(), tokA, map[string]any{
		"due_on": nil,
	})
	if clearResp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(clearResp.Body)
		_ = clearResp.Body.Close()
		t.Fatalf("PATCH clear due_on status = %d, want 200; body = %s", clearResp.StatusCode, raw)
	}
	cleared := decodeJSON[discInboxItemJSON](t, clearResp)
	if cleared.DueOn != nil {
		t.Fatalf("cleared due_on = %v, want nil", *cleared.DueOn)
	}

	// Resolve discrepancy.
	resolveResp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/discrepancies/%s/resolve", disc.ID), tokA, map[string]any{
		"resolution_kind": "explained",
		"resolution_note": "matched late slip",
	})
	if resolveResp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resolveResp.Body)
		_ = resolveResp.Body.Close()
		t.Fatalf("resolve status = %d, want 200; body = %s", resolveResp.StatusCode, raw)
	}
	_ = resolveResp.Body.Close()

	// Closed discrepancy rejects PATCH with 409 discrepancy_already_closed.
	closedPatch := h.do(t, http.MethodPatch, "/api/v1/discrepancies/"+disc.ID.String(), tokA, map[string]any{
		"due_on": "2026-12-30",
	})
	if closedPatch.StatusCode != http.StatusConflict {
		raw, _ := io.ReadAll(closedPatch.Body)
		_ = closedPatch.Body.Close()
		t.Fatalf("PATCH closed status = %d, want 409; body = %s", closedPatch.StatusCode, raw)
	}
	errEnv := decodeJSON[middleware.ErrorResponse](t, closedPatch)
	if errEnv.Error != string(apierr.DiscrepancyAlreadyClosed) {
		t.Fatalf("PATCH closed error = %q, want %q", errEnv.Error, apierr.DiscrepancyAlreadyClosed)
	}

	// Site B manager cannot read site A history (403).
	forbiddenHist := h.do(t, http.MethodGet, fmt.Sprintf("/api/v1/discrepancies/%s/history", disc.ID), tokB, nil)
	_ = forbiddenHist.Body.Close()
	if forbiddenHist.StatusCode != http.StatusForbidden {
		t.Fatalf("siteB GET /history status = %d, want 403", forbiddenHist.StatusCode)
	}

	// GET /discrepancies/:id/history returns opened, reassigned, due_on_changed, reassigned, due_on_changed, due_on_changed, resolved.
	histResp := h.do(t, http.MethodGet, fmt.Sprintf("/api/v1/discrepancies/%s/history", disc.ID), tokA, nil)
	if histResp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(histResp.Body)
		_ = histResp.Body.Close()
		t.Fatalf("GET /history status = %d, want 200; body = %s", histResp.StatusCode, raw)
	}
	hist := decodeJSON[discHistoryPageJSON](t, histResp)
	if len(hist.Items) != 7 {
		t.Fatalf("history len = %d, want 7; items = %+v", len(hist.Items), hist.Items)
	}
	wantKinds := []string{
		"opened",
		"reassigned",
		"due_on_changed",
		"reassigned",
		"due_on_changed",
		"due_on_changed",
		"resolved",
	}
	for i, want := range wantKinds {
		if hist.Items[i].EventKind != want {
			t.Fatalf("history[%d].event_kind = %q, want %q", i, hist.Items[i].EventKind, want)
		}
		if hist.Items[i].CreatedAt.IsZero() {
			t.Fatalf("history[%d].created_at is zero", i)
		}
	}
	if hist.Items[1].ActorSubject == nil || *hist.Items[1].ActorSubject != "mgr-a" {
		t.Fatalf("history[1] actor = %v, want mgr-a", hist.Items[1].ActorSubject)
	}
	if hist.Items[1].PreviousAssigneeSubject == nil || *hist.Items[1].PreviousAssigneeSubject != "staff-1" ||
		hist.Items[1].NewAssigneeSubject == nil || *hist.Items[1].NewAssigneeSubject != "staff-2" {
		t.Fatalf("history[1] assignee diff = %+v", hist.Items[1])
	}
	if hist.Items[2].PreviousDueOn == nil || *hist.Items[2].PreviousDueOn != "2026-12-10" ||
		hist.Items[2].NewDueOn == nil || *hist.Items[2].NewDueOn != "2026-12-20" {
		t.Fatalf("history[2] due_on diff = %+v", hist.Items[2])
	}
	if hist.Items[6].ResolutionKind == nil || *hist.Items[6].ResolutionKind != "explained" {
		t.Fatalf("history[6] resolution_kind = %v, want explained", hist.Items[6].ResolutionKind)
	}

	// Verify DB-level append-only trigger and RLS on discrepancies.discrepancy_history.
	txA, err := database.BeginTx(ctx, h.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := txA.ExecContext(ctx, `UPDATE discrepancies.discrepancy_history SET note = 'tampered' WHERE discrepancy_id = $1`, disc.ID); err == nil {
		_ = txA.Rollback()
		t.Fatal("UPDATE on discrepancies.discrepancy_history succeeded, want append-only trigger error")
	}
	_ = txA.Rollback()

	txADel, err := database.BeginTx(ctx, h.db, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := txADel.ExecContext(ctx, `DELETE FROM discrepancies.discrepancy_history WHERE discrepancy_id = $1`, disc.ID); err == nil {
		_ = txADel.Rollback()
		t.Fatal("DELETE on discrepancies.discrepancy_history succeeded, want append-only trigger error")
	}
	_ = txADel.Rollback()

	// Verify CloseBySource logs auto_closed history entry.
	autoSrc := refs.Ref{Module: "sales", Type: "day_close", ID: uuid.New(), Version: 1}
	autoDisc, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:     &siteA.ID,
		Kind:       discrepancies.KindCashOverShort,
		SourceRefs: []refs.Ref{autoSrc},
		Expected:   "100",
		Actual:     "90",
		Unit:       "IRR",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.store.CloseBySource(ctx, autoSrc, refs.Ref{Module: "sales", Type: "day_close", ID: autoSrc.ID, Version: 2}, "mgr-a", "reopened"); err != nil {
		t.Fatal(err)
	}
	autoHistResp := h.do(t, http.MethodGet, fmt.Sprintf("/api/v1/discrepancies/%s/history", autoDisc.ID), tokA, nil)
	if autoHistResp.StatusCode != http.StatusOK {
		_ = autoHistResp.Body.Close()
		t.Fatalf("auto_closed GET /history status = %d, want 200", autoHistResp.StatusCode)
	}
	autoHist := decodeJSON[discHistoryPageJSON](t, autoHistResp)
	if len(autoHist.Items) != 2 || autoHist.Items[0].EventKind != "opened" || autoHist.Items[1].EventKind != "auto_closed" {
		t.Fatalf("auto_closed history = %+v, want [opened, auto_closed]", autoHist.Items)
	}

	// Cross-org ListHistory must return ErrNotFound.
	orgB := uuid.New()
	ctxB := tenancy.WithOrg(context.Background(), orgB)
	if _, err := h.store.ListHistory(ctxB, disc.ID); err == nil {
		t.Fatal("cross-org ListHistory succeeded, want ErrNotFound")
	}
}

func TestDiscrepancyResolutionKindValidationAndNotes(t *testing.T) {
	h := newDiscrepancyHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	h.grantRole(t, testutil.OrgID, "res-mgr", "res_mgr", nil,
		identity.PermDiscrepanciesRead,
		identity.PermDiscrepanciesResolve,
	)
	tok := h.token(t, testutil.OrgID, "res-mgr")
	site, err := h.structureStore.DefaultSite(ctx)
	if err != nil {
		t.Fatal(err)
	}

	openOne := func() discrepancies.Discrepancy {
		t.Helper()
		d, err := h.store.Open(ctx, discrepancies.OpenInput{
			SiteID:     &site.ID,
			Kind:       discrepancies.KindQuantityShort,
			SourceRefs: []refs.Ref{{Module: "inventory", Type: "receive_batch", ID: uuid.New(), Version: 0}},
			Expected:   "10",
			Actual:     "9",
			Unit:       "kg",
		})
		if err != nil {
			t.Fatal(err)
		}
		return d
	}

	// Invalid resolution_kind rejected with 400.
	d1 := openOne()
	for _, badKind := range []string{"accept_loss", "credit_note", "auto_closed"} {
		resp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/discrepancies/%s/resolve", d1.ID), tok, map[string]any{
			"resolution_kind": badKind,
			"resolution_note": "some note",
		})
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("resolve with invalid kind %q status = %d, want 400", badKind, resp.StatusCode)
		}
	}

	// written_off and dismissed require non-empty resolution_note.
	for _, needNoteKind := range []string{"written_off", "dismissed"} {
		for _, emptyNote := range []any{nil, "", "   "} {
			body := map[string]any{"resolution_kind": needNoteKind}
			if emptyNote != nil {
				body["resolution_note"] = emptyNote
			}
			resp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/discrepancies/%s/resolve", d1.ID), tok, body)
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("resolve(%q, note=%v) status = %d, want 400", needNoteKind, emptyNote, resp.StatusCode)
			}
		}
	}

	// explained on a quantity or price variance is accepting it, so it needs a note (issue 622).
	{
		d := openOne()
		resp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/discrepancies/%s/resolve", d.ID), tok, map[string]any{
			"resolution_kind": "explained",
		})
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("resolve(explained variance, no note) status = %d, want 400", resp.StatusCode)
		}
	}

	// corrected succeeds without a note; explained succeeds with one.
	for _, kind := range []string{"corrected", "explained"} {
		d := openOne()
		body := map[string]any{"resolution_kind": kind}
		if kind == "explained" {
			body["resolution_note"] = "accepted shortage"
		}
		resp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/discrepancies/%s/resolve", d.ID), tok, body)
		if resp.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			t.Fatalf("resolve(%q) status = %d, want 200; body = %s", kind, resp.StatusCode, raw)
		}
		got := decodeJSON[discInboxItemJSON](t, resp)
		if got.Status != "resolved" || got.ResolutionKind == nil || *got.ResolutionKind != kind {
			t.Fatalf("resolve(%q) = %+v", kind, got)
		}
	}

	// written_off with note -> resolved / written_off.
	dWO := openOne()
	woResp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/discrepancies/%s/resolve", dWO.ID), tok, map[string]any{
		"resolution_kind": "written_off",
		"resolution_note": "spoilage confirmed",
	})
	if woResp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(woResp.Body)
		_ = woResp.Body.Close()
		t.Fatalf("resolve(written_off) status = %d, want 200; body = %s", woResp.StatusCode, raw)
	}
	woGot := decodeJSON[discInboxItemJSON](t, woResp)
	if woGot.Status != "resolved" || woGot.ResolutionKind == nil || *woGot.ResolutionKind != "written_off" {
		t.Fatalf("resolve(written_off) = %+v", woGot)
	}

	// resolve with resolution_kind=dismissed + note -> dismissed / dismissed.
	dDis := openOne()
	disResp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/discrepancies/%s/resolve", dDis.ID), tok, map[string]any{
		"resolution_kind": "dismissed",
		"resolution_note": "false positive",
	})
	if disResp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(disResp.Body)
		_ = disResp.Body.Close()
		t.Fatalf("resolve(dismissed) status = %d, want 200; body = %s", disResp.StatusCode, raw)
	}
	disGot := decodeJSON[discInboxItemJSON](t, disResp)
	if disGot.Status != "dismissed" || disGot.ResolutionKind == nil || *disGot.ResolutionKind != "dismissed" {
		t.Fatalf("resolve(dismissed) = %+v", disGot)
	}
}

func TestDiscrepancyAllowedActionsAndReadOnlyRoles(t *testing.T) {
	h := newDiscrepancyHarness(t)
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	siteA, err := h.structureStore.DefaultSite(ctx)
	if err != nil {
		t.Fatal(err)
	}
	siteB, err := h.structureStore.CreateSite(ctx, structure.CreateSiteInput{
		Name: "Branch B",
		Type: structure.SiteBranch,
	})
	if err != nil {
		t.Fatal(err)
	}

	assignSystem := func(subject string, roleKey string, scopeID string) string {
		if err := h.access.TouchSubject(ctx, subject); err != nil {
			t.Fatal(err)
		}
		var scopeType string
		if scopeID != "" {
			scopeType = string(identity.ScopeSite)
		}
		if _, err := h.access.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
			Subject:      subject,
			Role:         roleKey,
			ScopeType:    scopeType,
			ScopeID:      scopeID,
			ActorSubject: "test-setup",
		}); err != nil {
			t.Fatal(err)
		}
		return h.token(t, testutil.OrgID, subject)
	}

	acctTok := assignSystem("m2-accountant", string(identity.RoleAccountant), "")
	supATok := assignSystem("m2-supervisor-a", string(identity.RoleSupervisor), siteA.ID.String())
	siteMgrATok := assignSystem("m2-site-mgr-a", string(identity.RoleSiteManager), siteA.ID.String())

	discA, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:     &siteA.ID,
		Kind:       discrepancies.KindCashOverShort,
		SourceRefs: []refs.Ref{{Module: "sales", Type: "day_close", ID: uuid.New(), Version: 1}},
		Expected:   "1000",
		Actual:     "900",
		Unit:       "IRR",
	})
	if err != nil {
		t.Fatal(err)
	}
	discB, err := h.store.Open(ctx, discrepancies.OpenInput{
		SiteID:     &siteB.ID,
		Kind:       discrepancies.KindQuantityShort,
		SourceRefs: []refs.Ref{{Module: "inventory", Type: "receive_batch", ID: uuid.New(), Version: 0}},
		Expected:   "10",
		Actual:     "8",
		Unit:       "kg",
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1. Accountant & Supervisor see allowed_actions == [] and cannot PATCH/reassign/resolve/dismiss.
	for _, tc := range []struct {
		name string
		tok  string
		id   uuid.UUID
	}{
		{"accountant", acctTok, discB.ID},
		{"supervisor", supATok, discA.ID},
	} {
		getResp := h.do(t, http.MethodGet, "/api/v1/discrepancies/"+tc.id.String(), tc.tok, nil)
		if getResp.StatusCode != http.StatusOK {
			_ = getResp.Body.Close()
			t.Fatalf("%s GET status = %d, want 200", tc.name, getResp.StatusCode)
		}
		got := decodeJSON[discInboxItemJSON](t, getResp)
		if got.AllowedActions == nil || len(got.AllowedActions) != 0 {
			t.Fatalf("%s allowed_actions = %#v, want empty non-nil slice", tc.name, got.AllowedActions)
		}

		histResp := h.do(t, http.MethodGet, fmt.Sprintf("/api/v1/discrepancies/%s/history", tc.id), tc.tok, nil)
		_ = histResp.Body.Close()
		if histResp.StatusCode != http.StatusOK {
			t.Fatalf("%s GET /history status = %d, want 200", tc.name, histResp.StatusCode)
		}

		for _, call := range []struct {
			method string
			path   string
			body   map[string]any
		}{
			{http.MethodPatch, "/api/v1/discrepancies/" + tc.id.String(), map[string]any{"due_on": "2026-12-20"}},
			{http.MethodPost, fmt.Sprintf("/api/v1/discrepancies/%s/reassign", tc.id), map[string]any{"assignee_subject": "someone"}},
			{http.MethodPost, fmt.Sprintf("/api/v1/discrepancies/%s/resolve", tc.id), map[string]any{"resolution_kind": "explained"}},
			{http.MethodPost, fmt.Sprintf("/api/v1/discrepancies/%s/dismiss", tc.id), map[string]any{"reason": "nope"}},
		} {
			resp := h.do(t, call.method, call.path, tc.tok, call.body)
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusForbidden {
				t.Fatalf("%s %s %s status = %d, want 403", tc.name, call.method, call.path, resp.StatusCode)
			}
		}
	}

	// 2. Site manager sees allowed_actions on open siteA discrepancy, and [] after resolve.
	listResp := h.do(t, http.MethodGet, "/api/v1/discrepancies", siteMgrATok, nil)
	if listResp.StatusCode != http.StatusOK {
		_ = listResp.Body.Close()
		t.Fatalf("site_manager list status = %d, want 200", listResp.StatusCode)
	}
	page := decodeJSON[pagination.Result[discInboxItemJSON]](t, listResp)
	if len(page.Items) != 1 || page.Items[0].ID != discA.ID {
		t.Fatalf("site_manager list = %+v, want [discA]", page.Items)
	}
	wantOpenActions := []string{"resolve", "dismiss", "reassign", "reschedule"}
	if !slices.Equal(page.Items[0].AllowedActions, wantOpenActions) {
		t.Fatalf("site_manager open allowed_actions = %v, want %v", page.Items[0].AllowedActions, wantOpenActions)
	}

	resResp := h.do(t, http.MethodPost, fmt.Sprintf("/api/v1/discrepancies/%s/resolve", discA.ID), siteMgrATok, map[string]any{
		"resolution_kind": "corrected",
	})
	if resResp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resResp.Body)
		_ = resResp.Body.Close()
		t.Fatalf("site_manager resolve status = %d, body = %s", resResp.StatusCode, raw)
	}
	resolved := decodeJSON[discInboxItemJSON](t, resResp)
	if resolved.AllowedActions == nil || len(resolved.AllowedActions) != 0 {
		t.Fatalf("site_manager resolved allowed_actions = %#v, want empty non-nil slice", resolved.AllowedActions)
	}
}
