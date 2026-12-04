package app_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/app"
)

// TestPeopleStateNeedsPayrollReadBesidesManage runs the People document route
// through the real authorizer. The document holds every employee's pay, so a
// custom role with people.manage and no people.payroll.read neither reads nor
// saves it, while a role with both does (#653).
func TestPeopleStateNeedsPayrollReadBesidesManage(t *testing.T) {
	s := newModeServer(t, app.ModeAll)
	const path = "/api/v1/people/state"
	const firstSave = `{"version":0,"state":{"schemaVersion":1,"employees":[{"id":"emp-1","name":"Ali Rezaei","baseWageToman":35000000}],"categories":[],"evaluations":[]}}`

	manager := tokenWithPermissions(t, s, "state-manager", "people.manage")
	if raw := mustCall(t, s, manager, http.MethodGet, path, "", http.StatusForbidden); strings.Contains(raw, "Ali Rezaei") {
		t.Fatalf("people.manage without people.payroll.read read the document: %s", raw)
	}
	mustCall(t, s, manager, http.MethodPut, path, firstSave, http.StatusForbidden)

	payroll := tokenWithPermissions(t, s, "state-payroll", "people.manage", "people.payroll.read")
	mustCall(t, s, payroll, http.MethodPut, path, firstSave, http.StatusOK)
	raw := mustCall(t, s, payroll, http.MethodGet, path, "", http.StatusOK)
	if !strings.Contains(raw, "Ali Rezaei") || !strings.Contains(raw, `"version":1`) {
		t.Fatalf("payroll reader did not get the saved document: %s", raw)
	}

	// The refused save changed nothing: the stored version is still 1.
	mustCall(t, s, manager, http.MethodPut, path, `{"version":1,"state":{"schemaVersion":1,"employees":[],"categories":[],"evaluations":[]}}`, http.StatusForbidden)
	if raw := mustCall(t, s, payroll, http.MethodGet, path, "", http.StatusOK); !strings.Contains(raw, "Ali Rezaei") {
		t.Fatalf("a refused save changed the document: %s", raw)
	}
}
