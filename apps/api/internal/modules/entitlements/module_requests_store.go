package entitlements

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// moduleRequestedPayload is the outbox payload for falak.module.requested.
type moduleRequestedPayload struct {
	OrgID       string `json:"org_id"`
	Module      string `json:"module"`
	RequestedBy string `json:"requested_by"`
	Note        string `json:"note"`
}

type moduleRequestResolvedPayload struct {
	OrgID          string `json:"org_id"`
	Module         string `json:"module"`
	Status         string `json:"status"`
	ResolvedBy     string `json:"resolved_by"`
	ResolutionNote string `json:"resolution_note"`
}

// ModuleStatuses returns every catalog module with the organization's state
// for it and its open request, if any. The state reads the plan, the switch and
// the open request in order; a change that lands between the reads is seen on
// the next call.
func (s *PostgresStore) ModuleStatuses(ctx context.Context, orgID uuid.UUID) ([]ModuleStatus, error) {
	subscription, err := s.GetSubscription(ctx, orgID)
	if err != nil {
		return nil, err
	}
	var planModules []Module
	if subscription != nil {
		plan, err := s.GetPlan(ctx, subscription.PlanKey)
		if err != nil {
			return nil, err
		}
		planModules = plan.Modules
	}

	orgCtx := tenancy.WithOrg(ctx, orgID)
	openRows, err := s.queries.ListOpenModuleRequests(orgCtx, orgID)
	if err != nil {
		return nil, err
	}
	openByModule := make(map[Module]*OpenRequest, len(openRows))
	for _, row := range openRows {
		openByModule[Module(row.Module)] = &OpenRequest{ID: row.ID, CreatedAt: row.CreatedAt}
	}

	entries := Catalog()
	statuses := make([]ModuleStatus, 0, len(entries))
	for _, descriptor := range entries {
		enabled, err := s.Enabled(ctx, orgID, descriptor.Key)
		if err != nil {
			return nil, err
		}
		statuses = append(statuses, ModuleStatus{
			Descriptor: descriptor,
			State:      ModuleState(planAllows(planModules, descriptor.Key), enabled),
			Request:    openByModule[descriptor.Key],
		})
	}
	return statuses, nil
}

// CreateModuleRequest records that the organization asks for a module its plan
// does not allow. It refuses a module the plan allows (ErrModuleInPlan) and a
// second open request for the same module (ErrRequestExists). The request, its
// audit row and the falak.module.requested event commit together.
func (s *PostgresStore) CreateModuleRequest(ctx context.Context, orgID uuid.UUID, module Module, requestedBy, note string) (ModuleRequest, error) {
	requestedBy = strings.TrimSpace(requestedBy)
	if requestedBy == "" {
		return ModuleRequest{}, fmt.Errorf("%w: requested_by is required", ErrInvalidRequest)
	}
	note, err := ValidateRequestNote(note)
	if err != nil {
		return ModuleRequest{}, err
	}
	if _, ok := DescriptorFor(module); !ok {
		return ModuleRequest{}, fmt.Errorf("%w %q", ErrUnknownModule, module)
	}

	var result ModuleRequest
	err = s.withOrgTx(ctx, orgID, func(orgCtx context.Context, tx *sql.Tx) error {
		inPlan, err := moduleInPlanTx(orgCtx, tx, orgID, module)
		if err != nil {
			return err
		}
		if inPlan {
			return fmt.Errorf("%w: %s", ErrModuleInPlan, module)
		}
		row, err := sqlcgen.New(tx).InsertModuleRequest(orgCtx, sqlcgen.InsertModuleRequestParams{
			OrgID:       orgID,
			Module:      string(module),
			RequestedBy: requestedBy,
			Note:        note,
		})
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: %s", ErrRequestExists, module)
		}
		if err != nil {
			return err
		}
		result = moduleRequestFromRow(row)
		if err := iamaudit.InsertTx(orgCtx, tx, orgID, iamaudit.Entry{
			ActorSubject: requestedBy,
			Action:       iamaudit.ActionModuleRequested,
			TargetType:   "module",
			TargetID:     string(module),
			After:        map[string]any{"request_id": row.ID.String(), "note": note},
		}); err != nil {
			return err
		}
		return insertModuleEventTx(orgCtx, tx, SubjectModuleRequested, moduleRequestedPayload{
			OrgID:       orgID.String(),
			Module:      string(module),
			RequestedBy: requestedBy,
			Note:        note,
		})
	})
	if err != nil {
		return ModuleRequest{}, err
	}
	return result, nil
}

// CancelModuleRequest cancels the organization's own open request for a module.
// It writes the module.request_cancelled audit row. A request that is not open
// wraps ErrRequestNotFound.
func (s *PostgresStore) CancelModuleRequest(ctx context.Context, orgID uuid.UUID, module Module, requestID uuid.UUID, actor string) (ModuleRequest, error) {
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ModuleRequest{}, fmt.Errorf("%w: actor is required", ErrInvalidRequest)
	}
	var result ModuleRequest
	err := s.withOrgTx(ctx, orgID, func(orgCtx context.Context, tx *sql.Tx) error {
		row, err := sqlcgen.New(tx).CancelModuleRequest(orgCtx, sqlcgen.CancelModuleRequestParams{
			ID:         requestID,
			OrgID:      orgID,
			Module:     string(module),
			ResolvedBy: sql.NullString{String: actor, Valid: true},
		})
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: %s", ErrRequestNotFound, requestID)
		}
		if err != nil {
			return err
		}
		result = moduleRequestFromRow(row)
		return iamaudit.InsertTx(orgCtx, tx, orgID, iamaudit.Entry{
			ActorSubject: actor,
			Action:       iamaudit.ActionModuleRequestCancelled,
			TargetType:   "module",
			TargetID:     string(module),
			After:        map[string]any{"request_id": requestID.String(), "status": RequestCancelled},
		})
	})
	if err != nil {
		return ModuleRequest{}, err
	}
	return result, nil
}

