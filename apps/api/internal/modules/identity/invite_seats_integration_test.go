package identity

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// seatLockTestDB widens the pool of the isolated test database. A seat section
// pins one connection and its inner calls take another, so the test pool of one
// connection would make them wait for each other.
func seatLockTestDB(t *testing.T, db interface{ SetMaxOpenConns(int) }) {
	t.Helper()
	db.SetMaxOpenConns(8)
}

// TestWithSeatLockExcludesAnotherSectionOfTheSameOrganization proves two sections of
// one organization never overlap.
func TestWithSeatLockExcludesAnotherSectionOfTheSameOrganization(t *testing.T) {
	db, _, org, _ := newInviteRoleFixture(t)
	seatLockTestDB(t, db)

	var mu sync.Mutex
	inside, most := 0, 0
	var wg sync.WaitGroup
	for range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Each store stands for one process: only the database lock excludes them.
			err := NewPostgresAccessStore(db).WithSeatLock(context.Background(), org, func(context.Context) error {
				mu.Lock()
				inside++
				most = max(most, inside)
				mu.Unlock()
				time.Sleep(40 * time.Millisecond)
				mu.Lock()
				inside--
				mu.Unlock()
				return nil
			})
			if err != nil {
				t.Errorf("WithSeatLock: %v", err)
			}
		}()
	}
	wg.Wait()
	if most != 1 {
		t.Fatalf("sections of one organization ran %d at a time, want 1", most)
	}
}

// TestWithSeatLockIsReleasedOnEveryPath proves the lock is free again after a
// normal return, an error, a panic in the section and a cancelled request.
func TestWithSeatLockIsReleasedOnEveryPath(t *testing.T) {
	db, store, org, _ := newInviteRoleFixture(t)
	seatLockTestDB(t, db)

	requireFree := func(t *testing.T, label string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := store.WithSeatLock(ctx, org, func(context.Context) error { return nil }); err != nil {
			t.Fatalf("%s: the seat lock is still held: %v", label, err)
		}
	}

	if err := store.WithSeatLock(context.Background(), org, func(context.Context) error { return nil }); err != nil {
		t.Fatalf("normal return: %v", err)
	}
	requireFree(t, "normal return")

	refusal := errors.New("refused")
	if err := store.WithSeatLock(context.Background(), org, func(context.Context) error { return refusal }); !errors.Is(err, refusal) {
		t.Fatalf("error return = %v, want the section error", err)
	}
	requireFree(t, "section error")

	func() {
		defer func() { _ = recover() }()
		_ = store.WithSeatLock(context.Background(), org, func(context.Context) error { panic("section panic") })
		t.Fatal("the panic did not reach the caller")
	}()
	requireFree(t, "section panic")

	cancelled, cancel := context.WithCancel(context.Background())
	err := store.WithSeatLock(cancelled, org, func(ctx context.Context) error {
		cancel()
		return ctx.Err()
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled section = %v, want context.Canceled", err)
	}
	requireFree(t, "cancelled request")
}

// TestWithSeatLockIsBusyWhileHeldElsewhere proves a waiter gives up when the lock is
// not free before its context ends.
func TestWithSeatLockIsBusyWhileHeldElsewhere(t *testing.T) {
	db, store, org, _ := newInviteRoleFixture(t)
	seatLockTestDB(t, db)

	entered := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		done <- store.WithSeatLock(context.Background(), org, func(context.Context) error {
			close(entered)
			<-release
			return nil
		})
	}()
	<-entered

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	// A second store stands for another process: only the database lock excludes it.
	if err := NewPostgresAccessStore(db).WithSeatLock(ctx, org, func(context.Context) error {
		t.Fatal("the section ran while another holds the lock")
		return nil
	}); !errors.Is(err, errSeatLockBusy) {
		t.Fatalf("waiter = %v, want errSeatLockBusy", err)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatalf("holder: %v", err)
	}
}

// TestSeatSectionDoesNotDeadlockTheRoleAssignmentLock proves a role grant made inside
// a seat section (on another connection, under the IAM lock) completes.
func TestSeatSectionDoesNotDeadlockTheRoleAssignmentLock(t *testing.T) {
	db, store, org, _ := newInviteRoleFixture(t)
	seatLockTestDB(t, db)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := store.WithSeatLock(ctx, org, func(sectionCtx context.Context) error {
		return store.GrantInviteRoles(sectionCtx, "section-sub", "", "staff")
	})
	if err != nil {
		t.Fatalf("grant inside the seat section: %v", err)
	}
}

