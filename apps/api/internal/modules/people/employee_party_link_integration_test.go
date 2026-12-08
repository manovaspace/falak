package people

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// forgedPartyID is an id no link holds. A save that stores it would show up in
// the next read.
const forgedPartyID = "00000000-0000-4000-8000-00000000f0f0"

// peopleReadPermissions are the two keys the People state route needs.
var peopleReadPermissions = []authorization.Permission{identity.PermPeopleManage, identity.PermPeoplePayrollRead}

// partyLinkApp mounts the real People routes behind the real permission
// middleware for one organization, with the store as state, payslip and
// advance port. Only the held permissions pass.
func partyLinkApp(t *testing.T, store *Store, org uuid.UUID, held ...authorization.Permission) *fiber.App {
	t.Helper()
	granted := make(map[authorization.Permission]bool, len(held))
	for _, permission := range held {
		granted[permission] = true
	}
	auth := identity.Authenticator{
		Verifier:    gateVerifier{subject: "caller", org: org.String()},
		Repository:  identity.Repository{Roles: gateRoles{}},
		Authorizer:  gateChecker{held: granted},
		FallbackOrg: org,
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	Handler{Store: store, Payslips: store, PaymentGate: allowAllGate{}, Auth: auth}.RegisterRoutes(app.Group("/api/v1"))
	return app
}

// stateEmployeesByID decodes the employees of a People state response body by id.
func stateEmployeesByID(t *testing.T, body string) map[string]map[string]any {
	t.Helper()
	var response struct {
		State struct {
			Employees []map[string]any `json:"employees"`
		} `json:"state"`
	}
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatalf("decode state response: %v: %s", err, body)
	}
	out := make(map[string]map[string]any, len(response.State.Employees))
	for _, employee := range response.State.Employees {
		id, _ := employee["id"].(string)
		out[id] = employee
	}
	return out
}

// storedLink reads the party and engagement the link table holds for one employee.
func storedLink(t *testing.T, store *Store, org uuid.UUID, employeeID string) (string, string) {
	t.Helper()
	var party, engagement string
	if err := store.db.QueryRow(`SELECT party_id::text, engagement_id::text FROM people.employee_parties WHERE org_id = $1 AND employee_id = $2`, org, employeeID).Scan(&party, &engagement); err != nil {
		t.Fatalf("link of %s: %v", employeeID, err)
	}
	return party, engagement
}

func TestStateCarriesPartyAndEngagementForEachEmployee(t *testing.T) {
	store := openStore(t)
	org := uuid.New()
	if _, err := store.Put(orgCtx(org), 0, []byte(validDoc), "manager-1"); err != nil {
		t.Fatal(err)
	}
	status, body := payslipRequest(t, partyLinkApp(t, store, org, peopleReadPermissions...), http.MethodGet, "/api/v1/people/state", "")
	if status != http.StatusOK {
		t.Fatalf("GET state = %d %s", status, body)
	}
	employees := stateEmployeesByID(t, body)
	for _, id := range []string{"emp-1", "emp-2"} {
		party, engagement := storedLink(t, store, org, id)
		got := employees[id]
		if got["party_id"] != party || got["engagement_id"] != engagement {
			t.Fatalf("%s: party_id %v engagement_id %v, want %s and %s", id, got["party_id"], got["engagement_id"], party, engagement)
		}
	}
	if employees["emp-1"]["name"] != "Ahmad" || employees["emp-1"]["subject"] != "orbit-user-1" {
		t.Fatalf("existing employee fields changed: %v", employees["emp-1"])
	}
}

func TestStateGivesNullLinkFieldsToAnEmployeeSavedBeforeTheLink(t *testing.T) {
	store := openStore(t)
	org := uuid.New()
	if _, err := store.Put(orgCtx(org), 0, []byte(validDoc), "manager-1"); err != nil {
		t.Fatal(err)
	}
	// An employee saved before the link existed has no link row.
	if _, err := store.db.Exec(`DELETE FROM people.employee_parties WHERE org_id = $1 AND employee_id = $2`, org, "emp-2"); err != nil {
		t.Fatal(err)
	}
	status, body := payslipRequest(t, partyLinkApp(t, store, org, peopleReadPermissions...), http.MethodGet, "/api/v1/people/state", "")
	if status != http.StatusOK {
		t.Fatalf("GET state = %d %s", status, body)
	}
	employees := stateEmployeesByID(t, body)
	for _, key := range []string{"party_id", "engagement_id"} {
		value, present := employees["emp-2"][key]
		if !present || value != nil {
			t.Fatalf("emp-2 %s = %v (present %v), want null", key, value, present)
		}
	}
	party, _ := storedLink(t, store, org, "emp-1")
	if employees["emp-1"]["party_id"] != party {
		t.Fatalf("emp-1 party_id = %v, want %s", employees["emp-1"]["party_id"], party)
	}
}

