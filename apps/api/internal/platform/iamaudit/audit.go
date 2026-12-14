// Package iamaudit writes the append-only access audit rows. The table lives in
// the identity schema; this package only owns the SQL insert and the stable
// action and actor names so identity, entitlements and provisioning can all
// write the audit row in their own transaction without an import cycle.
package iamaudit

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

// Audit actions are stable identifiers the audit API filters on. They name the
// access change, not the HTTP route that produced it.
const (
	ActionRoleCreated           = "role.created"
	ActionRoleUpdated           = "role.updated"
	ActionRoleDeleted           = "role.deleted"
	ActionAmountLimitUpdated    = "amount_limit.updated"
	ActionAssignmentGranted     = "assignment.granted"
	ActionAssignmentUpdated     = "assignment.updated"
	ActionAssignmentRevoked     = "assignment.revoked"
	ActionAssignmentReplaced    = "assignment.replaced"
	ActionAssignmentExpired     = "assignment.expired"
	ActionSubjectFirstSeen      = "subject.first_seen"
	ActionModuleEnabled         = "module.enabled"
	ActionModuleDisabled        = "module.disabled"
	ActionOrgProvisioned        = "org.provisioned"
	ActionAssignmentsRemoved    = "assignments.removed"
	ActionAccessRequested       = "access.requested"
	ActionAccessRequestResolved = "access.request_resolved"
	ActionMemberSuspended       = "member.suspended"
	ActionMemberRemoved         = "member.removed"
	ActionOffboardingHandover   = "member.offboarding_handover"
	ActionMCPConnectionCreated  = "mcp.connection.created"
	ActionMCPConnectionRevoked  = "mcp.connection.revoked"
	ActionMCPSettingsUpdated    = "mcp.settings.updated"
)

// ActionSubscriptionChanged names a plan subscription change for an organization.
const ActionSubscriptionChanged = "subscription.changed"

// ActionLimitsOverridden names a meter limits override for an organization.
const ActionLimitsOverridden = "limits.overridden"

// Plan catalog actions in the staff console.
const (
	ActionPlanCreated = "plan.created"
	ActionPlanUpdated = "plan.updated"
	ActionPlanRetired = "plan.retired"
)

// Staff actions in the platform console that create a tenant or invite its
// owner. The contact of an invitation is never written to the audit.
const (
	ActionStaffTenantCreate             = "staff.tenant.create"
	ActionStaffOwnerInvite              = "staff.owner.invite"
	ActionStaffTenantDomainRetry        = "staff.tenant.domain_retry"
	ActionStaffTenantReportSourceUpdate = "staff.tenant.report_source_update"
)

// Module request actions: an organization asks for a module its plan does not
// allow, cancels its own open request, or staff resolve it in the console.
const (
	ActionModuleRequested        = "module.requested"
	ActionModuleRequestCancelled = "module.request_cancelled"
	ActionModuleRequestResolved  = "module.request_resolved"
)

// Structure actions record changes to organization business-day settings and
// per-site cut-off overrides.
const (
	ActionStructureSettingsUpdated     = "structure.settings.updated"
	ActionSiteBusinessDayCutoffUpdated = "structure.site.cutoff_updated"
)

// Actors that are not a signed-in subject. An operator command records
// operator:<unix user>; an Orbit lifecycle event records system:auth-event; a
// Falak role granted when an invitation is accepted records system:invite.
const (
	ActorSystemAuthEvent = "system:auth-event"
	ActorSystemInvite    = "system:invite"
	ActorSystemExpiry    = "system:expiry"
	ActorOperatorPrefix  = "operator:"
)

// Entry is one append-only row. Before and After are JSON values; nil is stored
// as SQL NULL, which the API returns as null.
type Entry struct {
	ActorSubject string
	Action       string
	TargetType   string
	TargetID     string
	Before       any
	After        any
	Reason       string
}

// InsertTx writes one audit row inside the caller's transaction, so an access
// change and its audit record commit or roll back together.
func InsertTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, entry Entry) error {
	before, err := encode(entry.Before)
	if err != nil {
		return fmt.Errorf("encode audit before value: %w", err)
	}
	after, err := encode(entry.After)
	if err != nil {
		return fmt.Errorf("encode audit after value: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO identity.iam_audit (org_id, actor_subject, action, target_type, target_id, before, after, reason)
		VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7::jsonb, $8)`,
		orgID, entry.ActorSubject, entry.Action, entry.TargetType, entry.TargetID, before, after, entry.Reason,
	); err != nil {
		return fmt.Errorf("write audit row: %w", err)
	}
	return nil
}

func encode(value any) (any, error) {
	if value == nil {
		return nil, nil
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return string(encoded), nil
}
