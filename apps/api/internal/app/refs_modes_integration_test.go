package app_test

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/app"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/falak/apps/api/internal/versioning"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func TestDescriberRunsInAllAndSplitModesWithCallerPrincipal(t *testing.T) {
	for _, modeName := range []string{"all-in-one", "split"} {
		t.Run(modeName, func(t *testing.T) {
			fixture := newModeFixture(t)
			if _, err := fixture.db.Exec(
				`INSERT INTO identity.role_assignments(org_id,subject,role_key) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`,
				testutil.OrgID, "mode-staff", "staff",
			); err != nil {
				t.Fatal(err)
			}

			var financeCalls int32
			var inventoryCalls int32

			financeDescriber := refs.DescriberFunc(func(ctx context.Context, targets []refs.Ref) ([]refs.Summary, error) {
				atomic.AddInt32(&financeCalls, 1)
				allowed, err := identity.ContextHasPermission(ctx, identity.PermExpensesRead)
				if err != nil {
					return nil, err
				}
				out := make([]refs.Summary, len(targets))
				for i, ref := range targets {
					if !allowed {
						out[i] = refs.RestrictedSummary(ref)
						continue
					}
					out[i] = refs.Summary{
						Ref:        ref,
						Accessible: true,
						Label:      "Bill 123 · Amin Poultry",
						Status:     "posted",
						Path:       "/finance/expenses/" + ref.ID.String(),
						Amount:     &refs.Money{AmountMinorUnits: "120000000", Currency: "IRR"},
					}
				}
				return out, nil
			})

			inventoryDescriber := refs.DescriberFunc(func(ctx context.Context, targets []refs.Ref) ([]refs.Summary, error) {
				atomic.AddInt32(&inventoryCalls, 1)
				allowed, err := identity.ContextHasPermission(ctx, identity.PermInventoryCatalogRead)
				if err != nil {
					return nil, err
				}
				out := make([]refs.Summary, len(targets))
				for i, ref := range targets {
					if !allowed {
						out[i] = refs.RestrictedSummary(ref)
						continue
					}
					out[i] = refs.Summary{
						Ref:        ref,
						Accessible: true,
						Label:      "Receive batch · Chicken",
						Status:     "received",
						Path:       "/inventory/movements/" + ref.ID.String(),
					}
				}
				return out, nil
			})

			registry := app.NewDescriberRegistry()
			var baseAuthorizer authorization.Authorizer
			if modeName == "all-in-one" {
				authorizer, err := identity.NewAuthorizerWithScopes(
					identity.NewPostgresAuthorizationStore(fixture.db),
					nil,
				)
				if err != nil {
					t.Fatal(err)
				}
				baseAuthorizer = authorizer
				registry.Register("finance", financeDescriber)
				registry.Register("inventory", inventoryDescriber)
			} else {
				_, httpIdentity := newSplitIdentityProcess(t, fixture)
				baseAuthorizer = httpIdentity
				authenticator := identity.Authenticator{
					FallbackOrg: testutil.OrgID,
					Verifier:    fixture.verifier,
					Repository:  identity.Repository{Roles: httpIdentity},
					Authorizer:  httpIdentity,
					Evaluator:   fixture.evaluator,
				}
				finLocal := app.NewDescriberRegistry()
				finLocal.Register("finance", financeDescriber)
				expensesApp := app.NewRouter(app.ModeExpenses, app.RouterConfig{
					Context:   context.Background(),
					BodyLimit: 1 << 20,
				}, httpapi.RouteDependencies{
					Database:              fixture.db,
					Authenticator:         authenticator,
					IdentityInternalToken: splitInternalToken,
					InternalDescriber:     finLocal,
					Version:               versioning.GetCurrentIdentity(),
				})
				invLocal := app.NewDescriberRegistry()
				invLocal.Register("inventory", inventoryDescriber)
				inventoryApp := app.NewRouter(app.ModeInventory, app.RouterConfig{
					Context:   context.Background(),
					BodyLimit: 1 << 20,
				}, httpapi.RouteDependencies{
					Database:              fixture.db,
					Authenticator:         authenticator,
					IdentityInternalToken: splitInternalToken,
					InternalDescriber:     invLocal,
					Version:               versioning.GetCurrentIdentity(),
				})
				expensesURL := startModeListener(t, expensesApp)
				inventoryURL := startModeListener(t, inventoryApp)
				registry.RegisterHTTP("finance", expensesURL, splitInternalToken, &http.Client{Timeout: 5 * time.Second})
				registry.RegisterHTTP("inventory", inventoryURL, splitInternalToken, &http.Client{Timeout: 5 * time.Second})
			}

			callerCtx := func(subject string) context.Context {
				ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
				if subject != "" {
					ctx = middleware.WithSubject(ctx, subject)
					ctx = identity.WithAuthorization(ctx, baseAuthorizer, authorization.Principal{
						Subject: subject,
						OrgID:   testutil.OrgID.String(),
					})
				}
				return ctx
			}

			finRef1 := refs.Ref{Module: "finance", Type: "document", ID: uuid.New(), Version: 1}
			finRef2 := refs.Ref{Module: "finance", Type: "document", ID: uuid.New(), Version: 2}
			invRef1 := refs.Ref{Module: "inventory", Type: "receive_batch", ID: uuid.New(), Version: 0}
			invRef2 := refs.Ref{Module: "inventory", Type: "receive_batch", ID: uuid.New(), Version: 0}
			batch := []refs.Ref{finRef1, invRef1, finRef2, invRef2}

			// Admin can read both finance and inventory; 4 refs cost 1 call per module.
			adminSummaries, err := registry.DescribeMany(callerCtx("mode-admin"), batch)
			if err != nil {
				t.Fatalf("admin DescribeMany: %v", err)
			}
			if atomic.LoadInt32(&financeCalls) != 1 || atomic.LoadInt32(&inventoryCalls) != 1 {
				t.Fatalf("call counts = (fin=%d, inv=%d), want (1, 1)", financeCalls, inventoryCalls)
			}
			if len(adminSummaries) != 4 {
				t.Fatalf("len(adminSummaries) = %d, want 4", len(adminSummaries))
			}
			if !adminSummaries[0].Accessible || adminSummaries[0].Amount == nil || adminSummaries[0].Amount.AmountMinorUnits != "120000000" {
				t.Fatalf("admin finance[0] = %+v", adminSummaries[0])
			}
			if !adminSummaries[1].Accessible || adminSummaries[1].Label != "Receive batch · Chicken" {
				t.Fatalf("admin inventory[1] = %+v", adminSummaries[1])
			}

			// Staff can read inventory, but NOT finance -> finance refs return Accessible: false, Amount: nil, generic label.
			staffSummaries, err := registry.DescribeMany(callerCtx("mode-staff"), batch)
			if err != nil {
				t.Fatalf("staff DescribeMany: %v", err)
			}
			if staffSummaries[0].Accessible || staffSummaries[0].Amount != nil || staffSummaries[0].Label != refs.GenericRestrictedLabel || staffSummaries[0].Path != "" {
				t.Fatalf("staff finance[0] = %+v, want restricted", staffSummaries[0])
			}
			if !staffSummaries[1].Accessible || staffSummaries[1].Label != "Receive batch · Chicken" {
				t.Fatalf("staff inventory[1] = %+v, want accessible", staffSummaries[1])
			}

			// No-role / missing-principal callers fail closed on both modules.
			for _, subject := range []string{"mode-none", ""} {
				denied, err := registry.DescribeMany(callerCtx(subject), batch)
				if err != nil {
					t.Fatalf("subject %q DescribeMany: %v", subject, err)
				}
				for i, s := range denied {
					if s.Accessible || s.Amount != nil || s.Label != refs.GenericRestrictedLabel {
						t.Fatalf("subject %q denied[%d] = %+v, want restricted", subject, i, s)
					}
				}
			}
		})
	}
}