func TestStateLinkFieldsAreReadOnlyOnSave(t *testing.T) {
	store := openStore(t)
	org := uuid.New()
	saved, err := store.Put(orgCtx(org), 0, []byte(validDoc), "manager-1")
	if err != nil {
		t.Fatal(err)
	}
	app := partyLinkApp(t, store, org, peopleReadPermissions...)
	status, body := payslipRequest(t, app, http.MethodGet, "/api/v1/people/state", "")
	if status != http.StatusOK {
		t.Fatalf("GET state = %d %s", status, body)
	}
	// The client writes back what it read, with the link fields forged.
	var response struct {
		State map[string]any `json:"state"`
	}
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatal(err)
	}
	document := response.State
	for _, item := range document["employees"].([]any) {
		employee := item.(map[string]any)
		employee["party_id"] = forgedPartyID
		employee["engagement_id"] = forgedPartyID
	}
	forged, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	put := fmt.Sprintf(`{"version":%d,"state":%s}`, saved.Version, forged)
	status, saveBody := payslipRequest(t, app, http.MethodPut, "/api/v1/people/state", put)
	if status != http.StatusOK {
		t.Fatalf("PUT state = %d %s", status, saveBody)
	}
	for _, id := range []string{"emp-1", "emp-2"} {
		party, engagement := storedLink(t, store, org, id)
		got := stateEmployeesByID(t, saveBody)[id]
		if got["party_id"] != party || got["engagement_id"] != engagement {
			t.Fatalf("PUT response for %s: party_id %v engagement_id %v, want %s and %s", id, got["party_id"], got["engagement_id"], party, engagement)
		}
	}
	if count := countRows(t, store, `SELECT count(*) FROM people.org_state WHERE org_id = $1 AND state::text LIKE '%party_id%'`, org); count != 0 {
		t.Fatalf("a forged link field was stored in the document: %d rows", count)
	}
	if count := countRows(t, store, `SELECT count(*) FROM people.org_state WHERE org_id = $1 AND state::text LIKE '%' || $2 || '%'`, org, forgedPartyID); count != 0 {
		t.Fatalf("the forged id was stored: %d rows", count)
	}
	status, again := payslipRequest(t, app, http.MethodGet, "/api/v1/people/state", "")
	if status != http.StatusOK {
		t.Fatalf("GET after save = %d %s", status, again)
	}
	for _, id := range []string{"emp-1", "emp-2"} {
		party, engagement := storedLink(t, store, org, id)
		got := stateEmployeesByID(t, again)[id]
		if got["party_id"] != party || got["engagement_id"] != engagement {
			t.Fatalf("GET after forged save for %s: party_id %v engagement_id %v, want %s and %s", id, got["party_id"], got["engagement_id"], party, engagement)
		}
	}
}

func TestStateKeepsEveryOtherFieldOfTheDocument(t *testing.T) {
	store := openStore(t)
	org := uuid.New()
	stored := demoRawDocument(t)
	if _, err := store.Put(orgCtx(org), 0, stored, "manager-1"); err != nil {
		t.Fatal(err)
	}
	status, body := payslipRequest(t, partyLinkApp(t, store, org, peopleReadPermissions...), http.MethodGet, "/api/v1/people/state", "")
	if status != http.StatusOK {
		t.Fatalf("GET state = %d %s", status, body)
	}
	var response struct {
		State json.RawMessage `json:"state"`
	}
	if err := json.Unmarshal([]byte(body), &response); err != nil {
		t.Fatal(err)
	}
	var got, want map[string]any
	if err := json.Unmarshal(response.State, &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(stored, &want); err != nil {
		t.Fatal(err)
	}
	for _, item := range got["employees"].([]any) {
		employee := item.(map[string]any)
		for _, key := range []string{"party_id", "engagement_id"} {
			if _, present := employee[key]; !present {
				t.Fatalf("employee %v has no %s", employee["id"], key)
			}
			delete(employee, key)
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("the state response changed a field other than the link fields")
	}
}
