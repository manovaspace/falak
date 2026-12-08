package people

import (
	"encoding/json"
	"strings"
)

// The read-only link fields on each employee of the state response. They come
// from people.employee_parties, never from the stored document, so a save never
// keeps them.
const (
	employeePartyIDField      = "party_id"
	employeeEngagementIDField = "engagement_id"
	employeeIDFieldInDocument = "id"
	nullLinkValue             = "null"
)

// withPartyLinks returns the document with party_id and engagement_id set on
// each employee: the ids of its link, or null when it has none. Every other
// field and value stays as stored. A document that does not parse is returned
// unchanged.
func withPartyLinks(data json.RawMessage, links map[string]EmployeeLink) json.RawMessage {
	out, ok := editEmployees(data, func(employee map[string]json.RawMessage) bool {
		party, engagement := json.RawMessage(nullLinkValue), json.RawMessage(nullLinkValue)
		var id string
		if err := json.Unmarshal(employee[employeeIDFieldInDocument], &id); err == nil {
			if link, linked := links[strings.TrimSpace(id)]; linked {
				party, _ = json.Marshal(link.PartyID.String())
				engagement, _ = json.Marshal(link.EngagementID.String())
			}
		}
		employee[employeePartyIDField] = party
		employee[employeeEngagementIDField] = engagement
		return true
	})
	if !ok {
		return data
	}
	return out
}

// withoutPartyLinks removes the link fields from each employee of a document
// about to be saved. A document without them is returned unchanged, byte for
// byte, so Validate and the store see what the caller sent.
func withoutPartyLinks(data []byte) []byte {
	out, ok := editEmployees(data, func(employee map[string]json.RawMessage) bool {
		_, hasParty := employee[employeePartyIDField]
		_, hasEngagement := employee[employeeEngagementIDField]
		if !hasParty && !hasEngagement {
			return false
		}
		delete(employee, employeePartyIDField)
		delete(employee, employeeEngagementIDField)
		return true
	})
	if !ok {
		return data
	}
	return out
}

// editEmployees applies edit to each employee object of a document and returns
// the document re-encoded. Other top-level fields keep their stored bytes. It
// reports false, and changes nothing, when the document is not an object with
// an employees list or when edit changes no employee.
func editEmployees(data []byte, edit func(employee map[string]json.RawMessage) bool) ([]byte, bool) {
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil || doc == nil {
		return nil, false
	}
	var employees []map[string]json.RawMessage
	if err := json.Unmarshal(doc["employees"], &employees); err != nil || employees == nil {
		return nil, false
	}
	changed := false
	for _, employee := range employees {
		if edit(employee) {
			changed = true
		}
	}
	if !changed {
		return nil, false
	}
	list, err := json.Marshal(employees)
	if err != nil {
		return nil, false
	}
	doc["employees"] = list
	out, err := json.Marshal(doc)
	if err != nil {
		return nil, false
	}
	return out, true
}
