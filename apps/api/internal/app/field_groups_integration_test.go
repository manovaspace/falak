package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestCapabilitiesFieldsMatchSerializerPerDefaultRole verifies across every
// default role that GET /api/v1/me/capabilities `fields` matches what the
// inventory, parties, and expenses serializers return.
func TestCapabilitiesFieldsMatchSerializerPerDefaultRole(t *testing.T) {
	mode := newAllAPIMode(t)
	server := mode.identity
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	// 1. Seed inventory item with cost field.
	catID := uuid.New()
	if _, err := server.db.ExecContext(ctx, `INSERT INTO inventory.categories (id,slug,name_fa,name_en,icon,sort_order,path,depth,is_active,org_id)
		VALUES ($1,'fg_cat','دسته تست','FG Cat','package',0,text2ltree('fg_cat'),0,TRUE,$2)`, catID, testutil.OrgID); err != nil {
		t.Fatal(err)
	}
	cfgResp := server.requestAs(t, server.token, http.MethodPut, "/api/v1/inventory/field-config",
		`{"fields":[{"key":"supplier_price","label":"Supplier Price","type":"number"},{"key":"sku_note","label":"Note","type":"string"}]}`, "application/json")
	if cfgResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(cfgResp.Body)
		t.Fatalf("save inventory field-config = %d, body = %s", cfgResp.StatusCode, body)
	}
	_ = cfgResp.Body.Close()
	itemResp := server.requestAs(t, server.token, http.MethodPost, "/api/v1/items",
		fmt.Sprintf(`{"category_id":%q,"sku":"FG-ITEM-1","name_fa":"کالا","unit":"kg","min_threshold":1,"storage_requirement":"ambient","extras":{"supplier_price":500000,"sku_note":"ok"}}`, catID), "application/json")
	if itemResp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(itemResp.Body)
		t.Fatalf("create item = %d, body = %s", itemResp.StatusCode, body)
	}
	var item models.Item
	_ = json.NewDecoder(itemResp.Body).Decode(&item)
	_ = itemResp.Body.Close()

	// 2. Seed party with national_code, card, iban.
	partyResp := server.requestAs(t, server.token, http.MethodPost, "/api/v1/parties",
		`{"kind":"person","display_name":"FG Person","national_code":"0012345678","roles":[{"role":"staff"}]}`, "application/json")
	if partyResp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(partyResp.Body)
		t.Fatalf("create party = %d, body = %s", partyResp.StatusCode, body)
	}
	var party parties.Party
	_ = json.NewDecoder(partyResp.Body).Decode(&party)
	_ = partyResp.Body.Close()
	for _, pd := range []string{
		`{"kind":"card","value":"6037991122334321"}`,
		`{"kind":"iban","value":"IR820540102680020817909876"}`,
	} {
		pdResp := server.requestAs(t, server.token, http.MethodPost, fmt.Sprintf("/api/v1/parties/%s/payment-details", party.ID), pd, "application/json")
		if pdResp.StatusCode != http.StatusCreated {
			body, _ := io.ReadAll(pdResp.Body)
			t.Fatalf("add payment detail = %d, body = %s", pdResp.StatusCode, body)
		}
		_ = pdResp.Body.Close()
	}

	// 3. Seed payroll-sourced expense.
	var expCatID uuid.UUID
	if err := server.db.QueryRowContext(ctx, `SELECT id FROM expenses.expense_categories WHERE org_id=$1 LIMIT 1`, testutil.OrgID).Scan(&expCatID); err != nil {
		t.Fatal(err)
	}
	payrollExpenseID := uuid.New()
	if _, err := server.db.ExecContext(ctx, `
		INSERT INTO expenses.expenses (
			id, org_id, type, title, category_id, currency_code, denomination_code, entered_amount, amount_minor_units,
			notes, purchase_at, extras, source_module, source_type, source_id, source_version,
			uploader_subject, version, record_status, posted_at
		) VALUES (
			$1, $2, 'out', 'Payroll March - Ali', $3, 'IRR', 'toman', 48000000, 48000000,
			'Salary note', NOW(), $4::jsonb, 'people', 'payroll_run', $5, '1',
			'payroll-bot', 1, 'posted', NOW()
		)`, payrollExpenseID, testutil.OrgID, expCatID,
		`{"source_module":"people","salary":"48000000","person_name":"Ali","iban":"IR820540102680020817909876"}`,
		uuid.NewString(),
	); err != nil {
		t.Fatal(err)
	}

	accessStore := identity.NewPostgresAccessStore(server.db)
	defaultRoles := []string{
		string(identity.RoleDeveloper),
		string(identity.RoleOwner),
		string(identity.RoleAdmin),
		string(identity.RoleSiteManager),
		string(identity.RoleAccountant),
		string(identity.RoleCashier),
		string(identity.RoleSupervisor),
		string(identity.RoleStaff),
	}

	for _, roleKey := range defaultRoles {
		t.Run(roleKey, func(t *testing.T) {
			sub := "fg-role-" + roleKey
			if err := accessStore.TouchSubject(ctx, sub); err != nil {
				t.Fatal(err)
			}
			if _, err := accessStore.CreateRoleAssignmentEntry(ctx, identity.CreateRoleAssignmentInput{
				Subject: sub, Role: roleKey, ActorSubject: "fixture",
			}); err != nil {
				t.Fatal(err)
			}
			tok := signModeToken(t, mode, sub)

			capResp := server.requestAs(t, tok, http.MethodGet, "/api/v1/me/capabilities", "", "")
			if capResp.StatusCode != http.StatusOK {
				t.Fatalf("capabilities = %d", capResp.StatusCode)
			}
			var manifest identity.CapabilityManifest
			_ = json.NewDecoder(capResp.Body).Decode(&manifest)
			_ = capResp.Body.Close()

			// Inventory serializer parity
			if _, hasCatalogRead := manifest.Permissions[string(identity.PermInventoryCatalogRead)]; hasCatalogRead {
				getResp := server.requestAs(t, tok, http.MethodGet, "/api/v1/items/"+item.ID.String(), "", "")
				if getResp.StatusCode != http.StatusOK {
					t.Fatalf("GET /items/:id = %d", getResp.StatusCode)
				}
				var gotItem models.Item
				_ = json.NewDecoder(getResp.Body).Decode(&gotItem)
				_ = getResp.Body.Close()

				_, hasPrice := gotItem.Extras["supplier_price"]
				if manifest.Fields["inventory.items.cost"] == identity.FieldStateHidden && hasPrice {
					t.Fatalf("manifest says hidden, serializer exposed supplier_price: %+v", gotItem.Extras)
				}
				if manifest.Fields["inventory.items.cost"] != identity.FieldStateHidden && !hasPrice {
					t.Fatalf("manifest says %s, serializer omitted supplier_price: %+v", manifest.Fields["inventory.items.cost"], gotItem.Extras)
				}
			}

			// Parties serializer parity
			if _, hasPartiesRead := manifest.Permissions[string(identity.PermPartiesRead)]; hasPartiesRead {
				pResp := server.requestAs(t, tok, http.MethodGet, "/api/v1/parties/"+party.ID.String(), "", "")
				if pResp.StatusCode != http.StatusOK {
					t.Fatalf("GET /parties/:id = %d", pResp.StatusCode)
				}
				var gotParty parties.Party
				_ = json.NewDecoder(pResp.Body).Decode(&gotParty)
				_ = pResp.Body.Close()

				switch manifest.Fields["parties.national_code"] {
				case identity.FieldStateMasked:
					if gotParty.NationalCode == nil || *gotParty.NationalCode != "****5678" {
						t.Fatalf("manifest says masked, got national_code=%v", gotParty.NationalCode)
					}
					for _, pd := range gotParty.PaymentDetails {
						if pd.Kind == parties.PaymentKindCard && pd.Value != "****4321" {
							t.Fatalf("manifest says masked, got card=%q", pd.Value)
						}
						if pd.Kind == parties.PaymentKindIBAN && pd.Value != "****9876" {
							t.Fatalf("manifest says masked, got iban=%q", pd.Value)
						}
					}
				case identity.FieldStateEditable, identity.FieldStateReadOnly:
					if gotParty.NationalCode == nil || *gotParty.NationalCode != "0012345678" {
						t.Fatalf("manifest says %s, got national_code=%v", manifest.Fields["parties.national_code"], gotParty.NationalCode)
					}
					for _, pd := range gotParty.PaymentDetails {
						if pd.Kind == parties.PaymentKindCard && pd.Value != "6037991122334321" {
							t.Fatalf("manifest says %s, got card=%q", manifest.Fields["parties.card_number"], pd.Value)
						}
						if pd.Kind == parties.PaymentKindIBAN && pd.Value != "IR820540102680020817909876" {
							t.Fatalf("manifest says %s, got iban=%q", manifest.Fields["parties.iban"], pd.Value)
						}
					}
				}
			}

			// Finance payroll entries serializer parity
			if _, hasEntriesRead := manifest.Permissions[string(identity.PermFinanceEntriesRead)]; hasEntriesRead {
				eResp := server.requestAs(t, tok, http.MethodGet, "/api/v1/expenses/"+payrollExpenseID.String(), "", "")
				if eResp.StatusCode != http.StatusOK {
					t.Fatalf("GET /expenses/:id = %d", eResp.StatusCode)
				}
				var gotExp expenses.Expense
				_ = json.NewDecoder(eResp.Body).Decode(&gotExp)
				_ = eResp.Body.Close()

				switch manifest.Fields["finance.payroll_entries"] {
				case identity.FieldStateHidden:
					if gotExp.AmountMinorUnits != revisions.RedactedPlaceholder || gotExp.Extras["salary"] != revisions.RedactedPlaceholder {
						t.Fatalf("manifest says hidden, got unmasked payroll expense: amount=%s extras=%+v", gotExp.AmountMinorUnits, gotExp.Extras)
					}
				case identity.FieldStateEditable, identity.FieldStateReadOnly:
					if gotExp.AmountMinorUnits != "48000000" || gotExp.Extras["salary"] != "48000000" {
						t.Fatalf("manifest says %s, got masked payroll expense: amount=%s extras=%+v", manifest.Fields["finance.payroll_entries"], gotExp.AmountMinorUnits, gotExp.Extras)
					}
				}
			}
		})
	}
}
