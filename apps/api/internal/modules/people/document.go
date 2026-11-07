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
// optional account subject. It does not interpret pay or scores; the web owns
// that domain.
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
		}
	}
	return nil
}
