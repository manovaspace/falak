package migrations

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/pressly/goose/v3"
)

func TestResetOrgRowsAsNonSuperuserOwnerWithoutBypassRLS(t *testing.T) {
	configureGoose(t)
	db := testutil.OpenPostgresAsOwner(t, map[string]string{
		"falak.default_org_id": testutil.OrgID.String(),
	}, func(adminDB *sql.DB) error {
		return goose.UpTo(adminDB, ".", 57)
	})
	if err := goose.Up(db, "."); err != nil {
		t.Fatalf("migrate 58..latest as non-superuser owner: %v", err)
	}
	ctx := context.Background()

	var isSuper, bypassRLS bool
	if err := db.QueryRowContext(ctx, `
		SELECT rolsuper, rolbypassrls FROM pg_roles WHERE rolname = current_user`).Scan(&isSuper, &bypassRLS); err != nil {
		t.Fatalf("inspect owner role flags: %v", err)
	}
	if isSuper || bypassRLS {
		t.Fatalf("owner role flags = (rolsuper=%t, rolbypassrls=%t), want (false, false)", isSuper, bypassRLS)
	}

	orgA, orgB := uuid.New(), uuid.New()
	discA, discB := uuid.New(), uuid.New()
	historyA, historyB := uuid.New(), uuid.New()
	seedTx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		org     uuid.UUID
		disc    uuid.UUID
		history uuid.UUID
	}{
		{orgA, discA, historyA},
		{orgB, discB, historyB},
	} {
		if _, err := seedTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, row.org.String()); err != nil {
			_ = seedTx.Rollback()
			t.Fatal(err)
		}
		if _, err := seedTx.ExecContext(ctx, `
			INSERT INTO discrepancies.discrepancies(id, org_id, kind, expected, actual, difference, unit, assigned_role)
			VALUES ($1, $2, 'quantity_short', 10, 8, 2, 'کیلوگرم', 'site_manager')`,
			row.disc, row.org); err != nil {
			_ = seedTx.Rollback()
			t.Fatalf("seed discrepancy for %s: %v", row.org, err)
		}
		if _, err := seedTx.ExecContext(ctx, `
			INSERT INTO discrepancies.discrepancy_history(id, org_id, discrepancy_id, event_kind, actor_subject)
			VALUES ($1, $2, $3, 'opened', 'owner-test')`,
			row.history, row.org, row.disc); err != nil {
			_ = seedTx.Rollback()
			t.Fatalf("seed discrepancy history for %s: %v", row.org, err)
		}
	}
	if err := seedTx.Commit(); err != nil {
		t.Fatal(err)
	}

	resetTables := `ARRAY['discrepancies.discrepancy_history','discrepancies.discrepancies']::text[]`
	resetTx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := resetTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgA.String()); err != nil {
		_ = resetTx.Rollback()
		t.Fatal(err)
	}
	var beforeA int
	if err := resetTx.QueryRowContext(ctx, `SELECT count(*) FROM discrepancies.discrepancies`).Scan(&beforeA); err != nil {
		_ = resetTx.Rollback()
		t.Fatal(err)
	}
	if beforeA != 1 {
		_ = resetTx.Rollback()
		t.Fatalf("visible org A discrepancies before reset = %d, want 1", beforeA)
	}
	if _, err := resetTx.ExecContext(ctx, `SELECT public.reset_org_rows($1, `+resetTables+`)`, orgA); err != nil {
		_ = resetTx.Rollback()
		t.Fatalf("reset_org_rows as non-superuser owner: %v", err)
	}
	var afterHistory, afterDisc int
	if err := resetTx.QueryRowContext(ctx, `SELECT count(*) FROM discrepancies.discrepancy_history`).Scan(&afterHistory); err != nil {
		_ = resetTx.Rollback()
		t.Fatal(err)
	}
	if err := resetTx.QueryRowContext(ctx, `SELECT count(*) FROM discrepancies.discrepancies`).Scan(&afterDisc); err != nil {
		_ = resetTx.Rollback()
		t.Fatal(err)
	}
	if afterHistory != 0 || afterDisc != 0 {
		_ = resetTx.Rollback()
		t.Fatalf("org A rows after reset = (history=%d, discrepancies=%d), want 0", afterHistory, afterDisc)
	}
	if err := resetTx.Commit(); err != nil {
		t.Fatal(err)
	}

	for _, check := range []struct {
		org  uuid.UUID
		want int
	}{{orgA, 0}, {orgB, 1}} {
		readTx, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := readTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, check.org.String()); err != nil {
			_ = readTx.Rollback()
			t.Fatal(err)
		}
		var count int
		if err := readTx.QueryRowContext(ctx, `SELECT count(*) FROM discrepancies.discrepancies`).Scan(&count); err != nil {
			_ = readTx.Rollback()
			t.Fatal(err)
		}
		_ = readTx.Rollback()
		if count != check.want {
			t.Errorf("discrepancies for %s = %d, want %d", check.org, count, check.want)
		}
	}

	var triggerEnabled string
	if err := db.QueryRowContext(ctx, `
		SELECT tgenabled FROM pg_trigger
		WHERE tgrelid = 'discrepancies.discrepancy_history'::regclass
		  AND tgname = 'discrepancy_history_append_only'`).Scan(&triggerEnabled); err != nil {
		t.Fatalf("read append-only trigger state: %v", err)
	}
	if triggerEnabled != "O" {
		t.Fatalf("discrepancy_history_append_only tgenabled = %q, want O", triggerEnabled)
	}
	refuseTx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := refuseTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgB.String()); err != nil {
		_ = refuseTx.Rollback()
		t.Fatal(err)
	}
	_, deleteErr := refuseTx.ExecContext(ctx, `DELETE FROM discrepancies.discrepancy_history`)
	_ = refuseTx.Rollback()
	if deleteErr == nil || !strings.Contains(deleteErr.Error(), "append-only") {
		t.Fatalf("direct delete after reset error = %v, want append-only trigger refusal", deleteErr)
	}

	rollbackTx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rollbackTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgB.String()); err != nil {
		_ = rollbackTx.Rollback()
		t.Fatal(err)
	}
	if _, err := rollbackTx.ExecContext(ctx, `SELECT public.reset_org_rows($1, `+resetTables+`)`, orgB); err != nil {
		_ = rollbackTx.Rollback()
		t.Fatalf("reset org B inside rollback transaction: %v", err)
	}
	if err := rollbackTx.Rollback(); err != nil {
		t.Fatal(err)
	}
	verifyTx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = verifyTx.Rollback() }()
	if _, err := verifyTx.ExecContext(ctx, `SELECT set_config('app.org_id', $1, true)`, orgB.String()); err != nil {
		t.Fatal(err)
	}
	var preservedDisc, preservedHistory int
	if err := verifyTx.QueryRowContext(ctx, `SELECT count(*) FROM discrepancies.discrepancies`).Scan(&preservedDisc); err != nil {
		t.Fatal(err)
	}
	if err := verifyTx.QueryRowContext(ctx, `SELECT count(*) FROM discrepancies.discrepancy_history`).Scan(&preservedHistory); err != nil {
		t.Fatal(err)
	}
	if preservedDisc != 1 || preservedHistory != 1 {
		t.Fatalf("org B after rollback = (discrepancies=%d, history=%d), want (1, 1)", preservedDisc, preservedHistory)
	}
	if err := verifyTx.QueryRowContext(ctx, `
		SELECT tgenabled FROM pg_trigger
		WHERE tgrelid = 'discrepancies.discrepancy_history'::regclass
		  AND tgname = 'discrepancy_history_append_only'`).Scan(&triggerEnabled); err != nil {
		t.Fatal(err)
	}
	if triggerEnabled != "O" {
		t.Fatalf("trigger after rollback tgenabled = %q, want O", triggerEnabled)
	}
}
