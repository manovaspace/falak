package app_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func ptrText(s string) *string { return &s }

// TestReceiveOnlyUserSeesNamesWithoutIdentifiersOrPrices: a principal whose only
// grant is inventory write on one location lists suppliers and receives a batch
// that names a supplier with identifiers and payment details. The raw bodies carry
// the supplier name and nothing else of the supplier record (criterion of #621).
func TestReceiveOnlyUserSeesNamesWithoutIdentifiersOrPrices(t *testing.T) {
	for _, wiring := range apiModeWirings() {
		t.Run(wiring.name, func(t *testing.T) {
			mode := wiring.open(t)
			ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
			const supplierName = "مرغ‌فروشی امین"
			const nationalCode = "0012345678"
			const economicCode = "411122233344"
			const iban = "IR820540102680020817909002"
			// Uppercase, so the substring check cannot match a lowercase UUID in the body.
			const bankCode = "BNKX"
			const holder = "محمد امین"
			supplier, err := parties.NewPostgresStore(mode.inventory.db).CreateParty(ctx, parties.CreatePartyInput{
				Kind: parties.KindOrganization, DisplayName: supplierName, LegalName: ptrText("شرکت امین"),
				NationalCode: ptrText(nationalCode), EconomicCode: ptrText(economicCode),
				Mobile: ptrText("09120000000"), Email: ptrText("amin@example.test"),
				ActorSubject: "actor", Roles: []parties.RoleInput{{Role: parties.RoleSupplier}},
				PaymentDetails: []parties.PaymentDetailInput{{
					Kind: parties.PaymentKindIBAN, Value: iban, BankCode: ptrText(bankCode), HolderName: ptrText(holder),
					IsDefault: true, ActorSubject: "actor",
				}},
			})
			if err != nil {
				t.Fatalf("create supplier: %v", err)
			}
			itemID := createScopedItem(t, mode.inventory)
			location := createModeLocation(t, mode.inventory, "RCV-"+uuid.NewString()[:8])

			raw := mode.identity.request(t, http.MethodPost, "/api/v1/iam/roles",
				`{"key":"receive_only","name":"Receive Only","permissions":["inventory.receive"],"reason":"receive-only test"}`,
				"application/json")
			expectReceiveOnly(t, raw, fiber.StatusCreated, "create receive_only role")
			token := signModeToken(t, mode, "receive-only-staff")
			assignScopedRole(t, mode, "receive-only-staff", "receive_only", location.ID)

			forbidden := []string{nationalCode, economicCode, iban, bankCode, holder, "09120000000", "amin@example.test",
				"national_code", "economic_code", "payment_details", "bank_code", "holder_name", "iban", "mobile", "email",
				"price", "cost"}
			check := func(label string, body []byte) {
				t.Helper()
				for _, bad := range forbidden {
					if strings.Contains(string(body), bad) {
						t.Fatalf("%s leaks %q: %s", label, bad, body)
					}
				}
			}

			picker := mode.inventory.requestAs(t, token, http.MethodGet, "/api/v1/inventory/suppliers?q=%D8%A7%D9%85%DB%8C%D9%86", "", "")
			pickerBody := readBody(t, picker, fiber.StatusOK, "supplier picker")
			if !strings.Contains(string(pickerBody), supplierName) || !strings.Contains(string(pickerBody), supplier.ID.String()) {
				t.Fatalf("supplier picker = %s, want the supplier name and id", pickerBody)
			}
			check("supplier picker", pickerBody)

			batch := fmt.Sprintf(`{"request_id":%q,"action":"receive","invoice_later":true,"supplier_party_id":%q,"entries":[{"item_id":%q,"location_id":%q,"quantity":4}]}`,
				uuid.NewString(), supplier.ID.String(), itemID.String(), location.ID.String())
			received := mode.inventory.requestAs(t, token, http.MethodPost, "/api/v1/movements/batches", batch, "application/json")
			receiveBody := readBody(t, received, fiber.StatusCreated, "receive with supplier")
			if !strings.Contains(string(receiveBody), supplierName) {
				t.Fatalf("receive response = %s, want the supplier name", receiveBody)
			}
			check("receive response", receiveBody)
		})
	}
}

// TestWriteOnlyUserCannotReceive: inventory.write alone no longer receives. The
// supplier picker and a receive batch both need inventory.receive, and the
// refusal names it.
func TestWriteOnlyUserCannotReceive(t *testing.T) {
	for _, wiring := range apiModeWirings() {
		t.Run(wiring.name, func(t *testing.T) {
			mode := wiring.open(t)
			itemID := createScopedItem(t, mode.inventory)
			location := createModeLocation(t, mode.inventory, "RCW-"+uuid.NewString()[:8])

			raw := mode.identity.request(t, http.MethodPost, "/api/v1/iam/roles",
				`{"key":"write_only","name":"Write Only","permissions":["inventory.write"],"reason":"write-only test"}`,
				"application/json")
			expectReceiveOnly(t, raw, fiber.StatusCreated, "create write_only role")
			token := signModeToken(t, mode, "write-only-staff")
			assignScopedRole(t, mode, "write-only-staff", "write_only", location.ID)

			picker := mode.inventory.requestAs(t, token, http.MethodGet, "/api/v1/inventory/suppliers", "", "")
			expectMissingReceive(t, picker, "supplier picker")

			batch := fmt.Sprintf(`{"request_id":%q,"action":"receive","entries":[{"item_id":%q,"location_id":%q,"quantity":4}]}`,
				uuid.NewString(), itemID.String(), location.ID.String())
			received := mode.inventory.requestAs(t, token, http.MethodPost, "/api/v1/movements/batches", batch, "application/json")
			expectMissingReceive(t, received, "receive batch")
		})
	}
}

func expectMissingReceive(t *testing.T, response *http.Response, label string) {
	t.Helper()
	body := readBody(t, response, fiber.StatusForbidden, label)
	if !strings.Contains(string(body), "inventory.receive") {
		t.Fatalf("%s forbidden body = %s, want missing permission inventory.receive", label, body)
	}
}

func expectReceiveOnly(t *testing.T, response *http.Response, want int, label string) {
	t.Helper()
	_ = readBody(t, response, want, label)
}

func readBody(t *testing.T, response *http.Response, want int, label string) []byte {
	t.Helper()
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != want {
		t.Fatalf("%s status = %d, want %d, body = %s", label, response.StatusCode, want, body)
	}
	return body
}
