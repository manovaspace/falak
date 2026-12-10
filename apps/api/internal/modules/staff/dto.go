package staff

import (
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/branding"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
)

// TenantSummaryDTO is one row in the staff tenant browser.
type TenantSummaryDTO struct {
	OrgID         uuid.UUID `json:"org_id"`
	Name          string    `json:"name"`
	Slug          string    `json:"slug"`
	PlanKey       string    `json:"plan_key"`
	PlanNameFA    string    `json:"plan_name_fa"`
	PlanNameEN    string    `json:"plan_name_en"`
	Status        string    `json:"status"`
	ActiveModules []string  `json:"active_modules"`
	ProvisionedAt time.Time `json:"provisioned_at"`
	// State is the effective subscription state: active, trial, suspended or
	// expired. An organization without a subscription row is active.
	State string `json:"state"`
	// EndsAt is the subscription end date, nil when it has none or no row.
	EndsAt *time.Time `json:"ends_at"`
	// LimitStatus is "ok", "near" (>= 80% of any limit), or "over" (>= 100% of any limit).
	LimitStatus string `json:"limit_status"`
	// LimitAlerts lists the meters currently near or over their effective limit.
	LimitAlerts []LimitAlertDTO `json:"limit_alerts,omitempty"`
}

// LimitAlertDTO describes a meter that is near or over its effective limit.
type LimitAlertDTO struct {
	Meter  string `json:"meter"`
	Used   int64  `json:"used"`
	Limit  int64  `json:"limit"`
	Status string `json:"status"`
}

// TenantListResponse contains tenant summaries and pagination totals.
type TenantListResponse struct {
	Items []TenantSummaryDTO `json:"items"`
	Total int64              `json:"total"`
}

