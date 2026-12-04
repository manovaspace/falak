package outbox

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// Cross-module envelope conventions (ADR-082). The envelope id is unique per
// emission and is the consumer's inbox key; the correlation id is the user
// request that started the chain, so the bill, its receives and its links share
// one id in logs.
const (
	MetadataOrgID        = "org_id"
	MetadataActorSubject = "actor_subject"
	MetadataSchema       = "schema"
	MetadataSource       = "source"
	MetadataVersion      = "version"

	// EnvelopeSchema is the payload contract version carried in metadata.schema.
	EnvelopeSchema = "v1"
	envelopeSource = "falak"
	envelopeVer    = "1"
)

// NewCrossModuleEnvelope builds a valid envelope for a module-to-module fact.
// The payload is marshaled once; the caller inserts the result with Insert in the
// same transaction as the state change that it describes.
func NewCrossModuleEnvelope(subject string, correlationID, orgID uuid.UUID, actorSubject string, payload any) (messagebus.Envelope, error) {
	if orgID == uuid.Nil {
		return messagebus.Envelope{}, fmt.Errorf("outbox: envelope org_id is required")
	}
	if actorSubject == "" {
		return messagebus.Envelope{}, fmt.Errorf("outbox: envelope actor_subject is required")
	}
	if correlationID == uuid.Nil {
		return messagebus.Envelope{}, fmt.Errorf("outbox: envelope correlation_id is required")
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return messagebus.Envelope{}, fmt.Errorf("outbox: marshal payload: %w", err)
	}
	env, err := messagebus.NewEnvelope(subject, data, envelopeSource, envelopeVer)
	if err != nil {
		return messagebus.Envelope{}, err
	}
	env.CorrelationID = correlationID.String()
	env.Metadata[MetadataOrgID] = orgID.String()
	env.Metadata[MetadataActorSubject] = actorSubject
	env.Metadata[MetadataSchema] = EnvelopeSchema
	if err := env.Validate(); err != nil {
		return messagebus.Envelope{}, err
	}
	return env, nil
}
