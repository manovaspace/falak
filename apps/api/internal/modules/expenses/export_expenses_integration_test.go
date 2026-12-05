package expenses

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
)

// TestExpenseExportKeysetBatchesKeepEveryRow forces one row per
// keyset page and checks that the CSV still holds every expense once, in the
// purchase_at DESC, id DESC order.
func TestExpenseExportKeysetBatchesKeepEveryRow(t *testing.T) {
	server := newExpenseTestServer(t)
	contents := []byte("%PDF-1.7\nexport-batch")
	for _, title := range []string{"batch one", "batch two", "batch three"} {
		response := server.upload(t, expenseFields(title, "2026-10-11T06:00:00+03:30", "note"), "batch.pdf", contents)
		if response.StatusCode != fiber.StatusCreated {
			t.Fatalf("upload %q status = %d", title, response.StatusCode)
		}
	}

	previous := expenseExportBatchSize
	expenseExportBatchSize = 1
	t.Cleanup(func() { expenseExportBatchSize = previous })

	csvResponse := server.request(t, http.MethodGet, "/api/v1/expenses/export.csv", "", "")
	if csvResponse.StatusCode != fiber.StatusOK {
		t.Fatalf("CSV status = %d", csvResponse.StatusCode)
	}
	rows, err := csv.NewReader(csvResponse.Body).ReadAll()
	_ = csvResponse.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 4 {
		t.Fatalf("CSV has %d rows, want header plus three expenses", len(rows))
	}
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		if seen[row[0]] {
			t.Fatalf("CSV repeats expense %s", row[0])
		}
		seen[row[0]] = true
	}

	// All three share one purchase_at, so the export order is the id tie-breaker:
	// id DESC. The list shows the same expenses, so the ID sets must match.
	for i := 1; i < len(rows)-1; i++ {
		if rows[i][0] <= rows[i+1][0] {
			t.Fatalf("CSV rows %d and %d are out of id DESC order: %s, %s", i, i+1, rows[i][0], rows[i+1][0])
		}
	}
	listResponse := server.request(t, http.MethodGet, "/api/v1/expenses?page_size=10", "", "")
	var page struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if listResponse.StatusCode != fiber.StatusOK {
		t.Fatalf("list status = %d", listResponse.StatusCode)
	}
	if err := json.NewDecoder(listResponse.Body).Decode(&page); err != nil {
		t.Fatal(err)
	}
	_ = listResponse.Body.Close()
	if len(page.Items) != 3 {
		t.Fatalf("list has %d items, want 3", len(page.Items))
	}
	for _, item := range page.Items {
		if !seen[item.ID] {
			t.Fatalf("list expense %s is missing from the CSV", item.ID)
		}
	}
}

// TestExpenseExportMatchesListFilters checks that the export returns the same
// expense IDs as the list for each filter the list accepts.
func TestExpenseExportMatchesListFilters(t *testing.T) {
	server := newExpenseTestServer(t)
	contents := []byte("%PDF-1.7\nexport-parity")
	for _, title := range []string{"paper towels", "paper flour", "oil"} {
		response := server.upload(t, expenseFields(title, "2026-10-12T06:00:00+03:30", "ordinary"), "parity.pdf", contents)
		if response.StatusCode != fiber.StatusCreated {
			t.Fatalf("upload %q status = %d", title, response.StatusCode)
		}
	}
	queries := []string{
		"",
		"q=paper",
		"q=flour",
		"status=unpaid",
		"status=overdue",
		"status=paid",
		"category_id=c1111111-1111-1111-1111-111111111111",
		"from=2026-10-12&to=2026-10-12",
	}
	for _, query := range queries {
		listed := expenseIDsFromList(t, server, query)
		exported := expenseIDsFromCSV(t, server, query)
		if len(listed) != len(exported) {
			t.Fatalf("query %q: list has %d expenses, export has %d", query, len(listed), len(exported))
		}
		for _, id := range listed {
			if !exported[id] {
				t.Fatalf("query %q: list expense %s is missing from the export", query, id)
			}
		}
	}
}

func expenseIDsFromList(t *testing.T, server expenseTestServer, query string) []string {
	t.Helper()
	path := "/api/v1/expenses?page_size=100"
	if query != "" {
		path += "&" + query
	}
	response := server.request(t, http.MethodGet, path, "", "")
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != fiber.StatusOK {
		t.Fatalf("list %q status = %d", query, response.StatusCode)
	}
	var page struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.NewDecoder(response.Body).Decode(&page); err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, len(page.Items))
	for _, item := range page.Items {
		ids = append(ids, item.ID)
	}
	return ids
}

func expenseIDsFromCSV(t *testing.T, server expenseTestServer, query string) map[string]bool {
	t.Helper()
	path := "/api/v1/expenses/export.csv"
	if query != "" {
		path += "?" + query
	}
	response := server.request(t, http.MethodGet, path, "", "")
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != fiber.StatusOK {
		t.Fatalf("export %q status = %d", query, response.StatusCode)
	}
	rows, err := csv.NewReader(response.Body).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	ids := make(map[string]bool, len(rows))
	for _, row := range rows[1:] {
		ids[row[0]] = true
	}
	return ids
}
