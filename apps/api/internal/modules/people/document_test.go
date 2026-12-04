package people

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

const validDoc = `{"schemaVersion":1,"employees":[{"id":"emp-1","name":"Ahmad","subject":"orbit-user-1"},{"id":"emp-2","name":"Sara"}],"categories":[],"evaluations":[]}`

func TestValidateAcceptsAWellFormedDocument(t *testing.T) {
	if err := Validate([]byte(validDoc)); err != nil {
		t.Fatalf("Validate = %v", err)
	}
	empty := `{"schemaVersion":1,"employees":[],"categories":[],"evaluations":[]}`
	if err := Validate([]byte(empty)); err != nil {
		t.Fatalf("empty document: %v", err)
	}
}

func TestValidateRefusesWhatTheServerCannotRelyOn(t *testing.T) {
	big := `{"schemaVersion":1,"employees":[` + strings.Repeat(`{"id":"e","name":"n"},`, 10) + `{"id":"x","name":"n","pad":"` + strings.Repeat("a", MaxDocumentBytes) + `"}],"categories":[],"evaluations":[]}`
	tooMany := `{"schemaVersion":1,"employees":[` + strings.TrimSuffix(func() string {
		var b strings.Builder
		for i := 0; i <= maxEmployees; i++ {
			fmt.Fprintf(&b, `{"id":"e%d","name":"n"},`, i)
		}
		return b.String()
	}(), ",") + `],"categories":[],"evaluations":[]}`

	tests := map[string]string{
		"empty":                           "",
		"not json":                        "nope",
		"array":                           `[]`,
		"trailing data":                   validDoc + ` {}`,
		"missing version":                 `{"employees":[],"categories":[],"evaluations":[]}`,
		"wrong version":                   `{"schemaVersion":2,"employees":[],"categories":[],"evaluations":[]}`,
		"missing employees":               `{"schemaVersion":1,"categories":[],"evaluations":[]}`,
		"missing categories":              `{"schemaVersion":1,"employees":[],"evaluations":[]}`,
		"missing evaluations":             `{"schemaVersion":1,"employees":[],"categories":[]}`,
		"employees not a list":            `{"schemaVersion":1,"employees":{},"categories":[],"evaluations":[]}`,
		"employee not object":             `{"schemaVersion":1,"employees":["x"],"categories":[],"evaluations":[]}`,
		"no employee id":                  `{"schemaVersion":1,"employees":[{"name":"n"}],"categories":[],"evaluations":[]}`,
		"blank employee id":               `{"schemaVersion":1,"employees":[{"id":"  ","name":"n"}],"categories":[],"evaluations":[]}`,
		"long employee id":                `{"schemaVersion":1,"employees":[{"id":"` + strings.Repeat("a", 65) + `","name":"n"}],"categories":[],"evaluations":[]}`,
		"duplicate id":                    `{"schemaVersion":1,"employees":[{"id":"a","name":"n"},{"id":"a","name":"m"}],"categories":[],"evaluations":[]}`,
		"no name":                         `{"schemaVersion":1,"employees":[{"id":"a","name":" "}],"categories":[],"evaluations":[]}`,
		"blank subject":                   `{"schemaVersion":1,"employees":[{"id":"a","name":"n","subject":"  "}],"categories":[],"evaluations":[]}`,
		"long subject":                    `{"schemaVersion":1,"employees":[{"id":"a","name":"n","subject":"` + strings.Repeat("s", 129) + `"}],"categories":[],"evaluations":[]}`,
		"subject not string":              `{"schemaVersion":1,"employees":[{"id":"a","name":"n","subject":7}],"categories":[],"evaluations":[]}`,
		"subject shared by two employees": `{"schemaVersion":1,"employees":[{"id":"a","name":"n","subject":"s-1"},{"id":"b","name":"m","subject":"s-1"}],"categories":[],"evaluations":[]}`,
		"too many employees":              tooMany,
		"too large":                       big,
	}
	for name, doc := range tests {
		t.Run(name, func(t *testing.T) {
			if err := Validate([]byte(doc)); !errors.Is(err, ErrInvalidDocument) {
				t.Fatalf("Validate = %v, want ErrInvalidDocument", err)
			}
		})
	}
}

func TestEmployeeProfilesReadsPartyFields(t *testing.T) {
	profiles, err := EmployeeProfiles([]byte(`{"schemaVersion":1,"employees":[` +
		`{"id":" emp-1 ","name":"Ahmad","nameFa":"","position":"Cook","positionFa":"آشپز","subject":" orbit-1 "},` +
		`{"id":"emp-2","name":"Sara","active":false}],"categories":[],"evaluations":[]}`))
	if err != nil {
		t.Fatalf("EmployeeProfiles: %v", err)
	}
	if len(profiles) != 2 {
		t.Fatalf("profiles = %d, want 2", len(profiles))
	}
	first := profiles[0]
	if first.ID != "emp-1" || first.DisplayName() != "Ahmad" || !first.Active {
		t.Fatalf("first profile = %+v", first)
	}
	if first.Subject == nil || *first.Subject != "orbit-1" {
		t.Fatalf("first subject = %v, want orbit-1", first.Subject)
	}
	if label := first.PositionLabel(); label == nil || *label != "آشپز" {
		t.Fatalf("position label = %v, want the Persian title", label)
	}
	if profiles[1].Active {
		t.Fatal("second employee is active, want inactive")
	}
}