// ResolveModuleRequest marks an open request approved or declined. It does not
// change the plan: an approval is followed by SetSubscription from the console.
// It writes the module.request_resolved audit row and the
// falak.module.request_resolved event. A request that is not open wraps
// ErrRequestNotFound.
func (s *PostgresStore) ResolveModuleRequest(ctx context.Context, orgID uuid.UUID, requestID uuid.UUID, approve bool, actor, note string) (ModuleRequest, error) {
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return ModuleRequest{}, fmt.Errorf("%w: actor is required", ErrInvalidRequest)
	}
	note, err := ValidateRequestNote(note)
	if err != nil {
		return ModuleRequest{}, err
	}
	status := RequestDeclined
	if approve {
		status = RequestApproved
	}
	var result ModuleRequest
	err = s.withOrgTx(ctx, orgID, func(orgCtx context.Context, tx *sql.Tx) error {
		row, err := sqlcgen.New(tx).ResolveModuleRequest(orgCtx, sqlcgen.ResolveModuleRequestParams{
			ID:             requestID,
			OrgID:          orgID,
			Status:         status,
			ResolvedBy:     sql.NullString{String: actor, Valid: true},
			ResolutionNote: note,
		})
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: %s", ErrRequestNotFound, requestID)
		}
		if err != nil {
			return err
		}
		result = moduleRequestFromRow(row)
		if err := iamaudit.InsertTx(orgCtx, tx, orgID, iamaudit.Entry{
			ActorSubject: actor,
			Action:       iamaudit.ActionModuleRequestResolved,
			TargetType:   "module",
			TargetID:     row.Module,
			Reason:       note,
			After:        map[string]any{"request_id": requestID.String(), "status": status, "resolution_note": note},
		}); err != nil {
			return err
		}
		return insertModuleEventTx(orgCtx, tx, SubjectModuleRequestResolved, moduleRequestResolvedPayload{
			OrgID:          orgID.String(),
			Module:         row.Module,
			Status:         status,
			ResolvedBy:     actor,
			ResolutionNote: note,
		})
	})
	if err != nil {
		return ModuleRequest{}, err
	}
	return result, nil
}

// ListModuleRequests returns every organization's module requests, ordered by
// organization and creation time. It reads through the console reader from
// migration 00040, so it is for staff tooling only.
func (s *PostgresStore) ListModuleRequests(ctx context.Context) ([]ModuleRequest, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, org_id, module, requested_by, note, status, resolved_by, resolution_note, created_at, resolved_at
		FROM entitlements.list_module_requests()`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	requests := make([]ModuleRequest, 0)
	for rows.Next() {
		var (
			request    ModuleRequest
			moduleName string
			resolvedBy sql.NullString
			resolvedAt sql.NullTime
		)
		if err := rows.Scan(&request.ID, &request.OrgID, &moduleName, &request.RequestedBy, &request.Note,
			&request.Status, &resolvedBy, &request.ResolutionNote, &request.CreatedAt, &resolvedAt); err != nil {
			return nil, err
		}
		request.Module = Module(moduleName)
		request.ResolvedBy = resolvedBy.String
		if resolvedAt.Valid {
			value := resolvedAt.Time
			request.ResolvedAt = &value
		}
		requests = append(requests, request)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return requests, nil
}

// moduleInPlanTx reports whether the organization's plan allows the module. An
// organization without a subscription has no plan, so no module is in plan. The
// subscription row is locked for share, as Enable does.
func moduleInPlanTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, module Module) (bool, error) {
	queries := sqlcgen.New(tx)
	subscription, err := queries.GetOrgSubscriptionForShare(ctx, orgID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	plan, err := queries.GetPlan(ctx, subscription.PlanKey)
	if err != nil {
		return false, err
	}
	return planAllows(parseModulesCSV(plan.ModulesCsv), module), nil
}

// insertModuleEventTx queues one module request event in the caller's
// transaction, so the event commits only with the change it describes.
func insertModuleEventTx(ctx context.Context, tx *sql.Tx, subject string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("entitlements: marshal %s event: %w", subject, err)
	}
	env := messagebus.Envelope{
		ID:            uuid.NewString(),
		Type:          subject,
		Timestamp:     time.Now().UTC(),
		CorrelationID: uuid.NewString(),
		Payload:       body,
		Metadata: map[string]string{
			"source":  eventSource,
			"version": eventVersion,
		},
	}
	return outbox.Insert(ctx, tx, subject, env)
}

func moduleRequestFromRow(row sqlcgen.EntitlementsModuleRequest) ModuleRequest {
	request := ModuleRequest{
		ID:             row.ID,
		OrgID:          row.OrgID,
		Module:         Module(row.Module),
		RequestedBy:    row.RequestedBy,
		Note:           row.Note,
		Status:         row.Status,
		ResolvedBy:     row.ResolvedBy.String,
		ResolutionNote: row.ResolutionNote,
		CreatedAt:      row.CreatedAt,
	}
	if row.ResolvedAt.Valid {
		value := row.ResolvedAt.Time
		request.ResolvedAt = &value
	}
	return request
}
