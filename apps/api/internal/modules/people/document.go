package people

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const (
	// SchemaVersion is the only document schema this build accepts.
	SchemaVersion = 1
	// MaxDocumentBytes bounds one saved document.
	MaxDocumentBytes = 1 << 20
	// maxEmployees bounds the employee list of one organization.
	maxEmployees = 2000
	maxIDLength  = 64
	// maxSubjectLength matches the identity subject column.
	maxSubjectLength = 128
)

// ErrInvalidDocument means the document is not a People document this build
// accepts. The message names the problem for the caller.
var ErrInvalidDocument = errors.New("invalid people document")

type document struct {
	SchemaVersion *int              `json:"schemaVersion"`
	Employees     []json.RawMessage `json:"employees"`
	Categories    []json.RawMessage `json:"categories"`
	Evaluations   []json.RawMessage `json:"evaluations"`
}

type employeeHeader struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Subject *string `json:"subject"`
}

// Validate checks the parts of a document the server relies on: size, schema
// version, the three lists, and for every employee a unique id, a name and an
// optional account subject. It refuses a pay amount that is not a whole Toman
// with a *FractionalTomanError. It does not interpret pay or scores otherwise;
// the web owns that domain.
func Validate(data []byte) error {
	if len(data) == 0 || len(data) > MaxDocumentBytes {
		return fmt.Errorf("%w: size must be 1 to %d bytes", ErrInvalidDocument, MaxDocumentBytes)
	}
	var doc document
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&doc); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidDocument, err)
	}
	if decoder.More() {
		return fmt.Errorf("%w: trailing data", ErrInvalidDocument)
	}
	if doc.SchemaVersion == nil || *doc.SchemaVersion != SchemaVersion {
		return fmt.Errorf("%w: schemaVersion must be %d", ErrInvalidDocument, SchemaVersion)
	}
	if doc.Employees == nil || doc.Categories == nil || doc.Evaluations == nil {
		return fmt.Errorf("%w: employees, categories and evaluations are required", ErrInvalidDocument)
	}
	if len(doc.Employees) > maxEmployees {
		return fmt.Errorf("%w: at most %d employees", ErrInvalidDocument, maxEmployees)
	}
	seen := make(map[string]struct{}, len(doc.Employees))
	subjects := make(map[string]string, len(doc.Employees))
	for index, raw := range doc.Employees {
		var employee employeeHeader
		if err := json.Unmarshal(raw, &employee); err != nil {
			return fmt.Errorf("%w: employee %d is not an object", ErrInvalidDocument, index)
		}
		id := strings.TrimSpace(employee.ID)
		if id == "" || len(id) > maxIDLength {
			return fmt.Errorf("%w: employee %d needs an id of 1 to %d characters", ErrInvalidDocument, index, maxIDLength)
		}
		if _, duplicate := seen[id]; duplicate {
			return fmt.Errorf("%w: duplicate employee id %q", ErrInvalidDocument, id)
		}
		seen[id] = struct{}{}
		if strings.TrimSpace(employee.Name) == "" {
			return fmt.Errorf("%w: employee %q needs a name", ErrInvalidDocument, id)
		}
		if employee.Subject != nil {
			subject := strings.TrimSpace(*employee.Subject)
			if subject == "" || len(subject) > maxSubjectLength {
				return fmt.Errorf("%w: employee %q has an invalid subject", ErrInvalidDocument, id)
			}
			// One account is one person: two employees cannot share a subject,
			// because each employee is one party and a subject names one party.
			if other, taken := subjects[subject]; taken {
				return fmt.Errorf("%w: employees %q and %q share one account subject", ErrInvalidDocument, other, id)
			}
			subjects[subject] = id
		}
	}
	items, err := wholeTomanItems(data)
	if err != nil {
		return err
	}
	if len(items) > 0 {
		return &FractionalTomanError{Items: items}
	}
	return nil
}

// EmployeeProfile is the part of one employee the party directory mirrors.
// The pay profile stays in the document and never leaves People.
type EmployeeProfile struct {
	ID         string
	Name       string
	NameFa     string
	Position   string
	PositionFa string
	// Subject is the Orbit account of the same person, nil when there is none.
	Subject *string
	Active  bool
}

// DisplayName is the name the party carries: the Persian name when there is
// one, then the English name, then the id.
func (e EmployeeProfile) DisplayName() string {
	for _, candidate := range []string{e.NameFa, e.Name, e.ID} {
		if trimmed := strings.TrimSpace(candidate); trimmed != "" {
			return trimmed
		}
	}
	return e.ID
}

// PositionLabel is the position the engagement carries: the Persian title when
// there is one, then the English title.
func (e EmployeeProfile) PositionLabel() *string {
	for _, candidate := range []string{e.PositionFa, e.Position} {
		if trimmed := strings.TrimSpace(candidate); trimmed != "" {
			return &trimmed
		}
	}
	return nil
}

// EmployeeProfiles reads the employees of a validated document. An employee
// without a stored active flag is active.
func EmployeeProfiles(data []byte) ([]EmployeeProfile, error) {
	var doc struct {
		Employees []struct {
			ID         string  `json:"id"`
			Name       string  `json:"name"`
			NameFa     string  `json:"nameFa"`
			Position   string  `json:"position"`
			PositionFa string  `json:"positionFa"`
			Subject    *string `json:"subject"`
			Active     *bool   `json:"active"`
		} `json:"employees"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidDocument, err)
	}
	profiles := make([]EmployeeProfile, 0, len(doc.Employees))
	for _, e := range doc.Employees {
		id := strings.TrimSpace(e.ID)
		if id == "" {
			continue
		}
		var subject *string
		if e.Subject != nil {
			if trimmed := strings.TrimSpace(*e.Subject); trimmed != "" {
				subject = &trimmed
			}
		}
		active := true
		if e.Active != nil {
			active = *e.Active
		}
		profiles = append(profiles, EmployeeProfile{
			ID: id, Name: e.Name, NameFa: e.NameFa, Position: e.Position, PositionFa: e.PositionFa,
			Subject: subject, Active: active,
		})
	}
	return profiles, nil
}