// SubscriptionDTO describes the organization's plan subscription.
type SubscriptionDTO struct {
	PlanKey   string     `json:"plan_key"`
	Status    string     `json:"status"`
	StartedAt time.Time  `json:"started_at"`
	EndsAt    *time.Time `json:"ends_at"`
	ChangedBy string     `json:"changed_by"`
	Reason    string     `json:"reason"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// PlanDTO is one plan of the catalog. An inactive plan cannot be given to a new tenant.
type PlanDTO struct {
	Key     string    `json:"key"`
	NameFa  string    `json:"name_fa"`
	NameEn  string    `json:"name_en"`
	Modules []string  `json:"modules"`
	Limits  LimitsDTO `json:"limits"`
	Active  bool      `json:"active"`
}

func planDTO(plan entitlements.Plan) PlanDTO {
	modules := make([]string, 0, len(plan.Modules))
	for _, module := range plan.Modules {
		modules = append(modules, string(module))
	}
	return PlanDTO{
		Key:     plan.Key,
		NameFa:  plan.NameFa,
		NameEn:  plan.NameEn,
		Modules: modules,
		Limits:  FromDomainLimits(plan.Limits),
		Active:  plan.Active,
	}
}

// LimitsDTO is the 4 billable meters limits representation.
type LimitsDTO struct {
	Seats            *int64 `json:"seats"`
	ActiveItems      *int64 `json:"active_items"`
	ExpensesPerMonth *int64 `json:"expenses_per_month"`
	StorageBytes     *int64 `json:"storage_bytes"`
}

func FromDomainLimits(l entitlements.Limits) LimitsDTO {
	return LimitsDTO{
		Seats:            l.Seats,
		ActiveItems:      l.ActiveItems,
		ExpensesPerMonth: l.ExpensesPerMonth,
		StorageBytes:     l.StorageBytes,
	}
}

func (l LimitsDTO) ToDomainLimits() entitlements.Limits {
	return entitlements.Limits{
		Seats:            l.Seats,
		ActiveItems:      l.ActiveItems,
		ExpensesPerMonth: l.ExpensesPerMonth,
		StorageBytes:     l.StorageBytes,
	}
}

// ModuleStatusDTO is one launcher module status for the tenant.
type ModuleStatusDTO struct {
	Key           string `json:"key"`
	NameFA        string `json:"name_fa"`
	NameEN        string `json:"name_en"`
	DescriptionFA string `json:"description_fa"`
	DescriptionEN string `json:"description_en"`
	Icon          string `json:"icon"`
	State         string `json:"state"`
}

// OpenRequestDTO describes an open upgrade request on a tenant.
type OpenRequestDTO struct {
	ID        uuid.UUID `json:"id"`
	Module    string    `json:"module"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

// TenantDetailDTO provides full information on a single tenant.
type TenantDetailDTO struct {
	OrgID           uuid.UUID          `json:"org_id"`
	Name            string             `json:"name"`
	Slug            string             `json:"slug"`
	ProvisionedAt   time.Time          `json:"provisioned_at"`
	Subscription    SubscriptionDTO    `json:"subscription"`
	EffectiveLimits LimitsDTO          `json:"effective_limits"`
	Overrides       *LimitsDTO         `json:"overrides,omitempty"`
	Usage           entitlements.Usage `json:"usage"`
	Modules         []ModuleStatusDTO  `json:"modules"`
	OpenRequests    []OpenRequestDTO   `json:"open_requests"`
	Branding        *branding.Response `json:"branding,omitempty"`
	// Domain is the live registration state of the tenant host. Only the tenant
	// read sets it.
	Domain *DomainStatusDTO `json:"domain,omitempty"`
}

// UpdateSubscriptionRequest is the payload for changing a tenant's subscription.
type UpdateSubscriptionRequest struct {
	PlanKey string     `json:"plan_key"`
	Status  string     `json:"status"`
	EndsAt  *time.Time `json:"ends_at,omitempty"`
	Reason  string     `json:"reason"`
}

// UpdateLimitsRequest is the payload for overriding a tenant's limits.
type UpdateLimitsRequest struct {
	Limits LimitsDTO `json:"limits"`
	Reason string    `json:"reason"`
}

// ToggleModuleRequest is the payload for staff emergency module switch.
type ToggleModuleRequest struct {
	Enabled bool   `json:"enabled"`
	Reason  string `json:"reason"`
}

// ModuleRequestItemDTO is one row in the staff module requests inbox.
type ModuleRequestItemDTO struct {
	ID             uuid.UUID  `json:"id"`
	OrgID          uuid.UUID  `json:"org_id"`
	OrgName        string     `json:"org_name"`
	OrgSlug        string     `json:"org_slug"`
	Module         string     `json:"module"`
	RequestedBy    string     `json:"requested_by"`
	Note           string     `json:"note"`
	Status         string     `json:"status"`
	ResolvedBy     string     `json:"resolved_by,omitempty"`
	ResolutionNote string     `json:"resolution_note,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
}

// ResolveRequestRequest is the payload for resolving a module upgrade request.
type ResolveRequestRequest struct {
	Status         string `json:"status"` // "approved" or "declined"
	ResolutionNote string `json:"resolution_note"`
	Reason         string `json:"reason"`
}

// AuditItemDTO is one row of the staff platform audit timeline.
type AuditItemDTO struct {
	ID           uuid.UUID `json:"id"`
	OrgID        uuid.UUID `json:"org_id"`
	ActorSubject string    `json:"actor_subject"`
	Action       string    `json:"action"`
	TargetType   string    `json:"target_type"`
	TargetID     string    `json:"target_id"`
	Before       any       `json:"before"`
	After        any       `json:"after"`
	Reason       string    `json:"reason"`
	CreatedAt    time.Time `json:"created_at"`
}

// CreateRateQuoteRequest is the payload for inserting a manual platform rate quote.
type CreateRateQuoteRequest struct {
	Unit      string `json:"unit"`
	RateInIRR string `json:"rate_in_irr"`
	QuotedAt  string `json:"quoted_at"`
	Reason    string `json:"reason"`
}

// CreatePlanRequest is the payload for creating a catalog plan.
type CreatePlanRequest struct {
	Key     string    `json:"key"`
	NameFa  string    `json:"name_fa"`
	NameEn  string    `json:"name_en"`
	Modules []string  `json:"modules"`
	Limits  LimitsDTO `json:"limits"`
	Reason  string    `json:"reason"`
}

// UpdatePlanRequest is the payload for editing a catalog plan.
type UpdatePlanRequest struct {
	NameFa  string    `json:"name_fa"`
	NameEn  string    `json:"name_en"`
	Modules []string  `json:"modules"`
	Limits  LimitsDTO `json:"limits"`
	Active  *bool     `json:"active,omitempty"`
	Reason  string    `json:"reason"`
}

// RetirePlanRequest is the payload for retiring a catalog plan.
type RetirePlanRequest struct {
	Reason string `json:"reason"`
}

// UsagePointDTO is one daily bucket of meter deltas for an organization.
type UsagePointDTO struct {
	Date         string `json:"date"`
	Seats        int64  `json:"seats"`
	ActiveItems  int64  `json:"active_items"`
	Expenses     int64  `json:"expenses"`
	StorageBytes int64  `json:"storage_bytes"`
}

// TenantUsageResponse returns current usage projections and daily meter deltas over time.
type TenantUsageResponse struct {
	OrgID   uuid.UUID                `json:"org_id"`
	From    time.Time                `json:"from"`
	To      time.Time                `json:"to"`
	Current metering.UsageProjection `json:"current"`
	Series  []UsagePointDTO          `json:"series"`
}

// UpdateReportSourceRequest is the payload for switching a tenant's ledger report source.
type UpdateReportSourceRequest struct {
	ReportSource string `json:"report_source"`
	Reason       string `json:"reason"`
}

// ReportSourceResponse returns the tenant's updated ledger report source.
type ReportSourceResponse struct {
	OrgID        uuid.UUID `json:"org_id"`
	ReportSource string    `json:"report_source"`
}