// TestConcurrentAcceptsForTheLastSeatAdmitExactlyOne proves two accepts of invitations
// for the last free seat cannot both pass: one is admitted and granted, the other is
// refused with 403 workspace_full and never reaches the gateway.
func TestConcurrentAcceptsForTheLastSeatAdmitExactlyOne(t *testing.T) {
	db, _, org, _ := newInviteRoleFixture(t)
	seatLockTestDB(t, db)
	ctx := tenancy.WithOrg(context.Background(), org)

	entitlementStore := entitlements.NewPostgresStore(db)
	two := int64(2)
	if _, err := entitlementStore.UpsertPlan(context.Background(), entitlements.Plan{
		Key: "seat-two", NameFa: "دو صندلی", NameEn: "Two seats",
		Modules: []entitlements.Module{entitlements.ModuleInventory},
		Limits:  entitlements.Limits{Seats: &two}, Active: true,
	}); err != nil {
		t.Fatalf("upsert plan: %v", err)
	}
	if _, err := entitlementStore.SetSubscription(context.Background(), org, "seat-two", "active", "test", "seat limit test"); err != nil {
		t.Fatalf("set subscription: %v", err)
	}
	store := NewPostgresAccessStore(db).WithLimits(entitlementStore)
	if err := store.GrantInviteRoles(ctx, "holder-sub", "", "staff"); err != nil {
		t.Fatalf("holder grant: %v", err)
	}

	gateway, server := newMemberGateway(t)
	gateway.reply("POST "+invitePreviewPathTest, http.StatusOK, `{"org_id":"`+org.String()+`","org_slug":"fryto","role":"staff","expires_at":"2099-01-01T00:00:00Z"}`)
	gateway.reply("POST "+inviteAcceptPath, http.StatusOK, `{"invite":{"id":"inv-race","org_id":"`+org.String()+`","role":"admin","status":"accepted"}}`)
	app, key := inviteProxyAppWith(t, server.URL, false, func(h *InvitesHandler) {
		h.Store = store
		h.Provisioner = &inviteProvisioner{}
	})

	subjects := []string{"racer-a", "racer-b"}
	statuses := make([]int, len(subjects))
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i, subject := range subjects {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			request, _ := http.NewRequest(http.MethodPost, "/api/v1/invites/accept", bytes.NewBufferString(`{"token":"tok-race"}`))
			request.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
			request.Header.Set(fiber.HeaderAuthorization, "Bearer "+inviteSignedToken(t, key, subject))
			response, err := app.Test(request, fiber.TestConfig{Timeout: 10 * time.Second})
			if err != nil {
				t.Errorf("accept %s: %v", subject, err)
				return
			}
			_, _ = io.Copy(io.Discard, response.Body)
			_ = response.Body.Close()
			statuses[i] = response.StatusCode
		}()
	}
	close(start)
	wg.Wait()

	sort.Ints(statuses)
	if statuses[0] != http.StatusOK || statuses[1] != http.StatusForbidden {
		t.Fatalf("statuses = %v, want one 403 and one 200", statuses)
	}
	if got := countPath(gatewayPaths(gateway), "POST "+inviteAcceptPath); got != 1 {
		t.Fatalf("gateway accept calls = %d, want 1", got)
	}
	holding := 0
	for _, subject := range subjects {
		holds, err := store.SubjectHoldsSeat(context.Background(), org, subject)
		if err != nil {
			t.Fatal(err)
		}
		if holds {
			holding++
		}
	}
	if holding != 1 {
		t.Fatalf("racers holding a seat = %d, want 1", holding)
	}
	// The seats are full at two: the holder and the admitted racer.
	if err := store.AdmitSeat(context.Background(), org, 0); !errors.Is(err, planlimits.ErrLimitReached) {
		t.Fatalf("AdmitSeat after the race = %v, want a plan refusal", err)
	}
}

// TestGrantRefusedWhenTheSeatsAreFull proves a role grant to a subject without a
// role is refused at the plan limit and writes nothing, while a subject that already
// holds a role keeps its seat.
func TestGrantRefusedWhenTheSeatsAreFull(t *testing.T) {
	db, _, org, _ := newInviteRoleFixture(t)
	ctx := tenancy.WithOrg(context.Background(), org)

	entitlementStore := entitlements.NewPostgresStore(db)
	one := int64(1)
	if _, err := entitlementStore.UpsertPlan(context.Background(), entitlements.Plan{
		Key: "seat-one", NameFa: "یک صندلی", NameEn: "One seat",
		Modules: []entitlements.Module{entitlements.ModuleInventory},
		Limits:  entitlements.Limits{Seats: &one}, Active: true,
	}); err != nil {
		t.Fatalf("upsert plan: %v", err)
	}
	if _, err := entitlementStore.SetSubscription(context.Background(), org, "seat-one", "active", "test", "seat limit test"); err != nil {
		t.Fatalf("set subscription: %v", err)
	}
	store := NewPostgresAccessStore(db).WithLimits(entitlementStore)
	if err := store.GrantInviteRoles(ctx, "holder-sub", "", "staff"); err != nil {
		t.Fatalf("holder grant: %v", err)
	}

	err := store.GrantInviteRoles(ctx, "new-sub", "", "staff")
	var limit *planlimits.LimitError
	if !errors.As(err, &limit) {
		t.Fatalf("grant to a new subject = %v, want a *planlimits.LimitError", err)
	}
	if holds, _ := store.SubjectHoldsSeat(context.Background(), org, "new-sub"); holds {
		t.Fatal("the refused grant wrote a role assignment")
	}
	if err := store.GrantInviteRoles(ctx, "holder-sub", "", "admin"); err != nil {
		t.Fatalf("a holder's new role = %v, want nil (same seat)", err)
	}
}
