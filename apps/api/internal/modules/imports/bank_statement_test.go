package imports_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity/identitytest"
	"github.com/manovaspace/falak/apps/api/internal/modules/imports"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

func TestParseBankStatementCSV(t *testing.T) {
	csvText := "\uFEFFتاریخ,شرح,شماره پیگیری,برداشت,واریز\n" +
		"1405-09-10,خرید مرغ,۱۲۳۴۵,500000,\n" +
		"1405-09-11,واریز کارتخوان,998877,,\"1,200,000\"\n"

	lines, err := imports.ParseBankStatementCSV(csvText, "toman")
	if err != nil {
		t.Fatalf("ParseBankStatementCSV: %v", err)
	}
	if len(lines) != 2 {
		t.Fatalf("len(lines) = %d, want 2", len(lines))
	}
	if lines[0].ExternalID != "ref:12345" {
		t.Fatalf("line 0 external_id = %q, want ref:12345", lines[0].ExternalID)
	}
	var m0 imports.BankStatementMapping
	if err := json.Unmarshal(lines[0].MappingResult, &m0); err != nil {
		t.Fatal(err)
	}
	if m0.Direction != "out" || m0.AmountMinorUnits != "5000000" {
		t.Fatalf("line 0 mapping = %+v, want out/5000000", m0)
	}

	var m1 imports.BankStatementMapping
	if err := json.Unmarshal(lines[1].MappingResult, &m1); err != nil {
		t.Fatal(err)
	}
	if m1.Direction != "in" || m1.AmountMinorUnits != "12000000" {
		t.Fatalf("line 1 mapping = %+v, want in/12000000", m1)
	}
}

type fakeImportStore struct {
	imports.Store
	batches map[string]imports.Batch
}

func (f *fakeImportStore) CreateBatch(_ context.Context, in imports.CreateInput) (imports.CreateResult, error) {
	if b, ok := f.batches[in.IdempotencyKey]; ok {
		return imports.CreateResult{Batch: b, Replayed: true}, nil
	}
	b := imports.Batch{
		ID:             uuid.New(),
		ScopeKind:      in.ScopeKind,
		AccountID:      in.AccountID,
		SourceKey:      in.SourceKey,
		PeriodStart:    in.PeriodStart,
		PeriodEnd:      in.PeriodEnd,
		IdempotencyKey: in.IdempotencyKey,
		Status:         imports.BatchStaged,
		LineCount:      len(in.Lines),
	}
	f.batches[in.IdempotencyKey] = b
	return imports.CreateResult{Batch: b, Created: len(in.Lines)}, nil
}
func (f *fakeImportStore) GetBatch(context.Context, uuid.UUID) (imports.Batch, error) {
	return imports.Batch{}, imports.ErrNotFound
}
func (f *fakeImportStore) ListBatches(context.Context, imports.ListFilter) ([]imports.Batch, int, error) {
	return nil, 0, nil
}
func (f *fakeImportStore) ReviewLine(context.Context, uuid.UUID, uuid.UUID, imports.ReviewInput) (imports.Line, error) {
	return imports.Line{}, nil
}

type staticRoles struct{}

func (staticRoles) Roles(context.Context, string) ([]authorization.Role, error) {
	return []authorization.Role{authorization.Role("admin")}, nil
}

func TestImportBankStatementEndpointIdempotencyAndAuth(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"imp-test-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	defer jwks.Close()
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	evaluator, err := identity.NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}
	orgID := uuid.New()
	auth := identity.Authenticator{
		FallbackOrg: orgID,
		Verifier:    verifier,
		Repository:  identity.Repository{Roles: staticRoles{}},
		Authorizer: identitytest.Stub{Grants: []identitytest.Grant{
			{Permission: identity.PermImportsReview},
		}},
		Evaluator: evaluator,
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	store := &fakeImportStore{batches: map[string]imports.Batch{}}
	imports.Handler{Store: store, Auth: auth}.RegisterRoutes(app.Group("/api/v1"))
	tok, err := orbittoken.SignAccessTokenWithOrg(key, "imp-test-key", "user-1", orgID.String(), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}

	accountID := uuid.New()
	body := `{"account_id":"` + accountID.String() + `","period_start":"2026-12-01","period_end":"2026-12-09","amount_unit":"toman","csv":"date,description,reference,debit,credit\n2026-12-02,Milk,R1,10000,\n"}`

	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/imports/bank-statements", strings.NewReader(body))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set("Authorization", "Bearer "+tok)
	resp1, err := app.Test(req1)
	if err != nil {
		t.Fatal(err)
	}
	if resp1.StatusCode != http.StatusCreated {
		t.Fatalf("first upload status = %d, want 201", resp1.StatusCode)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/imports/bank-statements", strings.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Authorization", "Bearer "+tok)
	resp2, err := app.Test(req2)
	if err != nil {
		t.Fatal(err)
	}
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("replay upload status = %d, want 200", resp2.StatusCode)
	}
}
