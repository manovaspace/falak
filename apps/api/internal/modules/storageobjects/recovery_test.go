package storageobjects

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func TestLookupOperationValidation(t *testing.T) {
	service := New(nil, nil, nil)
	if _, err := service.LookupOperation(context.Background(), "operation"); !errors.Is(err, tenancy.ErrOrgRequired) {
		t.Fatalf("missing organization = %v", err)
	}
	ctx := tenancy.WithOrg(context.Background(), uuid.New())
	for _, operationID := range []string{"", " \t", strings.Repeat("x", 201), "invalid\x00operation", "invalid\xffoperation"} {
		if _, err := service.LookupOperation(ctx, operationID); !errors.Is(err, ErrInvalid) {
			t.Fatalf("invalid operation ID %q = %v", operationID, err)
		}
	}
}

func TestLookupOperationIsolationAndNotFound(t *testing.T) {
	ctx, service, _ := environment(t, nil)
	ticket := reserve(t, ctx, service, strings.Repeat("x", 200))
	found, err := service.LookupOperation(ctx, ticket.Upload.OperationID)
	if err != nil || found.Ticket.ID != ticket.ID || found.Ticket.Upload != ticket.Upload || found.Ticket.State != "reserved" {
		t.Fatalf("operation lookup = %+v, %v", found, err)
	}
	if found.Ticket.Created {
		t.Fatal("operation lookup grants abandonment ownership")
	}
	if _, err := service.LookupOperation(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing operation = %v", err)
	}
	otherCtx := tenancy.WithOrg(ctx, uuid.New())
	if _, err := service.LookupOperation(otherCtx, ticket.Upload.OperationID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-tenant operation lookup = %v", err)
	}
}

func ageObject(t *testing.T, ctx context.Context, s *Service, ticket Ticket) {
	t.Helper()
	_, err := s.db.ExecContext(ctx, `UPDATE storageobjects.objects SET updated_at = now() - interval '2 hours' WHERE org_id = $1 AND id = $2`, ticket.OrgID, ticket.ID)
	if err != nil {
		t.Fatal(err)
	}
}

func TestRecoveryFencesReservationAndUploadedObjects(t *testing.T) {
	ctx, s, objects := environment(t, nil)
	reserved := reserve(t, ctx, s, "reserved")
	if changed, err := s.Recover(ctx, reserved, time.Hour); changed || err != nil {
		t.Fatalf("fresh reservation = %t, %v", changed, err)
	}
	ageObject(t, ctx, s, reserved)
	if changed, err := s.Recover(ctx, reserved, time.Hour); !changed || err != nil {
		t.Fatalf("stale reservation = %t, %v", changed, err)
	}
	if err := s.Upload(ctx, reserved, strings.NewReader("data")); !errors.Is(err, ErrState) {
		t.Fatalf("late reserved upload = %v", err)
	}
	if objects.puts != 0 {
		t.Fatal("canceled reservation reached provider")
	}
	counts(t, ctx, s, 0, 0)

	uploaded := reserve(t, ctx, s, "uploaded")
	upload(t, ctx, s, uploaded)
	ageObject(t, ctx, s, uploaded)
	if changed, err := s.Recover(ctx, uploaded, time.Hour); !changed || err != nil {
		t.Fatalf("stale uploaded object = %t, %v", changed, err)
	}
	err := s.transaction(ctx, func(tx *sql.Tx, _ *sqlcgen.Queries) error {
		return s.RetainTx(ctx, tx, uploaded, Reference{uploaded.Upload.SourceModule, uploaded.Upload.ResourceType, uploaded.Upload.ResourceID})
	})
	if !errors.Is(err, ErrState) {
		t.Fatalf("late retain = %v", err)
	}
	counts(t, ctx, s, 4, 0)
	if n, err := s.ProcessDeletes(ctx, 1); n != 1 || err != nil {
		t.Fatalf("recover cleanup = %d, %v", n, err)
	}
	counts(t, ctx, s, 0, 0)
}

func TestRecoveryPreservesCommittedRetention(t *testing.T) {
	ctx, s, _ := environment(t, nil)
	ticket := reserve(t, ctx, s, "retained")
	upload(t, ctx, s, ticket)
	retain(t, ctx, s, ticket)
	ageObject(t, ctx, s, ticket)
	if changed, err := s.Recover(ctx, ticket, time.Hour); changed || err != nil {
		t.Fatalf("retained recovery = %t, %v", changed, err)
	}
	counts(t, ctx, s, 4, 4)
	s.db.SetMaxOpenConns(1)
	if err := s.transaction(ctx, func(tx *sql.Tx, _ *sqlcgen.Queries) error {
		ready, err := InitializedUsage(ctx, tx, ticket.OrgID)
		if err != nil || !ready {
			return errors.New("initialization lookup failed inside the owner transaction")
		}
		view, err := s.LookupTx(ctx, tx, ticket.ObjectKey)
		if err != nil {
			return err
		}
		if view.Ticket.ID != ticket.ID {
			return errors.New("transaction lookup returned another object")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	view, err := s.Lookup(ctx, ticket.ObjectKey)
	if err != nil || view.Ticket.State != "retained" || !view.Retained {
		t.Fatalf("lookup = %+v, %v", view, err)
	}
	rows, err := s.ListObjects(ctx, uuid.Nil, 1)
	if err != nil || len(rows) != 1 || rows[0].Ticket.ID != ticket.ID {
		t.Fatalf("list = %+v, %v", rows, err)
	}
	rows, err = s.ListObjects(ctx, ticket.ID, 1)
	if err != nil || len(rows) != 0 {
		t.Fatalf("next page = %+v, %v", rows, err)
	}
	other := tenancy.WithOrg(ctx, uuid.New())
	if _, err := s.Lookup(other, ticket.ObjectKey); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-tenant lookup = %v", err)
	}
	rows, err = s.ListObjects(other, uuid.Nil, 10)
	if err != nil || len(rows) != 0 {
		t.Fatalf("cross-tenant list = %+v, %v", rows, err)
	}
}
