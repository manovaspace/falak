package outbox

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// TestCrossModuleEventEnvelopeContract pins the envelope every cross-module
// event carries (ADR-082): a uuid id and correlation id, the org and actor in
// metadata, the v1 schema marker, and a payload that survives a JSON round trip
// through the bus encoding.
func TestCrossModuleEventEnvelopeContract(t *testing.T) {
	org := uuid.New()
	corr := uuid.New()
	payload := map[string]any{"ref": map[string]any{"module": "finance", "type": "expense", "id": uuid.NewString(), "version": 1}}

	env, err := NewCrossModuleEnvelope("finance.purchase.posted", corr, org, "u-manager", payload)
	if err != nil {
		t.Fatalf("build envelope: %v", err)
	}
	if _, err := uuid.Parse(env.ID); err != nil {
		t.Fatalf("id must be a uuid: %v", err)
	}
	if env.CorrelationID != corr.String() {
		t.Fatalf("correlation id = %q, want %q", env.CorrelationID, corr)
	}
	if env.Metadata[MetadataOrgID] != org.String() {
		t.Fatalf("metadata.org_id = %q", env.Metadata[MetadataOrgID])
	}
	if env.Metadata[MetadataActorSubject] != "u-manager" {
		t.Fatalf("metadata.actor_subject = %q", env.Metadata[MetadataActorSubject])
	}
	if env.Metadata[MetadataSchema] != EnvelopeSchema {
		t.Fatalf("metadata.schema = %q, want %q", env.Metadata[MetadataSchema], EnvelopeSchema)
	}
	if err := env.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}

	data, err := env.Marshal()
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	decoded, err := messagebus.UnmarshalEnvelope(data)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.ID != env.ID || decoded.Type != env.Type || decoded.Metadata[MetadataOrgID] != org.String() {
		t.Fatalf("round trip changed the envelope: %+v", decoded)
	}
	var back map[string]any
	if err := json.Unmarshal(decoded.Payload, &back); err != nil || back["ref"] == nil {
		t.Fatalf("payload did not round trip: %v %v", err, back)
	}
}

func TestCrossModuleEnvelopeRefusesMissingOwnership(t *testing.T) {
	corr := uuid.New()
	if _, err := NewCrossModuleEnvelope("finance.purchase.posted", corr, uuid.Nil, "u", map[string]any{}); err == nil {
		t.Fatal("nil org must be refused")
	}
	if _, err := NewCrossModuleEnvelope("finance.purchase.posted", corr, uuid.New(), "", map[string]any{}); err == nil {
		t.Fatal("empty actor must be refused")
	}
	if _, err := NewCrossModuleEnvelope("finance.purchase.posted", uuid.Nil, uuid.New(), "u", map[string]any{}); err == nil {
		t.Fatal("nil correlation must be refused")
	}
}
