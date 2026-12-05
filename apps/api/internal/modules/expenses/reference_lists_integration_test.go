package expenses

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestReferenceListsAreScopedToOrganization proves that accounts and
// providers are invisible and immutable across organizations at the store
// boundary, and that partial updates keep the fields they do not name.
func TestReferenceListsAreScopedToOrganization(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	store := NewPostgresStore(db, nil)

	ctxA := tenancy.WithOrg(context.Background(), testutil.OrgID)
	ctxB := tenancy.WithOrg(context.Background(), uuid.New())
	ref := "6037-1234"
	accountA, err := store.InsertAccount(ctxA, AccountInput{HolderName: "Ali Rezaei", BankName: "Mellat", AccountRef: &ref})
	if err != nil {
		t.Fatalf("insert organization A account: %v", err)
	}
	accountB, err := store.InsertAccount(ctxB, AccountInput{HolderName: "Sara Ahmadi", BankName: "Saman"})
	if err != nil {
		t.Fatalf("insert organization B account: %v", err)
	}
	providerA, err := store.InsertProvider(ctxA, ProviderInput{Name: "Warehouse A"})
	if err != nil {
		t.Fatalf("insert organization A provider: %v", err)
	}
	providerB, err := store.InsertProvider(ctxB, ProviderInput{Name: "Warehouse B"})
	if err != nil {
		t.Fatalf("insert organization B provider: %v", err)
	}

	accounts, err := store.Accounts(ctxA, ReferenceListFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(accounts) != 1 || accounts[0].ID != accountA.ID {
		t.Fatalf("organization A accounts = %+v, want only its own row", accounts)
	}
	providers, err := store.Providers(ctxA, ReferenceListFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(providers) != 1 || providers[0].ID != providerA.ID {
		t.Fatalf("organization A providers = %+v, want only its own row", providers)
	}

	if _, err := store.Account(ctxA, uuid.MustParse(accountB.ID)); !errors.Is(err, ErrAccountNotFound) {
		t.Fatalf("read organization B account as A: err = %v, want ErrAccountNotFound", err)
	}
	if _, err := store.UpdateAccount(ctxA, uuid.MustParse(accountB.ID), AccountPatch{IsActive: boolPointer(false)}); !errors.Is(err, ErrAccountNotFound) {
		t.Fatalf("update organization B account as A: err = %v, want ErrAccountNotFound", err)
	}
	if _, err := store.UpdateProvider(ctxA, uuid.MustParse(providerB.ID), ProviderPatch{Name: stringPointer("hijacked")}); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("update organization B provider as A: err = %v, want ErrProviderNotFound", err)
	}
	stillB, err := store.Account(ctxB, uuid.MustParse(accountB.ID))
	if err != nil || !stillB.IsActive || stillB.HolderName != "Sara Ahmadi" {
		t.Fatalf("organization B account after cross-tenant update = %+v, err = %v", stillB, err)
	}

	// Deactivating hides the row from the default list and shows it with include_inactive.
	deactivated, err := store.UpdateAccount(ctxA, uuid.MustParse(accountA.ID), AccountPatch{IsActive: boolPointer(false)})
	if err != nil {
		t.Fatal(err)
	}
	if deactivated.IsActive || deactivated.HolderName != "Ali Rezaei" || deactivated.BankName != "Mellat" {
		t.Fatalf("partial update changed other fields: %+v", deactivated)
	}
	if deactivated.AccountRef == nil || *deactivated.AccountRef != ref {
		t.Fatalf("partial update dropped account_ref: %+v", deactivated)
	}
	active, err := store.Accounts(ctxA, ReferenceListFilter{})
	if err != nil || len(active) != 0 {
		t.Fatalf("default list after deactivation = %+v, err = %v, want none", active, err)
	}
	all, err := store.Accounts(ctxA, ReferenceListFilter{IncludeInactive: true})
	if err != nil || len(all) != 1 {
		t.Fatalf("include_inactive list = %+v, err = %v, want one row", all, err)
	}

	// Clearing an optional field stores NULL.
	cleared, err := store.UpdateAccount(ctxA, uuid.MustParse(accountA.ID), AccountPatch{AccountRef: stringPointer("")})
	if err != nil {
		t.Fatal(err)
	}
	if cleared.AccountRef != nil {
		t.Fatalf("account_ref after clearing = %v, want NULL", *cleared.AccountRef)
	}

	// Search matches the holder, bank and reference through the shared normalisation.
	found, err := store.Accounts(ctxA, ReferenceListFilter{IncludeInactive: true, Search: "rezaei"})
	if err != nil || len(found) != 1 {
		t.Fatalf("search by holder = %+v, err = %v, want one row", found, err)
	}
	providerFound, err := store.Providers(ctxA, ReferenceListFilter{Search: "warehouse"})
	if err != nil || len(providerFound) != 1 {
		t.Fatalf("provider search = %+v, err = %v, want one row", providerFound, err)
	}
}

// TestReferenceListConstraintsRejectBadRows checks the CHECK constraints in
// 00043 directly, so a row written outside the store is refused too.
func TestReferenceListConstraintsRejectBadRows(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	for _, test := range []struct {
		name  string
		query string
		args  []any
	}{
		{
			name:  "blank holder_name",
			query: `INSERT INTO expenses.accounts(id,org_id,holder_name,bank_name) VALUES($1,$2,'   ','Mellat')`,
		},
		{
			name:  "blank bank_name",
			query: `INSERT INTO expenses.accounts(id,org_id,holder_name,bank_name) VALUES($1,$2,'Ali','')`,
		},
		{
			name:  "blank provider name",
			query: `INSERT INTO expenses.providers(id,org_id,name) VALUES($1,$2,'  ')`,
		},
		{
			name:  "description over 500 characters",
			query: `INSERT INTO expenses.providers(id,org_id,name,description) VALUES($1,$2,'Sara',$3)`,
			args:  []any{strings.Repeat("d", 501)},
		},
		{
			name:  "phone with letters",
			query: `INSERT INTO expenses.providers(id,org_id,name,phone) VALUES($1,$2,'Sara','call me')`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			tx, err := database.BeginTx(ctx, db, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback() }()
			args := append([]any{uuid.New(), testutil.OrgID}, test.args...)
			if _, err := tx.ExecContext(ctx, test.query, args...); err == nil {
				t.Fatal("insert succeeded, want a CHECK violation")
			}
		})
	}

	// The test connection is the database owner, which bypasses RLS, so the
	// tenant policy is checked as a non-owner runtime role instead.
	role := "falak_itest_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := db.ExecContext(ctx, fmt.Sprintf(`CREATE ROLE "%s" NOLOGIN`, role)); err != nil {
		t.Fatalf("create runtime role: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(fmt.Sprintf(`DROP OWNED BY "%s"`, role))
		_, _ = db.Exec(fmt.Sprintf(`DROP ROLE IF EXISTS "%s"`, role))
	})
	if _, err := db.ExecContext(ctx, fmt.Sprintf(`GRANT USAGE ON SCHEMA expenses TO "%s"`, role)); err != nil {
		t.Fatalf("grant schema usage: %v", err)
	}
	if _, err := db.ExecContext(ctx, fmt.Sprintf(`GRANT SELECT, INSERT, UPDATE, DELETE ON expenses.providers TO "%s"`, role)); err != nil {
		t.Fatalf("grant providers access: %v", err)
	}

	// The org is set with SET LOCAL by database.BeginTx; SET LOCAL ROLE keeps the
	// role change inside the same transaction, which the rollback discards.
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, fmt.Sprintf(`SET LOCAL ROLE "%s"`, role)); err != nil {
		t.Fatalf("set runtime role: %v", err)
	}
	// Positive control: the role can write its own organization's row, so a
	// refusal below is the tenant policy and not a missing grant.
	if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.providers(id,org_id,name) VALUES($1,$2,'Own')`, uuid.New(), testutil.OrgID); err != nil {
		t.Fatalf("runtime role insert into own organization: %v", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.providers(id,org_id,name) VALUES($1,$2,'Other')`, uuid.New(), uuid.New()); err == nil {
		t.Fatal("cross-organization insert succeeded as the runtime role, want the tenant policy to refuse it")
	}
}

