package expenses

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
)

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
