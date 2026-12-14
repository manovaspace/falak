package identity

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
)

// Audit actions are aliases of the stable names in the shared audit package.
const (
	AuditActionRoleCreated         = iamaudit.ActionRoleCreated
	AuditActionRoleUpdated         = iamaudit.ActionRoleUpdated
	AuditActionRoleDeleted         = iamaudit.ActionRoleDeleted
	AuditActionAmountLimitUpdated  = iamaudit.ActionAmountLimitUpdated
	AuditActionAssignmentGranted   = iamaudit.ActionAssignmentGranted
	AuditActionAssignmentUpdated   = iamaudit.ActionAssignmentUpdated
	AuditActionAssignmentRevoked   = iamaudit.ActionAssignmentRevoked
	AuditActionAssignmentReplaced  = iamaudit.ActionAssignmentReplaced
	AuditActionAssignmentExpired   = iamaudit.ActionAssignmentExpired
	AuditActionSubjectFirstSeen    = iamaudit.ActionSubjectFirstSeen
	AuditActionModuleEnabled       = iamaudit.ActionModuleEnabled
	AuditActionModuleDisabled      = iamaudit.ActionModuleDisabled
	AuditActionOrgProvisioned      = iamaudit.ActionOrgProvisioned
	AuditActionAssignmentsRemoved  = iamaudit.ActionAssignmentsRemoved
	AuditActionMemberSuspended     = iamaudit.ActionMemberSuspended
	AuditActionMemberRemoved       = iamaudit.ActionMemberRemoved
	AuditActionOffboardingHandover = iamaudit.ActionOffboardingHandover
	AuditActionMCPCreated          = iamaudit.ActionMCPConnectionCreated
	AuditActionMCPRevoked          = iamaudit.ActionMCPConnectionRevoked
	AuditActionMCPSettingsUpdated  = iamaudit.ActionMCPSettingsUpdated
)

// Audit actors that are not a signed-in subject.
const (
	AuditActorSystemAuthEvent = iamaudit.ActorSystemAuthEvent
	AuditActorSystemInvite    = iamaudit.ActorSystemInvite
	AuditActorSystemExpiry    = iamaudit.ActorSystemExpiry
	AuditActorOperatorPrefix  = iamaudit.ActorOperatorPrefix
)

// AuditEntry is one append-only row. Before and After are JSON values; nil is
// stored as SQL NULL, which the API returns as null.
type AuditEntry = iamaudit.Entry

// InsertAuditTx writes one audit row inside the caller's transaction, so an
// access change and its audit record commit or roll back together.
func InsertAuditTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, entry AuditEntry) error {
	if strings.TrimSpace(entry.Reason) == "" {
		entry.Reason = auditReasonFromCtx(ctx)
	}
	return iamaudit.InsertTx(ctx, tx, orgID, entry)
}

type auditReasonCtxKey struct{}

// withAuditReason attaches an audit reason to ctx for store write methods that
// do not carry a dedicated Reason field in their signature.
func withAuditReason(ctx context.Context, reason string) context.Context {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return ctx
	}
	return context.WithValue(ctx, auditReasonCtxKey{}, reason)
}

func auditReasonFromCtx(ctx context.Context) string {
	reason, _ := ctx.Value(auditReasonCtxKey{}).(string)
	return reason
}

// IAMAuditEntry is one audit row as the API returns it.
type IAMAuditEntry struct {
	ID           uuid.UUID       `json:"id"`
	ActorSubject string          `json:"actor_subject"`
	Action       string          `json:"action"`
	TargetType   string          `json:"target_type"`
	TargetID     string          `json:"target_id"`
	Before       json.RawMessage `json:"before"`
	After        json.RawMessage `json:"after"`
	Reason       string          `json:"reason,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
}

// AuditCursor is the keyset position of the last row a page returned. The id
// breaks ties when two rows share a timestamp.
type AuditCursor struct {
	CreatedAt time.Time
	ID        uuid.UUID
}

// EncodeAuditCursor renders the opaque cursor the API accepts.
func EncodeAuditCursor(cursor AuditCursor) string {
	raw := cursor.CreatedAt.UTC().Format(time.RFC3339Nano) + "|" + cursor.ID.String()
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// ParseAuditCursor accepts the opaque cursor the API returns. An empty value is
// no cursor, not an error.
func ParseAuditCursor(raw string) (*AuditCursor, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return nil, errors.New("cursor is not valid")
	}
	value := string(decoded)
	separator := strings.LastIndexByte(value, '|')
	if separator <= 0 {
		return nil, errors.New("cursor is not valid")
	}
	createdAt, err := time.Parse(time.RFC3339Nano, value[:separator])
	if err != nil {
		return nil, errors.New("cursor is not valid")
	}
	id, err := uuid.Parse(value[separator+1:])
	if err != nil || id == uuid.Nil {
		return nil, errors.New("cursor is not valid")
	}
	return &AuditCursor{CreatedAt: createdAt, ID: id}, nil
}

// AuditQuery is one page request for the audit log. Cursor, when set, pages
// from a previous response; otherwise Offset is used.
type AuditQuery struct {
	Action   string
	Subject  string
	Cursor   *AuditCursor
	PageSize int
	Offset   int
}
