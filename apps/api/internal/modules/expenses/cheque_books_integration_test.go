package expenses

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

func TestChequeBooksCreationLeavesOverlapAndLifecycle(t *testing.T) {
	h := setupChequesHarness(t)

	// 1. Missing bank_code on both request and account -> 400 invalid_body.
	noBankRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheque-books", fmt.Sprintf(
		`{"money_account_id":%q,"series":"S-1","first_serial":1001,"leaf_count":20}`,
		h.siteABankID,
	))
	requireAPIError(t, noBankRes, http.StatusBadRequest, apierr.InvalidBody)

	// 2. Create a 20-leaf cheque book -> 20 drafted issued cheques with serials 1001..1020 and empty sayad_id.
	createRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheque-books", fmt.Sprintf(
		`{"money_account_id":%q,"bank_code":"SAMAN","series":"الف/1405","first_serial":1001,"leaf_count":20,"received_on":"2026-12-01","branch":"ونک","note":"دسته چک اول"}`,
		h.siteABankID,
	))
	book := decodeChequeJSON[ChequeBook](t, createRes, http.StatusCreated)
	if book.Status != ChequeBookStatusActive || book.FirstSerial != 1001 || book.LastSerial != 1020 || book.LeafCount != 20 {
		t.Fatalf("created cheque book = %+v", book)
	}
	if book.ReceivedOn != "2026-12-01" || book.SiteID == nil || *book.SiteID != h.siteA.String() {
		t.Fatalf("created cheque book metadata = %+v", book)
	}
	if len(book.Leaves) != 20 {
		t.Fatalf("len(book.Leaves) = %d, want 20", len(book.Leaves))
	}
	for i, leaf := range book.Leaves {
		wantSerial := fmt.Sprintf("%d", 1001+i)
		if leaf.Serial != wantSerial {
			t.Fatalf("leaf[%d].Serial = %q, want %q", i, leaf.Serial, wantSerial)
		}
		if leaf.Direction != ChequeDirectionIssued || leaf.Purpose != ChequePurposePayment || leaf.Status != ChequeStatusDrafted {
			t.Fatalf("leaf[%d] = %+v, want issued/payment/drafted", i, leaf)
		}
		if leaf.SayadID != nil {
			t.Fatalf("leaf[%d].SayadID = %v, want nil until Sayad step is ticked", i, *leaf.SayadID)
		}
		if leaf.ChequeBookID == nil || *leaf.ChequeBookID != book.ID {
			t.Fatalf("leaf[%d].ChequeBookID = %v, want %s", i, leaf.ChequeBookID, book.ID)
		}
	}

	// Verify each drafted leaf has 1 'created' event with NULL amount_minor_units.
	var createdEvents int
	if err := h.db.QueryRow(`SELECT COUNT(*) FROM expenses.cheque_events ce JOIN expenses.cheques ch ON ch.id = ce.cheque_id WHERE ch.cheque_book_id = $1 AND ce.kind = 'created' AND ce.amount_minor_units IS NULL`, book.ID).
		Scan(&createdEvents); err != nil {
		t.Fatal(err)
	}
	if createdEvents != 20 {
		t.Fatalf("created events for book leaves = %d, want 20", createdEvents)
	}

	// 3. Overlapping serial ranges within one series and bank are refused with 409.
	for _, overlapReq := range []struct {
		name        string
		bankCode    string
		series      string
		firstSerial int64
		leafCount   int
	}{
		{name: "exact same range", bankCode: "SAMAN", series: "الف/1405", firstSerial: 1001, leafCount: 20},
		{name: "overlap tail", bankCode: "saman", series: " الف/1405 ", firstSerial: 1020, leafCount: 10},
		{name: "overlap head", bankCode: "SAMAN", series: "الف/1405", firstSerial: 995, leafCount: 7},
		{name: "contained inside", bankCode: "SAMAN", series: "الف/1405", firstSerial: 1005, leafCount: 5},
	} {
		t.Run("overlap_"+overlapReq.name, func(t *testing.T) {
			res := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheque-books", fmt.Sprintf(
				`{"money_account_id":%q,"bank_code":%q,"series":%q,"first_serial":%d,"leaf_count":%d}`,
				h.siteABankID, overlapReq.bankCode, overlapReq.series, overlapReq.firstSerial, overlapReq.leafCount,
			))
			requireAPIError(t, res, http.StatusConflict, apierr.ChequeBookSerialOverlap)
		})
	}

	// Adjacent non-overlapping range, different series, and different bank are allowed.
	adjRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheque-books", fmt.Sprintf(
		`{"money_account_id":%q,"bank_code":"SAMAN","series":"الف/1405","first_serial":1021,"leaf_count":10}`,
		h.siteABankID,
	))
	bookAdjacent := decodeChequeJSON[ChequeBook](t, adjRes, http.StatusCreated)
	if bookAdjacent.FirstSerial != 1021 || bookAdjacent.LastSerial != 1030 {
		t.Fatalf("adjacent book = %+v", bookAdjacent)
	}

	diffSeriesRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheque-books", fmt.Sprintf(
		`{"money_account_id":%q,"bank_code":"SAMAN","series":"ب/1405","first_serial":1001,"leaf_count":5}`,
		h.siteABankID,
	))
	bookDiffSeries := decodeChequeJSON[ChequeBook](t, diffSeriesRes, http.StatusCreated)

	// 4. Cancel one leaf using slice 1 transition endpoint with reason -> leaf stays in book with status 'cancelled'.
	leafToCancel := book.Leaves[2]
	cancelLeafRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques/"+leafToCancel.ID+"/transitions",
		`{"kind":"cancel","reason":"برگ مخدوش"}`)
	cancelledLeaf := decodeChequeJSON[Cheque](t, cancelLeafRes, http.StatusOK)
	if cancelledLeaf.Status != ChequeStatusCancelled || cancelledLeaf.ChequeBookID == nil || *cancelledLeaf.ChequeBookID != book.ID {
		t.Fatalf("cancelled leaf = %+v", cancelledLeaf)
	}

	// 5. While book is active, attaching an extra leaf via POST /cheques succeeds.
	extraActiveRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"1099","bank_code":"SAMAN","cheque_book_id":%q,"amount_minor_units":500000,"issue_date":"2026-12-02","due_date":"2026-12-10"}`,
		book.ID,
	))
	extraActiveLeaf := decodeChequeJSON[Cheque](t, extraActiveRes, http.StatusCreated)
	if extraActiveLeaf.ChequeBookID == nil || *extraActiveLeaf.ChequeBookID != book.ID {
		t.Fatalf("extra active leaf = %+v", extraActiveLeaf)
	}

	// 6. Finish book -> existing leaves remain unchanged; new leaves refused with 409; double finish/cancel refused with 409.
	finishRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheque-books/"+book.ID+"/finish", `{"note":"برگ‌ها تمام شد"}`)
	finishedBook := decodeChequeJSON[ChequeBook](t, finishRes, http.StatusOK)
	if finishedBook.Status != ChequeBookStatusFinished || finishedBook.Version != 2 {
		t.Fatalf("finished book = %+v", finishedBook)
	}
	var foundCancelled, foundDrafted int
	for _, lf := range finishedBook.Leaves {
		switch lf.Status {
		case ChequeStatusCancelled:
			foundCancelled++
		case ChequeStatusDrafted:
			foundDrafted++
		}
	}
	if foundCancelled != 1 || foundDrafted != 20 {
		t.Fatalf("after finish leaves cancelled=%d drafted=%d, want 1 and 20", foundCancelled, foundDrafted)
	}

	refuseFinishedLeaf := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"1100","bank_code":"SAMAN","cheque_book_id":%q,"amount_minor_units":500000,"issue_date":"2026-12-02","due_date":"2026-12-10"}`,
		book.ID,
	))
	requireAPIError(t, refuseFinishedLeaf, http.StatusConflict, apierr.ChequeBookClosed)
	requireAPIError(t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheque-books/"+book.ID+"/finish", ""), http.StatusConflict, apierr.ChequeBookInvalidTransition)
	requireAPIError(t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheque-books/"+book.ID+"/cancel", ""), http.StatusConflict, apierr.ChequeBookInvalidTransition)

	// 7. Cancel book -> existing leaves remain unchanged; new leaves refused with 409; double cancel/finish refused with 409.
	cancelBookRes := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheque-books/"+bookDiffSeries.ID+"/cancel", `{"reason":"گم‌شدن دسته‌چک"}`)
	cancelledBook := decodeChequeJSON[ChequeBook](t, cancelBookRes, http.StatusOK)
	if cancelledBook.Status != ChequeBookStatusCancelled || len(cancelledBook.Leaves) != 5 {
		t.Fatalf("cancelled book = %+v", cancelledBook)
	}
	for i, lf := range cancelledBook.Leaves {
		if lf.Status != ChequeStatusDrafted {
			t.Fatalf("cancelled book leaf[%d].Status = %s, want drafted (existing leaves unchanged)", i, lf.Status)
		}
	}
	refuseCancelledLeaf := h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"1006","bank_code":"SAMAN","cheque_book_id":%q,"amount_minor_units":500000,"issue_date":"2026-12-02","due_date":"2026-12-10"}`,
		bookDiffSeries.ID,
	))
	requireAPIError(t, refuseCancelledLeaf, http.StatusConflict, apierr.ChequeBookClosed)
	requireAPIError(t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheque-books/"+bookDiffSeries.ID+"/cancel", ""), http.StatusConflict, apierr.ChequeBookInvalidTransition)
	requireAPIError(t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheque-books/"+bookDiffSeries.ID+"/finish", ""), http.StatusConflict, apierr.ChequeBookInvalidTransition)

	// 8. List filtering by status and money_account_id; GET /:id returns full leaves.
	listRes := h.req(t, "chq-admin", http.MethodGet, fmt.Sprintf("/api/v1/cheque-books?money_account_id=%s&status=active", h.siteABankID), "")
	page := decodeChequeJSON[pagination.Result[ChequeBook]](t, listRes, http.StatusOK)
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != bookAdjacent.ID {
		t.Fatalf("filtered cheque books = %+v, want only %s", page, bookAdjacent.ID)
	}
	getBookRes := h.req(t, "chq-admin", http.MethodGet, "/api/v1/cheque-books/"+book.ID, "")
	gotBook := decodeChequeJSON[ChequeBook](t, getBookRes, http.StatusOK)
	if len(gotBook.Leaves) != 21 {
		t.Fatalf("GET /cheque-books/:id leaves = %d, want 21", len(gotBook.Leaves))
	}
}

func TestChequeBooksCrossOrgIsolationAndSiteScopeContract(t *testing.T) {
	h := setupChequesHarness(t)

	orgACtx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	accessStore := identity.NewPostgresAccessStore(h.db)
	if err := accessStore.CreateRoleDefinition(orgACtx, identity.RoleDefinition{
		Key:         "cheque_book_manager",
		Name:        "Cheque Book Manager",
		Permissions: []authorization.Permission{identity.PermFinanceChequeBooksManage},
	}, "setup"); err != nil {
		t.Fatal(err)
	}
	if _, err := h.db.Exec(`INSERT INTO identity.role_assignments(org_id,subject,role_key,scope_type,scope_id) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`,
		testutil.OrgID, "chq-site-a-bookmgr", "cheque_book_manager", "site", h.siteA.String()); err != nil {
		t.Fatal(err)
	}
	bookMgrTok, err := orbittoken.SignAccessTokenWithOrg(h.signingKey, "test-key", "chq-site-a-bookmgr", testutil.OrgID.String(), time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	h.tokens["chq-site-a-bookmgr"] = bookMgrTok

	// Create books in Org A: Site A, Site B, and Org-level (no site).
	bookSiteA := decodeChequeJSON[ChequeBook](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheque-books", fmt.Sprintf(
		`{"money_account_id":%q,"bank_code":"SAMAN","series":"SA","first_serial":100,"leaf_count":5}`,
		h.siteABankID,
	)), http.StatusCreated)
	bookSiteB := decodeChequeJSON[ChequeBook](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheque-books", fmt.Sprintf(
		`{"money_account_id":%q,"bank_code":"SAMAN","series":"SB","first_serial":100,"leaf_count":5}`,
		h.siteBBankID,
	)), http.StatusCreated)
	bookOrg := decodeChequeJSON[ChequeBook](t, h.req(t, "chq-admin", http.MethodPost, "/api/v1/cheque-books", fmt.Sprintf(
		`{"money_account_id":%q,"bank_code":"SAMAN","series":"ORG","first_serial":100,"leaf_count":5}`,
		h.orgBankID,
	)), http.StatusCreated)

	// Cross-org isolation:
	// - Org B cannot list, get, finish, or cancel Org A's cheque books.
	orgBList := decodeChequeJSON[pagination.Result[ChequeBook]](t,
		h.reqWithToken(t, h.orgBAdminToken, http.MethodGet, "/api/v1/cheque-books", ""), http.StatusOK)
	if orgBList.Total != 0 || len(orgBList.Items) != 0 {
		t.Fatalf("org B saw org A cheque books: %+v", orgBList.Items)
	}
	requireAPIError(t, h.reqWithToken(t, h.orgBAdminToken, http.MethodGet, "/api/v1/cheque-books/"+bookSiteA.ID, ""), http.StatusNotFound, apierr.ChequeBookNotFound)
	requireAPIError(t, h.reqWithToken(t, h.orgBAdminToken, http.MethodPost, "/api/v1/cheque-books/"+bookSiteA.ID+"/finish", ""), http.StatusNotFound, apierr.ChequeBookNotFound)
	requireAPIError(t, h.reqWithToken(t, h.orgBAdminToken, http.MethodPost, "/api/v1/cheque-books/"+bookSiteA.ID+"/cancel", ""), http.StatusNotFound, apierr.ChequeBookNotFound)
	// - Org B cannot create a cheque book on Org A's money account.
	requireAPIError(t, h.reqWithToken(t, h.orgBAdminToken, http.MethodPost, "/api/v1/cheque-books", fmt.Sprintf(
		`{"money_account_id":%q,"bank_code":"SAMAN","series":"SA","first_serial":100,"leaf_count":5}`,
		h.siteABankID,
	)), http.StatusNotFound, apierr.MoneyAccountNotFound)
	// - Org B cannot attach a cheque to Org A's cheque book.
	requireAPIError(t, h.reqWithToken(t, h.orgBAdminToken, http.MethodPost, "/api/v1/cheques", fmt.Sprintf(
		`{"direction":"issued","serial":"999","bank_code":"SAMAN","cheque_book_id":%q,"amount_minor_units":100000,"issue_date":"2026-12-01","due_date":"2026-12-02"}`,
		bookSiteA.ID,
	)), http.StatusNotFound, apierr.ChequeBookNotFound)
	// - Org B CAN create a book with the exact same bank_code, series, and serial range in Org B.
	_ = decodeChequeJSON[ChequeBook](t, h.reqWithToken(t, h.orgBAdminToken, http.MethodPost, "/api/v1/cheque-books", fmt.Sprintf(
		`{"money_account_id":%q,"bank_code":"SAMAN","series":"SA","first_serial":100,"leaf_count":5}`,
		h.orgBBankID,
	)), http.StatusCreated)

	// Site-scope contract:
	// - Site A book manager sees ONLY Site A books, can create/read/finish/cancel Site A books,
	//   can read leaves via implied finance.cheques.read, and is denied (403) on Site B and org-level books.
	bookMgrList := decodeChequeJSON[pagination.Result[ChequeBook]](t,
		h.req(t, "chq-site-a-bookmgr", http.MethodGet, "/api/v1/cheque-books", ""), http.StatusOK)
	if bookMgrList.Total != 1 || len(bookMgrList.Items) != 1 || bookMgrList.Items[0].ID != bookSiteA.ID {
		t.Fatalf("site A book manager list = %+v, want only %s", bookMgrList.Items, bookSiteA.ID)
	}
	for _, forbiddenID := range []string{bookSiteB.ID, bookOrg.ID} {
		requireAPIError(t, h.req(t, "chq-site-a-bookmgr", http.MethodGet, "/api/v1/cheque-books/"+forbiddenID, ""), http.StatusForbidden, apierr.Forbidden)
		requireAPIError(t, h.req(t, "chq-site-a-bookmgr", http.MethodPost, "/api/v1/cheque-books/"+forbiddenID+"/finish", ""), http.StatusForbidden, apierr.Forbidden)
		requireAPIError(t, h.req(t, "chq-site-a-bookmgr", http.MethodPost, "/api/v1/cheque-books/"+forbiddenID+"/cancel", ""), http.StatusForbidden, apierr.Forbidden)
	}
	requireAPIError(t, h.req(t, "chq-site-a-bookmgr", http.MethodPost, "/api/v1/cheque-books", fmt.Sprintf(
		`{"money_account_id":%q,"bank_code":"SAMAN","series":"SB2","first_serial":200,"leaf_count":5}`,
		h.siteBBankID,
	)), http.StatusForbidden, apierr.Forbidden)

	bookSiteA2 := decodeChequeJSON[ChequeBook](t, h.req(t, "chq-site-a-bookmgr", http.MethodPost, "/api/v1/cheque-books", fmt.Sprintf(
		`{"money_account_id":%q,"bank_code":"SAMAN","series":"SA","first_serial":200,"leaf_count":5}`,
		h.siteABankID,
	)), http.StatusCreated)
	_ = decodeChequeJSON[ChequeBook](t, h.req(t, "chq-site-a-bookmgr", http.MethodGet, "/api/v1/cheques/"+bookSiteA2.Leaves[0].ID, ""), http.StatusOK)
	_ = decodeChequeJSON[ChequeBook](t, h.req(t, "chq-site-a-bookmgr", http.MethodPost, "/api/v1/cheque-books/"+bookSiteA2.ID+"/finish", ""), http.StatusOK)

	// Site A manager is also scoped strictly to Site A.
	siteAMgrList := decodeChequeJSON[pagination.Result[ChequeBook]](t,
		h.req(t, "chq-site-a-mgr", http.MethodGet, "/api/v1/cheque-books", ""), http.StatusOK)
	if siteAMgrList.Total != 2 {
		t.Fatalf("site A manager cheque book list total = %d, want 2", siteAMgrList.Total)
	}

	// Permission boundaries:
	// - cashier has no cheque or cheque-book permissions -> 403 on all cheque-book endpoints.
	requireAPIError(t, h.req(t, "chq-cashier", http.MethodGet, "/api/v1/cheque-books", ""), http.StatusForbidden, apierr.Forbidden)
	requireAPIError(t, h.req(t, "chq-cashier", http.MethodGet, "/api/v1/cheque-books/"+bookSiteA.ID, ""), http.StatusForbidden, apierr.Forbidden)
	requireAPIError(t, h.req(t, "chq-cashier", http.MethodPost, "/api/v1/cheque-books", fmt.Sprintf(
		`{"money_account_id":%q,"bank_code":"SAMAN","series":"C1","first_serial":1,"leaf_count":5}`,
		h.siteABankID,
	)), http.StatusForbidden, apierr.Forbidden)

	// - cheque_reader and cheque_writer can read Site A books, but cannot create/finish/cancel books (403).
	for _, who := range []string{"chq-site-a-reader", "chq-site-a-writer"} {
		_ = decodeChequeJSON[ChequeBook](t, h.req(t, who, http.MethodGet, "/api/v1/cheque-books/"+bookSiteA.ID, ""), http.StatusOK)
		requireAPIError(t, h.req(t, who, http.MethodPost, "/api/v1/cheque-books", fmt.Sprintf(
			`{"money_account_id":%q,"bank_code":"SAMAN","series":"NOPE","first_serial":1,"leaf_count":5}`,
			h.siteABankID,
		)), http.StatusForbidden, apierr.Forbidden)
		requireAPIError(t, h.req(t, who, http.MethodPost, "/api/v1/cheque-books/"+bookSiteA.ID+"/finish", ""), http.StatusForbidden, apierr.Forbidden)
		requireAPIError(t, h.req(t, who, http.MethodPost, "/api/v1/cheque-books/"+bookSiteA.ID+"/cancel", ""), http.StatusForbidden, apierr.Forbidden)
	}
}
