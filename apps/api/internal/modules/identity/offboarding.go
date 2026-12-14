package identity

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/authorization"
)

// OffboardingItemKind identifies an item category handled by the offboarding
// checklist and handover endpoints.
type OffboardingItemKind string

const (
	OffboardingItemPettyCash   OffboardingItemKind = "petty_cash"
	OffboardingItemDraft       OffboardingItemKind = "draft"
	OffboardingItemDiscrepancy OffboardingItemKind = "discrepancy"
	OffboardingItemCheque      OffboardingItemKind = "cheque"
	OffboardingItemAsset       OffboardingItemKind = "asset"
)

// ErrOffboardingItemNotFound reports that a handed-over offboarding item no
// longer exists as an open item on the source member.
var ErrOffboardingItemNotFound = errors.New("offboarding item not found")

// OffboardingPettyCashAccount is one active petty-cash account held by a member.
type OffboardingPettyCashAccount struct {
	ID                uuid.UUID  `json:"id"`
	Label             string     `json:"label"`
	Currency          string     `json:"currency"`
	SiteID            *uuid.UUID `json:"site_id,omitempty"`
	BalanceMinorUnits int64      `json:"balance_minor_units"`
}

// OffboardingDraft is one open expense draft owned by a member.
type OffboardingDraft struct {
	ID            uuid.UUID  `json:"id"`
	Title         *string    `json:"title,omitempty"`
	SiteID        *uuid.UUID `json:"site_id,omitempty"`
	EnteredAmount *string    `json:"entered_amount,omitempty"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// OffboardingDiscrepancy is one open discrepancy assigned to a member.
type OffboardingDiscrepancy struct {
	ID           uuid.UUID  `json:"id"`
	Kind         string     `json:"kind"`
	SiteID       *uuid.UUID `json:"site_id,omitempty"`
	AssignedRole string     `json:"assigned_role"`
	Difference   string     `json:"difference"`
	Unit         string     `json:"unit"`
	DetectedAt   time.Time  `json:"detected_at"`
}

// OffboardingCheque is a placeholder DTO for M4 cheque custody items.
type OffboardingCheque struct {
	ID     uuid.UUID  `json:"id"`
	SiteID *uuid.UUID `json:"site_id,omitempty"`
}

// OffboardingAsset is a placeholder DTO for M5 asset custody items.
type OffboardingAsset struct {
	ID     uuid.UUID  `json:"id"`
	SiteID *uuid.UUID `json:"site_id,omitempty"`
}

// FinanceOffboardingPort queries and reassigns open finance custody items
// (petty-cash accounts and drafts) without cross-module SQL (ADR-052).
type FinanceOffboardingPort interface {
	ListMemberPettyCashAccounts(ctx context.Context, partyID uuid.UUID) ([]OffboardingPettyCashAccount, error)
	HandoverPettyCashAccount(ctx context.Context, accountID, fromPartyID, toPartyID uuid.UUID, actor string) error
	ListMemberOpenDrafts(ctx context.Context, subject string) ([]OffboardingDraft, error)
	HandoverDraft(ctx context.Context, draftID uuid.UUID, fromSubject, toSubject, actor string) error
}

// DiscrepancyOffboardingPort queries and reassigns open discrepancies assigned
// to a member without cross-module SQL (ADR-052).
type DiscrepancyOffboardingPort interface {
	ListMemberOpenDiscrepancies(ctx context.Context, subject string) ([]OffboardingDiscrepancy, error)
	HandoverDiscrepancy(ctx context.Context, id uuid.UUID, fromSubject, toSubject string) error
}

// ChequeOffboardingPort is an optional port populated when M4 cheques ships.
type ChequeOffboardingPort interface {
	ListMemberOpenCheques(ctx context.Context, subject string) ([]OffboardingCheque, error)
	HandoverCheque(ctx context.Context, id uuid.UUID, fromSubject, toSubject, actor string) error
}

// AssetOffboardingPort is an optional port populated when M5 assets ships.
type AssetOffboardingPort interface {
	ListMemberOpenAssets(ctx context.Context, subject string) ([]OffboardingAsset, error)
	HandoverAsset(ctx context.Context, id uuid.UUID, fromSubject, toSubject, actor string) error
}

// OffboardingPorts groups the cross-module ports consulted when inspecting
// or handing over a member's open responsibilities.
type OffboardingPorts struct {
	Finance       FinanceOffboardingPort
	Discrepancies DiscrepancyOffboardingPort
	Cheques       ChequeOffboardingPort
	Assets        AssetOffboardingPort
}

// OffboardingChecklist summarizes all open responsibilities held by one member.
type OffboardingChecklist struct {
	Subject           string                        `json:"subject"`
	TotalOpen         int                           `json:"total_open"`
	PettyCashAccounts []OffboardingPettyCashAccount `json:"petty_cash_accounts"`
	Drafts            []OffboardingDraft            `json:"drafts"`
	Discrepancies     []OffboardingDiscrepancy      `json:"discrepancies"`
	Cheques           []OffboardingCheque           `json:"cheques"`
	Assets            []OffboardingAsset            `json:"assets"`
}

// HandoverItemRef identifies one open item to transfer to another member.
type HandoverItemRef struct {
	Kind OffboardingItemKind `json:"kind"`
	ID   string              `json:"id"`
}

// HandoverOffboardingRequest is the body of POST /iam/members/:subject/offboarding/handover.
type HandoverOffboardingRequest struct {
	ToSubject string            `json:"to_subject"`
	Reason    string            `json:"reason,omitempty"`
	Items     []HandoverItemRef `json:"items"`
}

// ActiveMemberChecker reports whether a subject belongs to the active org and
// currently has active membership + account state.
type ActiveMemberChecker interface {
	SubjectIsActiveOrgMember(ctx context.Context, subject string) (exists bool, active bool, err error)
}

// MemberAuditStore records member lifecycle and offboarding handover entries in iam_audit.
type MemberAuditStore interface {
	RecordMemberLifecycleAudit(ctx context.Context, actor, action, targetSubject string, after any, reason string) error
}

// SubjectIsActiveOrgMember reports whether subject exists in the active org
// and has active membership and account status.
func (s *PostgresAccessStore) SubjectIsActiveOrgMember(ctx context.Context, subject string) (bool, bool, error) {
	subject = strings.TrimSpace(subject)
	if subject == "" {
		return false, false, nil
	}
	org := orgID(ctx)
	var exists bool
	err := s.db.QueryRowContext(ctx, `
		SELECT (
			EXISTS (
				SELECT 1 FROM identity.access_subjects
				WHERE org_id = $1 AND subject_id = $2
			)
			OR EXISTS (
				SELECT 1 FROM identity.role_assignments
				WHERE org_id = $1 AND subject = $2 AND (expires_at IS NULL OR expires_at > now())
			)
			OR EXISTS (
				SELECT 1 FROM identity.membership_states
				WHERE org_id = $1 AND subject = $2
			)
		)
	`, org, subject).Scan(&exists)
	if err != nil {
		return false, false, fmt.Errorf("check subject org membership: %w", err)
	}
	if !exists {
		return false, false, nil
	}
	active, err := s.SubjectActive(ctx, subject)
	if err != nil {
		return false, false, fmt.Errorf("check subject active status: %w", err)
	}
	return true, active, nil
}

// RecordMemberLifecycleAudit inserts one audit row in identity.iam_audit for a
// member suspension, removal, or offboarding handover.
func (s *PostgresAccessStore) RecordMemberLifecycleAudit(ctx context.Context, actor, action, targetSubject string, after any, reason string) error {
	org := orgID(ctx)
	if org == uuid.Nil {
		return nil
	}
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return fmt.Errorf("begin member lifecycle audit tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	normReason, err := normalizeAuditReason(reason, false)
	if err != nil {
		return err
	}
	if err := InsertAuditTx(ctx, tx, org, AuditEntry{
		ActorSubject: strings.TrimSpace(actor),
		Action:       action,
		TargetType:   "subject",
		TargetID:     strings.TrimSpace(targetSubject),
		After:        after,
		Reason:       normReason,
	}); err != nil {
		return err
	}
	return tx.Commit()
}

// collectOffboardingChecklist gathers all open items across enabled module ports.
func collectOffboardingChecklist(ctx context.Context, subject string, parties PartyLinker, ports OffboardingPorts) (OffboardingChecklist, error) {
	checklist := OffboardingChecklist{
		Subject:           subject,
		PettyCashAccounts: []OffboardingPettyCashAccount{},
		Drafts:            []OffboardingDraft{},
		Discrepancies:     []OffboardingDiscrepancy{},
		Cheques:           []OffboardingCheque{},
		Assets:            []OffboardingAsset{},
	}

	if ports.Finance != nil {
		if parties != nil {
			partyIDs, err := parties.PartyIDsBySubjects(ctx, []string{subject})
			if err != nil {
				return OffboardingChecklist{}, fmt.Errorf("resolve member party id: %w", err)
			}
			if partyID := partyIDs[subject]; partyID != uuid.Nil {
				accounts, err := ports.Finance.ListMemberPettyCashAccounts(ctx, partyID)
				if err != nil {
					return OffboardingChecklist{}, fmt.Errorf("list member petty cash accounts: %w", err)
				}
				if accounts != nil {
					checklist.PettyCashAccounts = accounts
				}
			}
		}
		drafts, err := ports.Finance.ListMemberOpenDrafts(ctx, subject)
		if err != nil {
			return OffboardingChecklist{}, fmt.Errorf("list member open drafts: %w", err)
		}
		if drafts != nil {
			checklist.Drafts = drafts
		}
	}

	if ports.Discrepancies != nil {
		items, err := ports.Discrepancies.ListMemberOpenDiscrepancies(ctx, subject)
		if err != nil {
			return OffboardingChecklist{}, fmt.Errorf("list member open discrepancies: %w", err)
		}
		if items != nil {
			checklist.Discrepancies = items
		}
	}

	if ports.Cheques != nil {
		cheques, err := ports.Cheques.ListMemberOpenCheques(ctx, subject)
		if err != nil {
			return OffboardingChecklist{}, fmt.Errorf("list member open cheques: %w", err)
		}
		if cheques != nil {
			checklist.Cheques = cheques
		}
	}

	if ports.Assets != nil {
		assets, err := ports.Assets.ListMemberOpenAssets(ctx, subject)
		if err != nil {
			return OffboardingChecklist{}, fmt.Errorf("list member open assets: %w", err)
		}
		if assets != nil {
			checklist.Assets = assets
		}
	}

	checklist.TotalOpen = len(checklist.PettyCashAccounts) +
		len(checklist.Drafts) +
		len(checklist.Discrepancies) +
		len(checklist.Cheques) +
		len(checklist.Assets)

	return checklist, nil
}

// GetOffboarding handles GET /api/v1/iam/members/:subject/offboarding.
func (r Repository) GetOffboarding(c fiber.Ctx) error {
	if r.Store == nil {
		return middleware.RespondFailure(c, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "access store not configured"))
	}
	_, subject, err := memberTarget(c)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := r.requireMemberSuspensionDelegation(c, subject, false); err != nil {
		return middleware.RespondFailure(c, err)
	}
	checklist, err := collectOffboardingChecklist(c.Context(), subject, r.Parties, r.Offboarding)
	if err != nil {
		return middleware.RespondFailure(c, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to collect offboarding checklist"))
	}
	return c.JSON(checklist)
}

type validatedHandoverItem struct {
	Kind   OffboardingItemKind
	ID     uuid.UUID
	SiteID *uuid.UUID
}

// HandoverOffboarding handles POST /api/v1/iam/members/:subject/offboarding/handover.
func (r Repository) HandoverOffboarding(c fiber.Ctx) error {
	if r.Store == nil {
		return middleware.RespondFailure(c, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "access store not configured"))
	}
	principal, subject, err := memberTarget(c)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}
	var req HandoverOffboardingRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondFailure(c, apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid JSON request body"))
	}
	toSubject := strings.TrimSpace(req.ToSubject)
	if toSubject == "" || len(toSubject) > maxSubjectLen || toSubject == subject {
		return middleware.RespondFailure(c, apierr.New(fiber.StatusBadRequest, apierr.InvalidSubject, "to_subject must be another valid member subject"))
	}
	if len(req.Items) == 0 {
		return middleware.RespondFailure(c, apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "at least one item is required for handover"))
	}
	reason, err := normalizeAuditReason(req.Reason, false)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}

	if err := r.requireMemberSuspensionDelegation(c, subject, false); err != nil {
		return middleware.RespondFailure(c, err)
	}
	if err := r.ensureTargetMemberActive(c.Context(), toSubject); err != nil {
		return middleware.RespondFailure(c, err)
	}

	checklist, err := collectOffboardingChecklist(c.Context(), subject, r.Parties, r.Offboarding)
	if err != nil {
		return middleware.RespondFailure(c, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load offboarding checklist"))
	}

	planned, err := r.validateHandoverItems(c, principal.OrgID, toSubject, checklist, req.Items)
	if err != nil {
		return middleware.RespondFailure(c, err)
	}

	if err := r.executeHandovers(c.Context(), principal.Subject, subject, toSubject, planned); err != nil {
		if errors.Is(err, ErrOffboardingItemNotFound) {
			return middleware.RespondFailure(c, apierr.New(fiber.StatusNotFound, apierr.NotFound, "offboarding item is no longer open for this member"))
		}
		return middleware.RespondFailure(c, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to hand over offboarding items"))
	}

	if auditStore, ok := r.Store.(MemberAuditStore); ok {
		auditItems := make([]map[string]string, 0, len(planned))
		for _, item := range planned {
			auditItems = append(auditItems, map[string]string{
				"kind": string(item.Kind),
				"id":   item.ID.String(),
			})
		}
		if err := auditStore.RecordMemberLifecycleAudit(
			c.Context(),
			principal.Subject,
			AuditActionOffboardingHandover,
			subject,
			map[string]any{
				"subject":    subject,
				"to_subject": toSubject,
				"items":      auditItems,
			},
			reason,
		); err != nil {
			return middleware.RespondFailure(c, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to record handover audit entry"))
		}
	}

	updated, err := collectOffboardingChecklist(c.Context(), subject, r.Parties, r.Offboarding)
	if err != nil {
		return middleware.RespondFailure(c, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to reload offboarding checklist"))
	}
	return c.JSON(updated)
}

func (r Repository) ensureTargetMemberActive(ctx context.Context, toSubject string) error {
	if checker, ok := r.Store.(ActiveMemberChecker); ok {
		exists, active, err := checker.SubjectIsActiveOrgMember(ctx, toSubject)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify target member status")
		}
		if !exists {
			return apierr.New(fiber.StatusNotFound, apierr.NotFound, "target member does not belong to this organization")
		}
		if !active {
			return apierr.New(fiber.StatusConflict, apierr.Conflict, "target member is suspended or disabled")
		}
		return nil
	}
	assignments, err := r.Store.ListRoleAssignmentEntries(ctx, toSubject)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check target member")
	}
	if len(assignments) == 0 {
		return apierr.New(fiber.StatusNotFound, apierr.NotFound, "target member does not belong to this organization")
	}
	return nil
}

func (r Repository) validateHandoverItems(
	c fiber.Ctx,
	orgID uuid.UUID,
	toSubject string,
	checklist OffboardingChecklist,
	refs []HandoverItemRef,
) ([]validatedHandoverItem, error) {
	pettyCashSites := make(map[uuid.UUID]*uuid.UUID, len(checklist.PettyCashAccounts))
	for _, a := range checklist.PettyCashAccounts {
		pettyCashSites[a.ID] = a.SiteID
	}
	draftSites := make(map[uuid.UUID]*uuid.UUID, len(checklist.Drafts))
	for _, d := range checklist.Drafts {
		draftSites[d.ID] = d.SiteID
	}
	discrepancySites := make(map[uuid.UUID]*uuid.UUID, len(checklist.Discrepancies))
	for _, d := range checklist.Discrepancies {
		discrepancySites[d.ID] = d.SiteID
	}
	chequeSites := make(map[uuid.UUID]*uuid.UUID, len(checklist.Cheques))
	for _, ch := range checklist.Cheques {
		chequeSites[ch.ID] = ch.SiteID
	}
	assetSites := make(map[uuid.UUID]*uuid.UUID, len(checklist.Assets))
	for _, as := range checklist.Assets {
		assetSites[as.ID] = as.SiteID
	}

	seen := make(map[string]struct{}, len(refs))
	planned := make([]validatedHandoverItem, 0, len(refs))
	for _, ref := range refs {
		kind := OffboardingItemKind(strings.ToLower(strings.TrimSpace(string(ref.Kind))))
		id, err := uuid.Parse(strings.TrimSpace(ref.ID))
		if err != nil {
			return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid handover item id")
		}
		key := string(kind) + ":" + id.String()
		if _, dup := seen[key]; dup {
			return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "duplicate handover item")
		}
		seen[key] = struct{}{}

		var (
			siteID *uuid.UUID
			found  bool
		)
		switch kind {
		case OffboardingItemPettyCash:
			if r.Offboarding.Finance == nil {
				return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "finance offboarding is not enabled")
			}
			siteID, found = pettyCashSites[id]
		case OffboardingItemDraft:
			if r.Offboarding.Finance == nil {
				return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "finance offboarding is not enabled")
			}
			siteID, found = draftSites[id]
		case OffboardingItemDiscrepancy:
			if r.Offboarding.Discrepancies == nil {
				return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "discrepancy offboarding is not enabled")
			}
			siteID, found = discrepancySites[id]
		case OffboardingItemCheque:
			if r.Offboarding.Cheques == nil {
				return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "cheque offboarding is not enabled yet")
			}
			siteID, found = chequeSites[id]
		case OffboardingItemAsset:
			if r.Offboarding.Assets == nil {
				return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "asset offboarding is not enabled yet")
			}
			siteID, found = assetSites[id]
		default:
			return nil, apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "unsupported offboarding item kind")
		}
		if !found {
			return nil, apierr.New(fiber.StatusNotFound, apierr.NotFound, "requested item is not open for this member")
		}

		var callerScopes []authorization.Scope
		if siteID != nil {
			callerScopes = []authorization.Scope{SiteScope(siteID.String())}
		}
		ctx := c.Context()
		canSuspend, err := ContextHasPermission(ctx, PermIAMMembersSuspend, callerScopes...)
		if err != nil {
			return nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check handover permission")
		}
		canManage, err := ContextHasPermission(ctx, PermIAMAssignmentsManage, callerScopes...)
		if err != nil {
			return nil, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check handover permission")
		}
		if !canSuspend || !canManage {
			return nil, forbiddenFixable("insufficient permission to hand over offboarding item on this scope", ContextFixableByRoles(ctx, PermIAMMembersSuspend))
		}
		if err := r.requireTargetCanReceiveItem(c.Context(), orgID, toSubject, kind, siteID); err != nil {
			return nil, err
		}

		planned = append(planned, validatedHandoverItem{
			Kind:   kind,
			ID:     id,
			SiteID: siteID,
		})
	}
	return planned, nil
}

func (r Repository) requireTargetCanReceiveItem(
	ctx context.Context,
	orgID uuid.UUID,
	toSubject string,
	kind OffboardingItemKind,
	siteID *uuid.UUID,
) error {
	if r.Authorizer == nil {
		return nil
	}
	var perms []authorization.Permission
	switch kind {
	case OffboardingItemPettyCash:
		perms = []authorization.Permission{PermFinanceEntriesWriteOwn, PermFinanceEntriesWrite, PermFinanceAccountsRead}
	case OffboardingItemDraft, OffboardingItemCheque:
		perms = []authorization.Permission{PermFinanceEntriesWriteOwn, PermFinanceEntriesWrite}
	case OffboardingItemDiscrepancy:
		perms = []authorization.Permission{PermDiscrepanciesResolve}
	case OffboardingItemAsset:
		perms = []authorization.Permission{PermIAMAssignmentsManage}
	}
	resource := authorization.Resource{OrgID: orgID.String()}
	if siteID != nil {
		resource.Scopes = []authorization.Scope{SiteScope(siteID.String())}
	}
	target := authorization.Principal{Subject: toSubject, OrgID: orgID.String()}
	for _, perm := range perms {
		decision, err := r.Authorizer.Check(ctx, target, perm, resource)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify target member permissions")
		}
		if decision.Allowed {
			return nil
		}
	}
	return forbiddenFixable("target member lacks permission or scope to receive this item", []string{"owner", "admin"})
}

func (r Repository) executeHandovers(
	ctx context.Context,
	actor, fromSubject, toSubject string,
	items []validatedHandoverItem,
) error {
	var (
		hasPettyCash bool
		fromPartyID  uuid.UUID
		toPartyID    uuid.UUID
	)
	for _, item := range items {
		if item.Kind == OffboardingItemPettyCash {
			hasPettyCash = true
			break
		}
	}
	if hasPettyCash {
		if r.Parties == nil {
			return errors.New("party linker not configured for petty cash handover")
		}
		partyIDs, err := r.Parties.PartyIDsBySubjects(ctx, []string{fromSubject, toSubject})
		if err != nil {
			return fmt.Errorf("resolve handover party ids: %w", err)
		}
		fromPartyID = partyIDs[fromSubject]
		if fromPartyID == uuid.Nil {
			return ErrOffboardingItemNotFound
		}
		toPartyID = partyIDs[toSubject]
		if toPartyID == uuid.Nil {
			displayName := toSubject
			if r.Store != nil {
				if names, nErr := r.Store.MemberNames(ctx, []string{toSubject}); nErr == nil {
					if name := strings.TrimSpace(names[toSubject]); name != "" {
						displayName = name
					}
				}
			}
			toPartyID, err = r.Parties.EnsureMemberParty(ctx, toSubject, displayName, "", "")
			if err != nil {
				return fmt.Errorf("ensure target party: %w", err)
			}
		}
	}

	for _, item := range items {
		var err error
		switch item.Kind {
		case OffboardingItemPettyCash:
			err = r.Offboarding.Finance.HandoverPettyCashAccount(ctx, item.ID, fromPartyID, toPartyID, actor)
		case OffboardingItemDraft:
			err = r.Offboarding.Finance.HandoverDraft(ctx, item.ID, fromSubject, toSubject, actor)
		case OffboardingItemDiscrepancy:
			err = r.Offboarding.Discrepancies.HandoverDiscrepancy(ctx, item.ID, fromSubject, toSubject)
		case OffboardingItemCheque:
			err = r.Offboarding.Cheques.HandoverCheque(ctx, item.ID, fromSubject, toSubject, actor)
		case OffboardingItemAsset:
			err = r.Offboarding.Assets.HandoverAsset(ctx, item.ID, fromSubject, toSubject, actor)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