func boolPointer(value bool) *bool { return &value }

func stringPointer(value string) *string { return &value }

// TestProviderNamesAreUniqueAmongActiveProviders proves the active-name rule at
// the store boundary. A create, a rename or a reactivation is refused while
// another active provider of the same organization has the same normalised
// name. Inactive rows, other organizations, an edit that keeps the name and
// parallel creates behave as documented.
func TestProviderNamesAreUniqueAmongActiveProviders(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	store := NewPostgresStore(db, nil)
	ctxA := tenancy.WithOrg(context.Background(), testutil.OrgID)
	ctxB := tenancy.WithOrg(context.Background(), uuid.New())

	pack, err := store.InsertProvider(ctxA, ProviderInput{Name: "بسته‌بندی نوین"})
	if err != nil {
		t.Fatalf("insert provider: %v", err)
	}
	// Spacing and Arabic yeh spellings normalise to the same name.
	for _, name := range []string{"بسته‌بندی نوین", "  بسته‌بندي   نوين "} {
		if _, err := store.InsertProvider(ctxA, ProviderInput{Name: name}); !errors.Is(err, ErrProviderNameTaken) {
			t.Fatalf("duplicate create %q: err = %v, want ErrProviderNameTaken", name, err)
		}
	}
	if _, err := store.InsertProvider(ctxB, ProviderInput{Name: "بسته‌بندی نوین"}); err != nil {
		t.Fatalf("same name in another organization: %v", err)
	}

	// An inactive provider does not hold the name, but reactivating it does
	// once another active provider holds the name.
	inactive, err := store.InsertProvider(ctxA, ProviderInput{Name: "Old Vendor", IsActive: boolPointer(false)})
	if err != nil {
		t.Fatalf("insert inactive provider: %v", err)
	}
	if _, err := store.InsertProvider(ctxA, ProviderInput{Name: "Old Vendor"}); err != nil {
		t.Fatalf("active provider over an inactive name: %v", err)
	}
	if _, err := store.UpdateProvider(ctxA, uuid.MustParse(inactive.ID), ProviderPatch{IsActive: boolPointer(true)}); !errors.Is(err, ErrProviderNameTaken) {
		t.Fatalf("reactivate onto a taken name: err = %v, want ErrProviderNameTaken", err)
	}

	warehouse, err := store.InsertProvider(ctxA, ProviderInput{Name: "Warehouse"})
	if err != nil {
		t.Fatalf("insert warehouse: %v", err)
	}
	if _, err := store.UpdateProvider(ctxA, uuid.MustParse(warehouse.ID), ProviderPatch{Name: stringPointer("بسته‌بندی نوین")}); !errors.Is(err, ErrProviderNameTaken) {
		t.Fatalf("rename onto a taken name: err = %v, want ErrProviderNameTaken", err)
	}
	// A row does not collide with itself when only its spelling changes.
	if _, err := store.UpdateProvider(ctxA, uuid.MustParse(pack.ID), ProviderPatch{Name: stringPointer("بسته‌بندی  نوین")}); err != nil {
		t.Fatalf("respell own name: %v", err)
	}
	// Deactivating frees the name for a new active provider.
	if _, err := store.UpdateProvider(ctxA, uuid.MustParse(pack.ID), ProviderPatch{IsActive: boolPointer(false)}); err != nil {
		t.Fatalf("deactivate: %v", err)
	}
	if _, err := store.InsertProvider(ctxA, ProviderInput{Name: "بسته‌بندی نوین"}); err != nil {
		t.Fatalf("create after deactivation: %v", err)
	}

	// Rows that already share a name (written before this rule) can still be
	// edited, as long as the edit does not make a name active under a new name.
	legacy := uuid.New()
	if _, err := db.ExecContext(ctxA, `INSERT INTO expenses.providers(id,org_id,name) VALUES($1,$2,'Warehouse')`, legacy, testutil.OrgID); err != nil {
		t.Fatalf("insert legacy duplicate: %v", err)
	}
	if _, err := store.UpdateProvider(ctxA, legacy, ProviderPatch{Description: stringPointer("legacy copy")}); err != nil {
		t.Fatalf("edit legacy duplicate: %v", err)
	}

	// Parallel creates of one new name: exactly one wins. The test handle holds
	// a single connection, so open racers' connections up front; otherwise
	// connection setup staggers the writes and the race never happens.
	const racers = 16
	db.SetMaxOpenConns(racers)
	db.SetMaxIdleConns(racers)
	conns := make([]*sql.Conn, 0, racers)
	for range racers {
		conn, err := db.Conn(ctxA)
		if err != nil {
			t.Fatalf("open racer connection: %v", err)
		}
		conns = append(conns, conn)
	}
	for _, conn := range conns {
		_ = conn.Close()
	}
	results := make(chan error, racers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range racers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := store.InsertProvider(ctxA, ProviderInput{Name: "Parallel Vendor"})
			results <- err
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	created, taken := 0, 0
	for err := range results {
		switch {
		case err == nil:
			created++
		case errors.Is(err, ErrProviderNameTaken):
			taken++
		default:
			t.Fatalf("parallel create: unexpected error %v", err)
		}
	}
	if created != 1 || taken != racers-1 {
		t.Fatalf("parallel creates: created = %d taken = %d, want 1 and %d", created, taken, racers-1)
	}
}
