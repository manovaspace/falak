package expenses

import (
	"context"
	"errors"
	"fmt"
	"strings"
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
