package expenses

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func TestChequeListSortValidation(t *testing.T) {
	cases := []struct {
		raw     string
		want    string
		wantErr bool
	}{
		{raw: "", want: ChequeSortDueAsc},
		{raw: "   ", want: ChequeSortDueAsc},
		{raw: "due_asc", want: ChequeSortDueAsc},
		{raw: " due_desc ", want: ChequeSortDueDesc},
		{raw: "amount_desc", want: ChequeSortAmountDesc},
		{raw: "amount_asc", want: ChequeSortAmountAsc},
		{raw: "newest", want: ChequeSortNewest},
		{raw: "oldest", want: ChequeSortOldest},
		{raw: "DUE_ASC", wantErr: true},
		{raw: "dueDate", wantErr: true},
		{raw: "amount", wantErr: true},
		{raw: "id_asc", wantErr: true},
	}
	for _, tc := range cases {
		got, err := ParseChequeListSort(tc.raw)
		if tc.wantErr {
			if !errors.Is(err, ErrChequeInvalidSort) {
				t.Fatalf("ParseChequeListSort(%q) err = %v, want ErrChequeInvalidSort", tc.raw, err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("ParseChequeListSort(%q) unexpected err = %v", tc.raw, err)
		}
		if got != tc.want {
			t.Fatalf("ParseChequeListSort(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestParseChequeListFilterHTTP(t *testing.T) {
	runParse := func(target string) (ChequeListFilter, *http.Response, error) {
		app := newTestApp()
		var got ChequeListFilter
		var parseErr error
		app.Get("/", func(c fiber.Ctx) error {
			got, _, parseErr = parseChequeListFilter(c)
			if parseErr != nil {
				return parseErr
			}
			return c.SendStatus(http.StatusNoContent)
		})
		res, err := app.Test(httptest.NewRequest(http.MethodGet, target, nil), fiber.TestConfig{Timeout: 0})
		if err != nil {
			t.Fatal(err)
		}
		return got, res, parseErr
	}

	t.Run("defaults", func(t *testing.T) {
		f, res, err := runParse("/")
		_ = res.Body.Close()
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if f.Sort != ChequeSortDueAsc || f.Ranked || f.Search != nil || f.Status != nil || len(f.Statuses) != 0 {
			t.Fatalf("unexpected defaults: %+v", f)
		}
	})

	t.Run("single comma and repeated status", func(t *testing.T) {
		f1, res1, err := runParse("/?status=drafted")
		_ = res1.Body.Close()
		if err != nil || f1.Status == nil || *f1.Status != ChequeStatusDrafted || len(f1.Statuses) != 1 {
			t.Fatalf("single status = (%+v, %v)", f1, err)
		}

		f2, res2, err := runParse("/?status=DRAFTED,%20delivered%20,drafted")
		_ = res2.Body.Close()
		if err != nil || f2.Status != nil || !slices.Equal(f2.Statuses, []ChequeStatus{ChequeStatusDrafted, ChequeStatusDelivered}) {
			t.Fatalf("comma status = (%+v, %v)", f2, err)
		}

		f3, res3, err := runParse("/?status=drafted,registered&status=delivered&status=registered")
		_ = res3.Body.Close()
		if err != nil || f3.Status != nil || !slices.Equal(f3.Statuses, []ChequeStatus{ChequeStatusDrafted, ChequeStatusRegistered, ChequeStatusDelivered}) {
			t.Fatalf("repeated status = (%+v, %v)", f3, err)
		}

		fEmpty, resEmpty, err := runParse("/?status=")
		_ = resEmpty.Body.Close()
		if err != nil || fEmpty.Status != nil || len(fEmpty.Statuses) != 0 {
			t.Fatalf("empty status = (%+v, %v)", fEmpty, err)
		}
	})

	t.Run("invalid status rejected", func(t *testing.T) {
		for _, target := range []string{
			"/?status=bogus",
			"/?status=drafted,bogus",
			"/?status=drafted,",
			"/?status=,drafted",
			"/?status=drafted&status=",
			"/?status=open",
		} {
			_, res, _ := runParse(target)
			requireAPIError(t, res, http.StatusBadRequest, apierr.ChequeInvalidStatus)
		}
	})

	t.Run("invalid sort rejected", func(t *testing.T) {
		_, res, _ := runParse("/?sort=amountHigh")
		requireAPIError(t, res, http.StatusBadRequest, apierr.InvalidSort)
	})

	t.Run("search length and ranking", func(t *testing.T) {
		fBlank, resBlank, err := runParse("/?q=%20%20%20")
		_ = resBlank.Body.Close()
		if err != nil || fBlank.Search != nil || fBlank.Ranked {
			t.Fatalf("blank q = (%+v, %v)", fBlank, err)
		}

		exact200 := strings.Repeat("ا", 200)
		f200, res200, err := runParse("/?q=" + url.QueryEscape(exact200))
		_ = res200.Body.Close()
		if err != nil || f200.Search == nil || *f200.Search != exact200 || !f200.Ranked {
			t.Fatalf("200-rune q = (%+v, %v)", f200, err)
		}

		fExplicitSort, resSort, err := runParse("/?q=1001&sort=due_asc")
		_ = resSort.Body.Close()
		if err != nil || fExplicitSort.Ranked || fExplicitSort.Sort != ChequeSortDueAsc {
			t.Fatalf("explicit sort with q = (%+v, %v)", fExplicitSort, err)
		}

		tooLong := strings.Repeat("ا", 201)
		_, res201, _ := runParse("/?q=" + url.QueryEscape(tooLong))
		requireAPIError(t, res201, http.StatusBadRequest, apierr.InvalidQuery)
	})

	t.Run("exclude_blank flag", func(t *testing.T) {
		fDefault, resDefault, err := runParse("/")
		_ = resDefault.Body.Close()
		if err != nil || fDefault.ExcludeBlank {
			t.Fatalf("default exclude_blank = (%v, %v)", fDefault.ExcludeBlank, err)
		}

		fTrue, resTrue, err := runParse("/?exclude_blank=true")
		_ = resTrue.Body.Close()
		if err != nil || !fTrue.ExcludeBlank {
			t.Fatalf("exclude_blank=true = (%v, %v)", fTrue.ExcludeBlank, err)
		}

		fOne, resOne, err := runParse("/?exclude_blank=1")
		_ = resOne.Body.Close()
		if err != nil || !fOne.ExcludeBlank {
			t.Fatalf("exclude_blank=1 = (%v, %v)", fOne.ExcludeBlank, err)
		}

		fFalse, resFalse, err := runParse("/?exclude_blank=false")
		_ = resFalse.Body.Close()
		if err != nil || fFalse.ExcludeBlank {
			t.Fatalf("exclude_blank=false = (%v, %v)", fFalse.ExcludeBlank, err)
		}

		_, resBad, _ := runParse("/?exclude_blank=bogus")
		requireAPIError(t, resBad, http.StatusBadRequest, apierr.InvalidFilter)
	})
}

func TestChequeListFilterStoreHelpers(t *testing.T) {
	if got := chequeStatusesCSV(nil, nil); got.Valid {
		t.Fatalf("chequeStatusesCSV(nil, nil) = %+v, want invalid", got)
	}
	st := ChequeStatusDelivered
	if got := chequeStatusesCSV(&st, []ChequeStatus{ChequeStatusDrafted, ChequeStatusDelivered}); !got.Valid || got.String != "delivered,drafted" {
		t.Fatalf("chequeStatusesCSV = %+v, want delivered,drafted", got)
	}
	if got := optionalEscapedChequeSearch(nil); got.Valid {
		t.Fatalf("optionalEscapedChequeSearch(nil) = %+v, want invalid", got)
	}
	raw := `  100%_a\b  `
	if got := optionalEscapedChequeSearch(&raw); !got.Valid || got.String != `100\%\_a\\b` {
		t.Fatalf("optionalEscapedChequeSearch = %+v", got)
	}
}

// TestChequeListBookFilterAndPagination covers the cheque_book_id filter and the
// LIMIT/OFFSET paging of the sqlc-backed payment-cheque list and count.
func TestChequeListBookFilterAndPagination(t *testing.T) {
	h := setupChequesHarness(t)

	book := decodeChequeJSON[ChequeBook](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheque-books", fmt.Sprintf(
		`{"money_account_id":%q,"bank_code":"SAMAN","series":"ب/1405","first_serial":2001,"leaf_count":3,"received_on":"2026-12-01"}`,
		h.siteABankID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[Cheque](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"PLAIN-1","bank_code":"SAMAN","money_account_id":%q,"amount_minor_units":100000,"issue_date":"2026-12-01","due_date":"2026-12-01"}`,
		h.siteABankID,
	)), http.StatusCreated)

	byBook := decodeChequeJSON[pagination.Result[Cheque]](t, h.req(t, "chq-admin", http.MethodGet,
		"/api/v1/cheques?cheque_book_id="+book.ID, ""), http.StatusOK)
	if byBook.Total != 3 || len(byBook.Items) != 3 {
		t.Fatalf("cheque_book_id list total=%d items=%d, want 3 leaves of %s", byBook.Total, len(byBook.Items), book.ID)
	}
	for _, item := range byBook.Items {
		if item.ChequeBookID == nil || *item.ChequeBookID != book.ID {
			t.Fatalf("cheque_book_id list returned %+v, want only book %s", item, book.ID)
		}
	}

	all := decodeChequeJSON[pagination.Result[Cheque]](t, h.req(t, "chq-admin", http.MethodGet,
		"/api/v1/cheques?page_size=100", ""), http.StatusOK)
	if all.Total != 4 || len(all.Items) != 4 {
		t.Fatalf("unfiltered list total=%d items=%d, want 4", all.Total, len(all.Items))
	}

	second := decodeChequeJSON[pagination.Result[Cheque]](t, h.req(t, "chq-admin", http.MethodGet,
		"/api/v1/cheques?page=2&page_size=2", ""), http.StatusOK)
	if second.Total != 4 || len(second.Items) != 2 {
		t.Fatalf("page 2 total=%d items=%d, want total 4 with 2 items", second.Total, len(second.Items))
	}
	for i, item := range second.Items {
		if item.ID != all.Items[i+2].ID {
			t.Fatalf("page 2 item[%d]=%s, want %s from the ordered full list", i, item.ID, all.Items[i+2].ID)
		}
	}
}

func TestChequeListMultiStatusAndSort(t *testing.T) {
	h := setupChequesHarness(t)

	create := func(body string) Cheque {
		time.Sleep(2 * time.Millisecond)
		return decodeChequeJSON[Cheque](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", body), http.StatusCreated)
	}
	transition := func(id, body string) Cheque {
		return decodeChequeJSON[Cheque](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+id+"/transitions", body), http.StatusOK)
	}

	// Issued cheques with distinct due dates, amounts, creation order, and statuses.
	cDrafted := create(fmt.Sprintf(
		`{"direction":"issued","serial":"ISS-1","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":300000,"issue_date":"2026-12-01","due_date":"2026-12-30"}`,
		h.siteABankID, h.partyPayeeID,
	))
	cRegistered := create(fmt.Sprintf(
		`{"direction":"issued","serial":"ISS-2","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":100000,"issue_date":"2026-12-01","due_date":"2026-12-10"}`,
		h.siteABankID, h.partyPayeeID,
	))
	cRegistered = transition(cRegistered.ID, `{"kind":"register","sayad_id":"1111222233334444"}`)

	cDelivered := create(fmt.Sprintf(
		`{"direction":"issued","serial":"ISS-3","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":500000,"issue_date":"2026-12-01","due_date":"2026-12-20"}`,
		h.siteABankID, h.partyPayeeID,
	))
	cDelivered = transition(cDelivered.ID, `{"kind":"register","sayad_id":"1111222233335555"}`)
	cDelivered = transition(cDelivered.ID, `{"kind":"deliver"}`)

	cCleared := create(fmt.Sprintf(
		`{"direction":"issued","serial":"ISS-4","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":200000,"issue_date":"2026-12-01","due_date":"2026-12-15"}`,
		h.siteABankID, h.partyPayeeID,
	))
	cCleared = transition(cCleared.ID, `{"kind":"register","sayad_id":"1111222233336666"}`)
	cCleared = transition(cCleared.ID, `{"kind":"deliver"}`)
	cCleared = transition(cCleared.ID, `{"kind":"clear"}`)

	cReceived := create(fmt.Sprintf(
		`{"direction":"received","serial":"REC-1","bank_code":"MELLI","money_account_id":%q,"drawer_party_id":%q,"amount_minor_units":400000,"issue_date":"2026-12-01","due_date":"2026-12-25"}`,
		h.siteABankID, h.partyDrawerID,
	))

	idsOf := func(items []Cheque) []string {
		out := make([]string, len(items))
		for i, it := range items {
			out[i] = it.ID
		}
		return out
	}

	// Single status continues to work.
	single := decodeChequeJSON[pagination.Result[Cheque]](t, h.req(t, "chq-admin", http.MethodGet,
		"/api/v1/cheques?status=cleared", ""), http.StatusOK)
	if single.Total != 1 || !slices.Equal(idsOf(single.Items), []string{cCleared.ID}) {
		t.Fatalf("single status=cleared got %v, want [%s]", idsOf(single.Items), cCleared.ID)
	}

	// Multi-status comma-separated ("open" issued cheques).
	openComma := decodeChequeJSON[pagination.Result[Cheque]](t, h.req(t, "chq-admin", http.MethodGet,
		"/api/v1/cheques?direction=issued&status=drafted,registered,delivered", ""), http.StatusOK)
	if openComma.Total != 3 || !slices.Equal(idsOf(openComma.Items), []string{cRegistered.ID, cDelivered.ID, cDrafted.ID}) {
		t.Fatalf("comma multi-status got %v (total=%d), want [%s %s %s]", idsOf(openComma.Items), openComma.Total, cRegistered.ID, cDelivered.ID, cDrafted.ID)
	}

	// Multi-status repeated query params across directions.
	multiRepeat := decodeChequeJSON[pagination.Result[Cheque]](t, h.req(t, "chq-admin", http.MethodGet,
		"/api/v1/cheques?status=drafted&status=received", ""), http.StatusOK)
	if multiRepeat.Total != 2 || !slices.Equal(idsOf(multiRepeat.Items), []string{cReceived.ID, cDrafted.ID}) {
		t.Fatalf("repeated multi-status got %v (total=%d), want [%s %s]", idsOf(multiRepeat.Items), multiRepeat.Total, cReceived.ID, cDrafted.ID)
	}

	// Invalid status in multi-status returns 400 cheque_invalid_status.
	requireAPIError(t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/cheques?status=drafted,unknown", ""), http.StatusBadRequest, apierr.ChequeInvalidStatus)

	// Invalid sort returns 400 invalid_sort.
	requireAPIError(t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/cheques?sort=invalid_key", ""), http.StatusBadRequest, apierr.InvalidSort)

	// Verify every allowed sort order.
	sortWant := map[string][]string{
		"":            {cRegistered.ID, cCleared.ID, cDelivered.ID, cReceived.ID, cDrafted.ID}, // due_asc default
		"due_asc":     {cRegistered.ID, cCleared.ID, cDelivered.ID, cReceived.ID, cDrafted.ID},
		"due_desc":    {cDrafted.ID, cReceived.ID, cDelivered.ID, cCleared.ID, cRegistered.ID},
		"amount_asc":  {cRegistered.ID, cCleared.ID, cDrafted.ID, cReceived.ID, cDelivered.ID},
		"amount_desc": {cDelivered.ID, cReceived.ID, cDrafted.ID, cCleared.ID, cRegistered.ID},
		"oldest":      {cDrafted.ID, cRegistered.ID, cDelivered.ID, cCleared.ID, cReceived.ID},
		"newest":      {cReceived.ID, cCleared.ID, cDelivered.ID, cRegistered.ID, cDrafted.ID},
	}
	for sortParam, want := range sortWant {
		path := "/api/v1/cheques"
		if sortParam != "" {
			path += "?sort=" + sortParam
		}
		res := decodeChequeJSON[pagination.Result[Cheque]](t, h.req(t, "chq-admin", http.MethodGet, path, ""), http.StatusOK)
		if res.Total != 5 || !slices.Equal(idsOf(res.Items), want) {
			t.Fatalf("sort=%q got %v, want %v", sortParam, idsOf(res.Items), want)
		}
	}

	// Pagination under explicit sort keeps deterministic slices.
	p1 := decodeChequeJSON[pagination.Result[Cheque]](t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/cheques?sort=amount_desc&page=1&page_size=2", ""), http.StatusOK)
	p2 := decodeChequeJSON[pagination.Result[Cheque]](t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/cheques?sort=amount_desc&page=2&page_size=2", ""), http.StatusOK)
	if !slices.Equal(idsOf(p1.Items), []string{cDelivered.ID, cReceived.ID}) || !slices.Equal(idsOf(p2.Items), []string{cDrafted.ID, cCleared.ID}) {
		t.Fatalf("paged amount_desc p1=%v p2=%v", idsOf(p1.Items), idsOf(p2.Items))
	}
}

func TestChequeListSearch(t *testing.T) {
	h := setupChequesHarness(t)

	orgACtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	siteStore := structure.NewPostgresStore(h.db)
	partyStore := parties.NewPostgresStore(h.db).WithSites(testStructureSiteReader{store: siteStore})

	activeSupplier, err := partyStore.CreateParty(orgACtx, parties.CreatePartyInput{
		Kind: parties.KindOrganization, DisplayName: "تامین‌کننده پارس", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	inactiveParty, err := partyStore.CreateParty(orgACtx, parties.CreatePartyInput{
		Kind: parties.KindPerson, DisplayName: "فروشگاه قدیم", ActorSubject: "setup",
	})
	if err != nil {
		t.Fatal(err)
	}
	isFalse := false
	if _, err := partyStore.UpdateParty(orgACtx, inactiveParty.ID, parties.UpdatePartyInput{
		ExpectedVersion: inactiveParty.Version,
		IsActive:        &isFalse,
		ActorSubject:    "setup",
	}); err != nil {
		t.Fatal(err)
	}

	create := func(body string) Cheque {
		return decodeChequeJSON[Cheque](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", body), http.StatusCreated)
	}
	transition := func(id, body string) Cheque {
		return decodeChequeJSON[Cheque](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+id+"/transitions", body), http.StatusOK)
	}

	// Prefix vs substring serial match (prefix has later due_date so ranking flips order when sort is omitted).
	cSub := create(fmt.Sprintf(
		`{"direction":"issued","serial":"99100","bank_code":"SAMAN","branch":"مرکزی","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":100000,"issue_date":"2026-12-01","due_date":"2026-12-05","note":"خرید فوری"}`,
		h.siteABankID, activeSupplier.ID,
	))
	cPref := create(fmt.Sprintf(
		`{"direction":"issued","serial":"1001","bank_code":"MELLI","branch":"ونک","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":250000,"issue_date":"2026-12-01","due_date":"2026-12-20"}`,
		h.siteBBankID, activeSupplier.ID,
	))
	cWildcard := create(fmt.Sprintf(
		`{"direction":"issued","serial":"CHK-100%%_A","bank_code":"PASARGAD","sayad_id":"8877665544332211","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":300000,"issue_date":"2026-12-01","due_date":"2026-12-15"}`,
		h.siteABankID, h.partyPayeeID,
	))
	cPersianSerial := create(fmt.Sprintf(
		`{"direction":"received","serial":"۱۲۳۴","bank_code":"MELLAT","sayad_id":"9988776655443322","money_account_id":%q,"drawer_party_id":%q,"amount_minor_units":400000,"issue_date":"2026-12-01","due_date":"2026-12-18"}`,
		h.siteABankID, h.partyDrawerID,
	))
	cInactivePartyBounced := create(fmt.Sprintf(
		`{"direction":"issued","serial":"OLD-1","bank_code":"SAMAN","money_account_id":%q,"payee_party_id":%q,"amount_minor_units":500000,"issue_date":"2026-12-01","due_date":"2026-12-25"}`,
		h.siteBBankID, inactiveParty.ID,
	))
	cInactivePartyBounced = transition(cInactivePartyBounced.ID, `{"kind":"register","sayad_id":"5544332211229988"}`)
	cInactivePartyBounced = transition(cInactivePartyBounced.ID, `{"kind":"deliver"}`)
	cInactivePartyBounced = transition(cInactivePartyBounced.ID, `{"kind":"bounce","reason":"عدم موجودی کافی"}`)

	idsOf := func(items []Cheque) []string {
		out := make([]string, len(items))
		for i, it := range items {
			out[i] = it.ID
		}
		return out
	}
	search := func(who, qs string) pagination.Result[Cheque] {
		return decodeChequeJSON[pagination.Result[Cheque]](t, h.req(t, who, http.MethodGet, "/api/v1/cheques?"+qs, ""), http.StatusOK)
	}

	// 1. Prefix ranks ahead of substring when sort is omitted; explicit sort=due_asc overrides rank.
	ranked := search("chq-admin", "q=100")
	if ranked.Total != 3 || !slices.Equal(idsOf(ranked.Items), []string{cPref.ID, cSub.ID, cWildcard.ID}) {
		t.Fatalf("ranked q=100 got %v, want [%s %s %s]", idsOf(ranked.Items), cPref.ID, cSub.ID, cWildcard.ID)
	}
	explicitDue := search("chq-admin", "q=100&sort=due_asc")
	if explicitDue.Total != 3 || !slices.Equal(idsOf(explicitDue.Items), []string{cSub.ID, cWildcard.ID, cPref.ID}) {
		t.Fatalf("q=100&sort=due_asc got %v, want [%s %s %s]", idsOf(explicitDue.Items), cSub.ID, cWildcard.ID, cPref.ID)
	}

	// 2. LIKE metacharacter escaping: q=100% matches ONLY CHK-100%_A.
	litPercent := search("chq-admin", "q="+url.QueryEscape("100%"))
	if litPercent.Total != 1 || !slices.Equal(idsOf(litPercent.Items), []string{cWildcard.ID}) {
		t.Fatalf("q=100%% got %v, want only [%s]", idsOf(litPercent.Items), cWildcard.ID)
	}

	// 3. Persian/ASCII digits normalization on serial and Sayad ID.
	byPersianSerial := search("chq-admin", "q=1234")
	if byPersianSerial.Total != 1 || !slices.Equal(idsOf(byPersianSerial.Items), []string{cPersianSerial.ID}) {
		t.Fatalf("q=1234 got %v, want [%s]", idsOf(byPersianSerial.Items), cPersianSerial.ID)
	}
	bySayad := search("chq-admin", "q="+url.QueryEscape("۹۹۸۸۷۷"))
	if bySayad.Total != 1 || !slices.Equal(idsOf(bySayad.Items), []string{cPersianSerial.ID}) {
		t.Fatalf("q=۹۹۸۸۷۷ got %v, want [%s]", idsOf(bySayad.Items), cPersianSerial.ID)
	}

	// 4. Counterparty search across Arabic/Persian letters and ZWNJ, plus inactive party.
	byParty := search("chq-admin", "q="+url.QueryEscape("تامينكننده پارس"))
	if byParty.Total != 2 || !slices.Equal(idsOf(byParty.Items), []string{cSub.ID, cPref.ID}) {
		t.Fatalf("party search got %v, want [%s %s]", idsOf(byParty.Items), cSub.ID, cPref.ID)
	}
	byDrawer := search("chq-admin", "q="+url.QueryEscape("مشتری نمونه"))
	if byDrawer.Total != 1 || !slices.Equal(idsOf(byDrawer.Items), []string{cPersianSerial.ID}) {
		t.Fatalf("drawer search got %v, want [%s]", idsOf(byDrawer.Items), cPersianSerial.ID)
	}
	byInactive := search("chq-admin", "q="+url.QueryEscape("فروشگاه قدیم"))
	if byInactive.Total != 1 || !slices.Equal(idsOf(byInactive.Items), []string{cInactivePartyBounced.ID}) {
		t.Fatalf("inactive party search got %v, want [%s]", idsOf(byInactive.Items), cInactivePartyBounced.ID)
	}

	// 5. Branch, note, bounce_reason, and money account label search.
	if res := search("chq-admin", "q="+url.QueryEscape("ونک")); res.Total != 1 || res.Items[0].ID != cPref.ID {
		t.Fatalf("branch search = %v", idsOf(res.Items))
	}
	if res := search("chq-admin", "q="+url.QueryEscape("خرید فوری")); res.Total != 1 || res.Items[0].ID != cSub.ID {
		t.Fatalf("note search = %v", idsOf(res.Items))
	}
	if res := search("chq-admin", "q="+url.QueryEscape("عدم موجودی")); res.Total != 1 || res.Items[0].ID != cInactivePartyBounced.ID {
		t.Fatalf("bounce_reason search = %v", idsOf(res.Items))
	}
	if res := search("chq-admin", "q="+url.QueryEscape("شعبه دوم")); res.Total != 2 || !slices.Equal(idsOf(res.Items), []string{cPref.ID, cInactivePartyBounced.ID}) {
		t.Fatalf("money account label search = %v", idsOf(res.Items))
	}

	// 6. Combined q + multi-status + direction + sort + pagination.
	combo := search("chq-admin", "direction=issued&status=drafted,bounced&q="+url.QueryEscape("SAMAN")+"&sort=amount_desc&page=1&page_size=1")
	if combo.Total != 2 || len(combo.Items) != 1 || combo.Items[0].ID != cInactivePartyBounced.ID {
		t.Fatalf("combo search = total:%d items:%v", combo.Total, idsOf(combo.Items))
	}

	// 7. Site scope: Site A reader searching a party/query present in both Site A and Site B gets ONLY Site A.
	siteASearch := search("chq-site-a-reader", "q="+url.QueryEscape("تامین‌کننده پارس"))
	if siteASearch.Total != 1 || !slices.Equal(idsOf(siteASearch.Items), []string{cSub.ID}) {
		t.Fatalf("site-a reader search got %v, want only [%s]", idsOf(siteASearch.Items), cSub.ID)
	}

	// 8. Cross-org isolation: Org B searching Org A's party or serial sees 0 cheques.
	orgBRes := decodeChequeJSON[pagination.Result[Cheque]](t, h.reqWithToken(t, h.orgBAdminToken, http.MethodGet,
		"/api/v1/cheques?q="+url.QueryEscape("تامین‌کننده پارس"), ""), http.StatusOK)
	if orgBRes.Total != 0 || len(orgBRes.Items) != 0 {
		t.Fatalf("org B saw org A cheques via search: %+v", orgBRes.Items)
	}

	// 9. q > 200 characters returns 400 invalid_query.
	requireAPIError(t, h.req(t, "chq-admin", http.MethodGet, "/api/v1/cheques?q="+strings.Repeat("a", 201), ""), http.StatusBadRequest, apierr.InvalidQuery)

	// 10. exclude_blank=true hides blank drafted cheque-book leaves while keeping filled drafted cheques.
	book := decodeChequeJSON[ChequeBook](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheque-books", fmt.Sprintf(
		`{"money_account_id":%q,"bank_code":"MELLI","series":"EXB","first_serial":70001,"leaf_count":2,"received_on":"2026-12-01"}`,
		h.siteABankID,
	)), http.StatusCreated)
	if len(book.Leaves) != 2 {
		t.Fatalf("expected 2 blank leaves, got %d", len(book.Leaves))
	}
	withBlanks := search("chq-admin", "direction=issued&status=drafted")
	if !slices.Contains(idsOf(withBlanks.Items), book.Leaves[0].ID) || !slices.Contains(idsOf(withBlanks.Items), cSub.ID) {
		t.Fatalf("without exclude_blank missing expected drafted rows: %v", idsOf(withBlanks.Items))
	}
	noBlanks := search("chq-admin", "direction=issued&status=drafted&exclude_blank=true")
	if slices.Contains(idsOf(noBlanks.Items), book.Leaves[0].ID) || slices.Contains(idsOf(noBlanks.Items), book.Leaves[1].ID) {
		t.Fatalf("exclude_blank=true leaked blank leaves: %v", idsOf(noBlanks.Items))
	}
	if !slices.Contains(idsOf(noBlanks.Items), cSub.ID) || !slices.Contains(idsOf(noBlanks.Items), cPref.ID) {
		t.Fatalf("exclude_blank=true dropped filled drafted cheques: %v", idsOf(noBlanks.Items))
	}
	if noBlanks.Total != withBlanks.Total-2 {
		t.Fatalf("exclude_blank=true total = %d, want %d", noBlanks.Total, withBlanks.Total-2)
	}
}
