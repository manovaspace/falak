package staff

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/branding"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/metering"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// RateQuoteWriter inserts staff-authored manual rate quotes into the platform rates store.
type RateQuoteWriter interface {
	InsertManualQuote(ctx context.Context, in rates.ManualQuoteInput) (rates.RateQuote, error)
}

// UsageReader reads current usage projections and daily meter history for an organization.
type UsageReader interface {
	GetProjection(ctx context.Context, orgID uuid.UUID) (metering.UsageProjection, error)
	GetUsageHistory(ctx context.Context, orgID uuid.UUID, from, to time.Time) ([]metering.UsageHistoryPoint, error)
}

// BrandingReader reads an organization's branding configuration for preview.
type BrandingReader interface {
	Get(ctx context.Context) (branding.Record, error)
}

// ReportSourceWriter updates an organization's ledger report source flag.
type ReportSourceWriter interface {
	SetReportSource(ctx context.Context, orgID uuid.UUID, source string) (string, error)
}

// Store aggregates the store operations the staff handler needs.
type Store interface {
	// Provisioning
	GetOrg(ctx context.Context, orgID uuid.UUID) (provisioning.OrgRecord, error)
	ListOrgs(ctx context.Context, filter provisioning.OrgFilter, limit, offset int) ([]provisioning.OrgRecord, int64, error)

	// Entitlements & Subscriptions
	GetSubscription(ctx context.Context, orgID uuid.UUID) (*entitlements.Subscription, error)
	ListSubscriptions(ctx context.Context) ([]entitlements.Subscription, error)
	SetSubscription(ctx context.Context, orgID uuid.UUID, planKey, status, actor, reason string) (entitlements.Subscription, error)
	ListPlans(ctx context.Context) ([]entitlements.Plan, error)
	GetPlan(ctx context.Context, key string) (entitlements.Plan, error)
	UpsertPlan(ctx context.Context, plan entitlements.Plan) (entitlements.Plan, error)
	RecordStaffAudit(ctx context.Context, orgID uuid.UUID, entry iamaudit.Entry) error
	EffectiveLimits(ctx context.Context, orgID uuid.UUID) (entitlements.Limits, error)
	GetLimitOverrides(ctx context.Context, orgID uuid.UUID) (entitlements.LimitOverrides, bool, error)
	SetLimitOverrides(ctx context.Context, orgID uuid.UUID, limits entitlements.Limits, actor, reason string) (entitlements.LimitOverrides, error)
	PlanStatus(ctx context.Context, orgID uuid.UUID, usages planlimits.Usages) (entitlements.PlanStatus, error)
	ModuleStatuses(ctx context.Context, orgID uuid.UUID) ([]entitlements.ModuleStatus, error)
	EnableByStaff(ctx context.Context, orgID uuid.UUID, module entitlements.Module, actor, reason string) error
	DisableByStaff(ctx context.Context, orgID uuid.UUID, module entitlements.Module, actor, reason string) error
	ListModuleRequests(ctx context.Context) ([]entitlements.ModuleRequest, error)
	ResolveModuleRequest(ctx context.Context, orgID uuid.UUID, requestID uuid.UUID, approved bool, actor, note string) (entitlements.ModuleRequest, error)
}

// Handler serves all staff platform operations.
type Handler struct {
	Store Store
	Audit AuditReader
	// Usages holds the live counter of each plan meter. It is the same value
	// the launcher handler gets, so the console shows what is enforced.
	Usages planlimits.Usages
	// Tenants provisions the tenants the console creates and writes their audit rows.
	Tenants TenantStore
	// GatewayURL and Client reach the Orbit Auth staff organization routes. An
	// empty GatewayURL answers 503 on those routes. A nil Client gets an 8 second timeout.
	GatewayURL string
	Client     *http.Client
	// TenantURLTemplate is TENANT_URL_TEMPLATE, for example
	// https://{slug}.falak.demo.manova.space. It sets the invitation links.
	TenantURLTemplate string
	// Domains registers new tenant hostnames on Vercel for HTTP-01 TLS issuance.
	// Nil disables automatic domain registration.
	Domains DomainProvisioner
	// Rates records staff-authored manual reference rate quotes.
	Rates RateQuoteWriter
	// Usage reads per-org usage projections and daily meter history.
	Usage UsageReader
	// Branding reads per-org branding configuration for tenant detail preview.
	Branding BrandingReader
	// ReportSource switches a tenant's ledger report source ("entries" or "ledger").
	ReportSource ReportSourceWriter
}

// RegisterRoutes mounts staff API endpoints onto the router.
func (h Handler) RegisterRoutes(router fiber.Router) {
	router.Get("/tenants", h.listTenants)
	router.Get("/tenants/:id", h.getTenant)
	router.Post("/tenants", h.createTenant)
	router.Get("/tenants/:id/owners", h.listTenantOwners)
	router.Post("/tenants/:id/owner-invites", h.inviteTenantOwner)
	router.Post("/tenants/:id/domain", h.retryTenantDomain)
	router.Put("/tenants/:id/subscription", h.updateSubscription)
	router.Put("/tenants/:id/limits", h.updateLimits)
	router.Post("/tenants/:id/modules/:key/toggle", h.toggleModule)
	router.Put("/tenants/:id/ledger/report-source", h.updateReportSource)
	router.Get("/tenants/:id/usage", h.getTenantUsage)
	router.Get("/users", h.listUsers)
	router.Get("/users/:id", h.getUser)
	router.Post("/users/:id/disable", h.disableUser)
	router.Post("/users/:id/enable", h.enableUser)
	router.Get("/users/:id/events", h.listUserEvents)
	router.Get("/requests", h.listRequests)
	router.Post("/requests/:id/resolve", h.resolveRequest)
	router.Get("/plans", h.listPlans)
	router.Post("/plans", h.createPlan)
	router.Put("/plans/:key", h.updatePlan)
	router.Post("/plans/:key/retire", h.retirePlan)
	router.Get("/audit", h.listAudit)
	router.Post("/rate-quotes", h.createManualRateQuote)
}

// tenantStatusFilters are the effective states the status query parameter accepts.
var tenantStatusFilters = []string{
	string(entitlements.StateActive),
	string(entitlements.StateTrial),
	string(entitlements.StateSuspended),
	string(entitlements.StateExpired),
}

func (h Handler) listTenants(c fiber.Ctx) error {
	search := c.Query("search")
	if search == "" {
		search = c.Query("q")
	}
	statusFilter := strings.ToLower(c.Query("status"))
	planFilter := c.Query("plan")
	if statusFilter != "" && !slices.Contains(tenantStatusFilters, statusFilter) {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidFilter, "status must be one of active, trial, suspended, expired")
	}
	page, _ := strconv.Atoi(c.Query("page", "1"))
	pageSize, _ := strconv.Atoi(c.Query("page_size", "50"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize
	now := time.Now()

	// One query loads every subscription. The filter and the rows both read
	// this map, so the filter and the rows always agree.
	subscriptions, err := h.Store.ListSubscriptions(c.Context())
	if err != nil {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to list tenants")
	}
	subsByOrg := make(map[uuid.UUID]entitlements.Subscription, len(subscriptions))
	for _, sub := range subscriptions {
		subsByOrg[sub.OrgID] = sub
	}
	plans, err := h.Store.ListPlans(c.Context())
	if err != nil {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to list tenants")
	}
	plansByKey := make(map[string]entitlements.Plan, len(plans))
	for _, p := range plans {
		plansByKey[p.Key] = p
	}

	// Provisioning pages over the matching organizations, so the total and the
	// page size both describe the filtered set.
	filter := tenantFilter(subsByOrg, statusFilter, planFilter, now)
	filter.Search = search
	orgs, total, err := h.Store.ListOrgs(c.Context(), filter, pageSize, offset)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to list tenants")
	}

	items := make([]TenantSummaryDTO, 0, len(orgs))
	for _, o := range orgs {
		item := TenantSummaryDTO{
			OrgID:         o.OrgID,
			Name:          o.Name,
			Slug:          o.Slug,
			ProvisionedAt: o.ProvisionedAt,
			State:         string(entitlements.StateActive),
		}
		// An organization without a subscription row keeps its plan and status
		// fields empty; the write gate already treats it as active.
		if sub, ok := subsByOrg[o.OrgID]; ok {
			plan := plansByKey[sub.PlanKey]
			item.PlanKey = sub.PlanKey
			item.PlanNameFA = plan.NameFa
			item.PlanNameEN = plan.NameEn
			item.Status = sub.Status
			item.State = string(entitlements.EffectiveState(sub.Status, sub.EndsAt, now))
			item.EndsAt = sub.EndsAt
		}

		// TODO: batch module statuses across orgs if staff page sizes grow; bounded by page_size today.
		statuses, _ := h.Store.ModuleStatuses(c.Context(), o.OrgID)
		for _, st := range statuses {
			if st.State == entitlements.StateEnabled {
				item.ActiveModules = append(item.ActiveModules, string(st.Key))
			}
		}
		item.LimitStatus, item.LimitAlerts = evaluateTenantLimitStatus(c.Context(), h.Store, h.Usages, o.OrgID)
		items = append(items, item)
	}

	return c.JSON(TenantListResponse{
		Items: items,
		Total: total,
	})
}

// tenantFilter turns the status and plan query parameters into the provisioning
// filter, using the subscriptions already loaded for the request.
//
// status=active is written as an exclusion, not as the list of active ids. An
// organization without a subscription row is active, but it has no row to put
// in an allow-list, so the filter removes every organization whose effective
// state is not active and leaves the rows-less organizations in. Every other
// status, and every plan, is an allow-list over the subscription rows. A plan
// filter never matches an organization without a row, since it has no plan.
func tenantFilter(subs map[uuid.UUID]entitlements.Subscription, status, plan string, now time.Time) provisioning.OrgFilter {
	var filter provisioning.OrgFilter
	switch {
	case plan != "":
		filter.FilterOnly = true
		for id, sub := range subs {
			if !strings.EqualFold(sub.PlanKey, plan) {
				continue
			}
			if status != "" && string(entitlements.EffectiveState(sub.Status, sub.EndsAt, now)) != status {
				continue
			}
			filter.OnlyIDs = append(filter.OnlyIDs, id)
		}
	case status == string(entitlements.StateActive):
		for id, sub := range subs {
			if entitlements.EffectiveState(sub.Status, sub.EndsAt, now) != entitlements.StateActive {
				filter.ExceptIDs = append(filter.ExceptIDs, id)
			}
		}
	case status != "":
		filter.FilterOnly = true
		for id, sub := range subs {
			if string(entitlements.EffectiveState(sub.Status, sub.EndsAt, now)) == status {
				filter.OnlyIDs = append(filter.OnlyIDs, id)
			}
		}
	}
	return filter
}

func (h Handler) getTenant(c fiber.Ctx) error {
	orgID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidID, "invalid organization UUID")
	}

	detail, err := h.buildTenantDetail(c.Context(), orgID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return middleware.RespondError(c, fiber.StatusNotFound, apierr.TenantNotFound, "tenant does not exist")
		}
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to load tenant")
	}
	// The domain status is read live from Vercel here only. Every write answers
	// with buildTenantDetail, which must not wait on the provider.
	domain := h.currentDomainStatus(c.Context(), orgID, detail.Slug)
	detail.Domain = &domain
	return c.JSON(detail)
}

func (h Handler) buildTenantDetail(ctx context.Context, orgID uuid.UUID) (TenantDetailDTO, error) {
	org, err := h.Store.GetOrg(ctx, orgID)
	if err != nil {
		return TenantDetailDTO{}, err
	}
	sub, err := h.Store.GetSubscription(ctx, orgID)
	if err != nil {
		return TenantDetailDTO{}, err
	}
	if sub == nil {
		return TenantDetailDTO{}, fmt.Errorf("subscription for org %s not found", orgID)
	}
	effectiveLimits, err := h.Store.EffectiveLimits(ctx, orgID)
	if err != nil {
		return TenantDetailDTO{}, err
	}
	overrides, hasOverrides, err := h.Store.GetLimitOverrides(ctx, orgID)
	if err != nil {
		return TenantDetailDTO{}, err
	}
	var overridesDTO *LimitsDTO
	if hasOverrides {
		d := FromDomainLimits(overrides.Limits)
		overridesDTO = &d
	}
	planStatus, err := h.Store.PlanStatus(ctx, orgID, h.Usages)
	if err != nil {
		return TenantDetailDTO{}, err
	}
	usage := usageFromMeters(planStatus.Meters)
	statuses, _ := h.Store.ModuleStatuses(ctx, orgID)
	var moduleDTOs []ModuleStatusDTO
	var openRequests []OpenRequestDTO

	for _, st := range statuses {
		moduleDTOs = append(moduleDTOs, ModuleStatusDTO{
			Key:           string(st.Key),
			NameFA:        st.NameFA,
			NameEN:        st.NameEN,
			DescriptionFA: st.DescriptionFA,
			DescriptionEN: st.DescriptionEN,
			Icon:          st.Icon,
			State:         st.State,
		})
		if st.Request != nil {
			openRequests = append(openRequests, OpenRequestDTO{
				ID:        st.Request.ID,
				Module:    string(st.Key),
				CreatedAt: st.Request.CreatedAt,
			})
		}
	}

	var brandingSummary *branding.Response
	if h.Branding != nil {
		if record, err := h.Branding.Get(tenancy.WithOrg(ctx, orgID)); err == nil {
			look := branding.ResponseFor(record)
			look.LogoURL, look.IconURL = nil, nil
			if org.Slug != "" {
				if record.LogoKey != nil {
					u := "/api/v1/public/tenants/" + org.Slug + "/logo"
					look.LogoURL = &u
				}
				if record.IconKey != nil {
					u := "/api/v1/public/tenants/" + org.Slug + "/icon"
					look.IconURL = &u
				}
			}
			brandingSummary = &look
		}
	}

	return TenantDetailDTO{
		OrgID:         org.OrgID,
		Name:          org.Name,
		Slug:          org.Slug,
		ProvisionedAt: org.ProvisionedAt,
		Subscription: SubscriptionDTO{
			PlanKey:   sub.PlanKey,
			Status:    sub.Status,
			StartedAt: sub.StartedAt,
			EndsAt:    sub.EndsAt,
			ChangedBy: sub.ChangedBy,
			Reason:    sub.Reason,
			UpdatedAt: sub.UpdatedAt,
		},
		EffectiveLimits: FromDomainLimits(effectiveLimits),
		Overrides:       overridesDTO,
		Usage:           usage,
		Modules:         moduleDTOs,
		OpenRequests:    openRequests,
		Branding:        brandingSummary,
	}, nil
}

func evaluateTenantLimitStatus(ctx context.Context, store Store, usages planlimits.Usages, orgID uuid.UUID) (string, []LimitAlertDTO) {
	planStatus, err := store.PlanStatus(ctx, orgID, usages)
	if err != nil {
		return "ok", nil
	}
	overall := "ok"
	var alerts []LimitAlertDTO
	for _, m := range planStatus.Meters {
		if m.Limit == nil {
			continue
		}
		limit := *m.Limit
		switch {
		case (limit == 0 && m.Used > 0) || (limit > 0 && m.Used >= limit):
			overall = "over"
			alerts = append(alerts, LimitAlertDTO{
				Meter:  string(m.Meter),
				Used:   m.Used,
				Limit:  limit,
				Status: "over",
			})
		case limit > 0 && m.Used*100 >= limit*80:
			if overall != "over" {
				overall = "near"
			}
			alerts = append(alerts, LimitAlertDTO{
				Meter:  string(m.Meter),
				Used:   m.Used,
				Limit:  limit,
				Status: "near",
			})
		}
	}
	return overall, alerts
}

// usageFromMeters maps the live meter counters to the usage DTO. UpdatedAt has
// no live source, so it stays zero.
func usageFromMeters(meters []entitlements.MeterStatus) entitlements.Usage {
	var usage entitlements.Usage
	for _, m := range meters {
		switch m.Meter {
		case planlimits.MeterSeats:
			usage.Seats = m.Used
		case planlimits.MeterActiveItems:
			usage.ActiveItems = m.Used
		case planlimits.MeterExpensesPerMonth:
			usage.ExpensesPerMonth = m.Used
		case planlimits.MeterStorageBytes:
			usage.StorageBytes = m.Used
		}
	}
	return usage
}

func (h Handler) updateSubscription(c fiber.Ctx) error {
	orgID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidID, "invalid organization UUID")
	}
	actor, _ := StaffSubjectFrom(c.Context())

	var req UpdateSubscriptionRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidBody, "malformed request payload")
	}
	reason, err := entitlements.ValidateReason(req.Reason)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.ReasonRequired, "reason of at least 3 characters is required")
	}

	if _, err := h.Store.SetSubscription(c.Context(), orgID, req.PlanKey, req.Status, actor, reason); err != nil {
		if errors.Is(err, entitlements.ErrPlanNotFound) {
			return middleware.RespondError(c, fiber.StatusNotFound, apierr.PlanNotFound, "plan does not exist")
		}
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to update subscription")
	}

	detail, err := h.buildTenantDetail(c.Context(), orgID)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to load updated tenant")
	}
	return c.JSON(detail)
}

func (h Handler) updateLimits(c fiber.Ctx) error {
	orgID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidID, "invalid organization UUID")
	}
	actor, _ := StaffSubjectFrom(c.Context())

	var req UpdateLimitsRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidBody, "malformed request payload")
	}
	reason, err := entitlements.ValidateReason(req.Reason)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.ReasonRequired, "reason of at least 3 characters is required")
	}

	limits := req.Limits.ToDomainLimits()
	if _, err := h.Store.SetLimitOverrides(c.Context(), orgID, limits, actor, reason); err != nil {
		if errors.Is(err, entitlements.ErrInvalidLimits) {
			return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidLimits, "limit cannot be negative")
		}
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to update limits")
	}

	detail, err := h.buildTenantDetail(c.Context(), orgID)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to load updated tenant")
	}
	return c.JSON(detail)
}

func (h Handler) toggleModule(c fiber.Ctx) error {
	orgID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidID, "invalid organization UUID")
	}
	moduleKey := c.Params("key")
	module, err := entitlements.ParseModule(moduleKey)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidModule, "unknown module key")
	}
	actor, _ := StaffSubjectFrom(c.Context())

	var req ToggleModuleRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidBody, "malformed request payload")
	}
	reason, err := entitlements.ValidateReason(req.Reason)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.ReasonRequired, "reason of at least 3 characters is required")
	}

	// Verify plan allows the module before enabling
	sub, err := h.Store.GetSubscription(c.Context(), orgID)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.TenantNotFound, "tenant does not exist")
	}
	plan, err := h.Store.GetPlan(c.Context(), sub.PlanKey)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to load plan")
	}
	inPlan := false
	for _, m := range plan.Modules {
		if m == module {
			inPlan = true
			break
		}
	}

	if req.Enabled {
		if !inPlan {
			return middleware.RespondError(c, fiber.StatusConflict, apierr.ModuleNotInPlan, "module is not allowed by the tenant's current plan; update plan first")
		}
		if err := h.Store.EnableByStaff(c.Context(), orgID, module, actor, reason); err != nil {
			return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to enable module")
		}
	} else {
		if err := h.Store.DisableByStaff(c.Context(), orgID, module, actor, reason); err != nil {
			return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to disable module")
		}
	}

	detail, err := h.buildTenantDetail(c.Context(), orgID)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to load updated tenant")
	}
	return c.JSON(detail)
}

func (h Handler) listRequests(c fiber.Ctx) error {
	statusFilter := c.Query("status")
	requests, err := h.Store.ListModuleRequests(c.Context())
	if err != nil {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to list requests")
	}

	items := make([]ModuleRequestItemDTO, 0, len(requests))
	for _, r := range requests {
		if statusFilter != "" && !strings.EqualFold(r.Status, statusFilter) {
			continue
		}
		org, _ := h.Store.GetOrg(c.Context(), r.OrgID)
		items = append(items, ModuleRequestItemDTO{
			ID:             r.ID,
			OrgID:          r.OrgID,
			OrgName:        org.Name,
			OrgSlug:        org.Slug,
			Module:         string(r.Module),
			RequestedBy:    r.RequestedBy,
			Note:           r.Note,
			Status:         r.Status,
			ResolvedBy:     r.ResolvedBy,
			ResolutionNote: r.ResolutionNote,
			CreatedAt:      r.CreatedAt,
			ResolvedAt:     r.ResolvedAt,
		})
	}
	return c.JSON(fiber.Map{
		"items": items,
		"total": len(items),
	})
}

func (h Handler) resolveRequest(c fiber.Ctx) error {
	reqID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidID, "invalid request UUID")
	}
	actor, _ := StaffSubjectFrom(c.Context())

	var req ResolveRequestRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidBody, "malformed request payload")
	}
	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status != entitlements.RequestApproved && status != entitlements.RequestDeclined {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidStatus, "status must be 'approved' or 'declined'")
	}
	_, err = entitlements.ValidateReason(req.Reason)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.ReasonRequired, "reason of at least 3 characters is required")
	}

	// Find request
	requests, err := h.Store.ListModuleRequests(c.Context())
	if err != nil {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to list requests")
	}
	var target *entitlements.ModuleRequest
	for _, r := range requests {
		if r.ID == reqID {
			target = &r
			break
		}
	}
	if target == nil {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.RequestNotFound, "module request not found")
	}
	if target.Status != entitlements.RequestOpen {
		return middleware.RespondError(c, fiber.StatusConflict, apierr.RequestAlreadyResolved, "module request has already been resolved")
	}

	note := strings.TrimSpace(req.ResolutionNote)
	if note == "" {
		note = req.Reason
	}
	resolved, err := h.Store.ResolveModuleRequest(c.Context(), target.OrgID, reqID, status == "approved", actor, note)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to resolve request")
	}

	org, _ := h.Store.GetOrg(c.Context(), target.OrgID)
	return c.JSON(ModuleRequestItemDTO{
		ID:             resolved.ID,
		OrgID:          resolved.OrgID,
		OrgName:        org.Name,
		OrgSlug:        org.Slug,
		Module:         string(resolved.Module),
		RequestedBy:    resolved.RequestedBy,
		Note:           resolved.Note,
		Status:         resolved.Status,
		ResolvedBy:     resolved.ResolvedBy,
		ResolutionNote: resolved.ResolutionNote,
		CreatedAt:      resolved.CreatedAt,
		ResolvedAt:     resolved.ResolvedAt,
	})
}

func (h Handler) listPlans(c fiber.Ctx) error {
	plans, err := h.Store.ListPlans(c.Context())
	if err != nil {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to list plans")
	}
	items := make([]PlanDTO, 0, len(plans))
	for _, plan := range plans {
		items = append(items, planDTO(plan))
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h Handler) createPlan(c fiber.Ctx) error {
	actor, _ := StaffSubjectFrom(c.Context())
	var req CreatePlanRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidBody, "malformed request payload")
	}
	reason, err := entitlements.ValidateReason(req.Reason)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.ReasonRequired, "reason of at least 3 characters is required")
	}
	key, err := entitlements.ParsePlanKey(req.Key)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidRequest, err.Error())
	}

	if _, err := h.Store.GetPlan(c.Context(), key); err == nil {
		return middleware.RespondError(c, fiber.StatusConflict, apierr.Conflict, "plan already exists")
	} else if !errors.Is(err, entitlements.ErrPlanNotFound) {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to check existing plan")
	}

	modules := make([]entitlements.Module, 0, len(req.Modules))
	for _, m := range req.Modules {
		modules = append(modules, entitlements.Module(m))
	}
	plan := entitlements.Plan{
		Key:     key,
		NameFa:  strings.TrimSpace(req.NameFa),
		NameEn:  strings.TrimSpace(req.NameEn),
		Modules: modules,
		Limits:  req.Limits.ToDomainLimits(),
		Active:  true,
	}
	if err := entitlements.ValidatePlan(plan); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidRequest, err.Error())
	}
	created, err := h.Store.UpsertPlan(c.Context(), plan)
	if err != nil {
		if errors.Is(err, entitlements.ErrInvalidPlan) || errors.Is(err, entitlements.ErrUnknownModule) {
			return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidRequest, err.Error())
		}
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to create plan")
	}
	dto := planDTO(created)
	if err := h.Store.RecordStaffAudit(c.Context(), uuid.Nil, iamaudit.Entry{
		ActorSubject: actor,
		Action:       iamaudit.ActionPlanCreated,
		TargetType:   "plan",
		TargetID:     created.Key,
		After:        dto,
		Reason:       reason,
	}); err != nil {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to record plan audit")
	}
	return c.Status(fiber.StatusCreated).JSON(dto)
}

func (h Handler) updatePlan(c fiber.Ctx) error {
	actor, _ := StaffSubjectFrom(c.Context())
	key, err := entitlements.ParsePlanKey(c.Params("key"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidRequest, err.Error())
	}
	var req UpdatePlanRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidBody, "malformed request payload")
	}
	reason, err := entitlements.ValidateReason(req.Reason)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.ReasonRequired, "reason of at least 3 characters is required")
	}

	existing, err := h.Store.GetPlan(c.Context(), key)
	if err != nil {
		if errors.Is(err, entitlements.ErrPlanNotFound) {
			return middleware.RespondError(c, fiber.StatusNotFound, apierr.PlanNotFound, "plan not found")
		}
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to load plan")
	}

	modules := make([]entitlements.Module, 0, len(req.Modules))
	for _, m := range req.Modules {
		modules = append(modules, entitlements.Module(m))
	}
	active := existing.Active
	if req.Active != nil {
		active = *req.Active
	}
	plan := entitlements.Plan{
		Key:     existing.Key,
		NameFa:  strings.TrimSpace(req.NameFa),
		NameEn:  strings.TrimSpace(req.NameEn),
		Modules: modules,
		Limits:  req.Limits.ToDomainLimits(),
		Active:  active,
	}
	if err := entitlements.ValidatePlan(plan); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidRequest, err.Error())
	}
	updated, err := h.Store.UpsertPlan(c.Context(), plan)
	if err != nil {
		if errors.Is(err, entitlements.ErrInvalidPlan) || errors.Is(err, entitlements.ErrUnknownModule) {
			return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidRequest, err.Error())
		}
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to update plan")
	}
	beforeDTO := planDTO(existing)
	afterDTO := planDTO(updated)
	if err := h.Store.RecordStaffAudit(c.Context(), uuid.Nil, iamaudit.Entry{
		ActorSubject: actor,
		Action:       iamaudit.ActionPlanUpdated,
		TargetType:   "plan",
		TargetID:     updated.Key,
		Before:       beforeDTO,
		After:        afterDTO,
		Reason:       reason,
	}); err != nil {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to record plan audit")
	}
	return c.JSON(afterDTO)
}

func (h Handler) retirePlan(c fiber.Ctx) error {
	actor, _ := StaffSubjectFrom(c.Context())
	key, err := entitlements.ParsePlanKey(c.Params("key"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidRequest, err.Error())
	}
	var req RetirePlanRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidBody, "malformed request payload")
	}
	reason, err := entitlements.ValidateReason(req.Reason)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.ReasonRequired, "reason of at least 3 characters is required")
	}

	existing, err := h.Store.GetPlan(c.Context(), key)
	if err != nil {
		if errors.Is(err, entitlements.ErrPlanNotFound) {
			return middleware.RespondError(c, fiber.StatusNotFound, apierr.PlanNotFound, "plan not found")
		}
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to load plan")
	}
	if !existing.Active {
		return middleware.RespondError(c, fiber.StatusConflict, apierr.Conflict, "plan is already retired")
	}

	retired := existing
	retired.Active = false
	updated, err := h.Store.UpsertPlan(c.Context(), retired)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to retire plan")
	}
	beforeDTO := planDTO(existing)
	afterDTO := planDTO(updated)
	if err := h.Store.RecordStaffAudit(c.Context(), uuid.Nil, iamaudit.Entry{
		ActorSubject: actor,
		Action:       iamaudit.ActionPlanRetired,
		TargetType:   "plan",
		TargetID:     updated.Key,
		Before:       beforeDTO,
		After:        afterDTO,
		Reason:       reason,
	}); err != nil {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to record plan audit")
	}
	return c.JSON(afterDTO)
}

func (h Handler) getTenantUsage(c fiber.Ctx) error {
	if h.Usage == nil {
		return middleware.RespondError(c, fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "metering store is not configured")
	}
	orgID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidID, "invalid tenant UUID")
	}
	if _, err := h.Store.GetOrg(c.Context(), orgID); err != nil {
		return middleware.RespondError(c, fiber.StatusNotFound, apierr.TenantNotFound, "tenant does not exist")
	}

	nowUTC := time.Now().UTC()
	toTime := nowUTC.Truncate(24 * time.Hour).Add(24 * time.Hour)
	if toRaw := strings.TrimSpace(c.Query("to")); toRaw != "" {
		parsed, err := parseUsageBound(toRaw, true)
		if err != nil {
			return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidDate, "to must be a valid YYYY-MM-DD date or RFC 3339 timestamp")
		}
		toTime = parsed
	}
	fromTime := toTime.AddDate(0, 0, -30)
	if fromRaw := strings.TrimSpace(c.Query("from")); fromRaw != "" {
		parsed, err := parseUsageBound(fromRaw, false)
		if err != nil {
			return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidDate, "from must be a valid YYYY-MM-DD date or RFC 3339 timestamp")
		}
		fromTime = parsed
	}
	if !fromTime.Before(toTime) || toTime.Sub(fromTime) > 366*24*time.Hour {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidDate, "usage range must be between 1 second and 366 days")
	}

	proj, err := h.Usage.GetProjection(c.Context(), orgID)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to load usage projection")
	}
	history, err := h.Usage.GetUsageHistory(c.Context(), orgID, fromTime, toTime)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to load usage history")
	}
	series := make([]UsagePointDTO, 0, len(history))
	for _, pt := range history {
		series = append(series, UsagePointDTO{
			Date:         pt.Date,
			Seats:        pt.Seats,
			ActiveItems:  pt.ActiveItems,
			Expenses:     pt.Expenses,
			StorageBytes: pt.StorageBytes,
		})
	}
	return c.JSON(TenantUsageResponse{
		OrgID:   orgID,
		From:    fromTime,
		To:      toTime,
		Current: proj,
		Series:  series,
	})
}

func parseUsageBound(raw string, endOfDay bool) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UTC(), nil
	}
	d, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return time.Time{}, err
	}
	d = d.UTC()
	if endOfDay {
		return d.Add(24 * time.Hour), nil
	}
	return d, nil
}

func (h Handler) listAudit(c fiber.Ctx) error {
	var targetOrg *uuid.UUID
	if orgStr := c.Query("org_id"); orgStr != "" {
		parsed, err := uuid.Parse(orgStr)
		if err != nil {
			return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidFilter, "org_id is malformed")
		}
		targetOrg = &parsed
	}
	action := c.Query("action")
	var before *time.Time
	if beforeStr := c.Query("before"); beforeStr != "" {
		parsed, err := time.Parse(time.RFC3339, beforeStr)
		if err != nil {
			return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidFilter, "before is malformed")
		}
		before = &parsed
	}
	limit, _ := strconv.Atoi(c.Query("limit", "50"))

	items, err := h.Audit.ListAudit(c.Context(), targetOrg, action, before, limit)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to list audit records")
	}
	return c.JSON(fiber.Map{"items": items})
}

func (h Handler) createManualRateQuote(c fiber.Ctx) error {
	if h.Rates == nil {
		return middleware.RespondError(c, fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "rate store is not configured")
	}
	actor, _ := StaffSubjectFrom(c.Context())

	var req CreateRateQuoteRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidBody, "malformed request payload")
	}
	quotedAt, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(req.QuotedAt))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidDate, "quoted_at must be a valid RFC 3339 timestamp")
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.ReasonRequired, "reason is required")
	}
	if len([]rune(reason)) > 500 {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidReason, "reason must be at most 500 characters")
	}
	if strings.TrimSpace(req.Unit) == "" {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidRequest, "unit is required")
	}

	quote, err := h.Rates.InsertManualQuote(c.Context(), rates.ManualQuoteInput{
		UnitCode:  req.Unit,
		RateInIRR: req.RateInIRR,
		QuotedAt:  quotedAt.UTC(),
		Actor:     actor,
		Reason:    reason,
	})
	if err != nil {
		switch {
		case errors.Is(err, rates.ErrUnknownUnit):
			return middleware.RespondError(c, fiber.StatusNotFound, apierr.ValuationUnitNotFound, "unknown reference unit")
		case errors.Is(err, rates.ErrInvalidQuoteRate):
			return middleware.RespondError(c, fiber.StatusBadRequest, apierr.ValuationRateInvalid, "rate_in_irr must be a positive decimal with at most 4 fractional digits")
		case errors.Is(err, rates.ErrInvalidQuoteReason):
			return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidReason, "reason must be between 1 and 500 characters")
		case errors.Is(err, rates.ErrInvalidQuoteActor):
			return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidSubject, "staff actor is required")
		case errors.Is(err, rates.ErrQuoteConflict):
			return middleware.RespondError(c, fiber.StatusConflict, apierr.Conflict, "a manual quote already exists for this unit and timestamp")
		default:
			return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to record manual rate quote")
		}
	}
	return c.Status(fiber.StatusCreated).JSON(quote)
}

func (h Handler) updateReportSource(c fiber.Ctx) error {
	if h.ReportSource == nil {
		return middleware.RespondError(c, fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "ledger report source is not configured")
	}
	orgID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidID, "invalid organization UUID")
	}
	actor, _ := StaffSubjectFrom(c.Context())

	var req UpdateReportSourceRequest
	if err := c.Bind().Body(&req); err != nil {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidBody, "malformed request payload")
	}
	source := strings.TrimSpace(req.ReportSource)
	if source != "entries" && source != "ledger" {
		return middleware.RespondError(c, fiber.StatusBadRequest, apierr.InvalidRequest, "report_source must be 'entries' or 'ledger'")
	}

	if h.Store != nil {
		if _, err := h.Store.GetOrg(c.Context(), orgID); err != nil {
			if strings.Contains(err.Error(), "not found") {
				return middleware.RespondError(c, fiber.StatusNotFound, apierr.TenantNotFound, "tenant does not exist")
			}
			return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to load tenant")
		}
	}

	stored, err := h.ReportSource.SetReportSource(c.Context(), orgID, source)
	if err != nil {
		return middleware.RespondError(c, fiber.StatusInternalServerError, apierr.InternalError, "unable to update report source")
	}
	if h.Store != nil {
		_ = h.Store.RecordStaffAudit(c.Context(), orgID, iamaudit.Entry{
			ActorSubject: actor,
			Action:       iamaudit.ActionStaffTenantReportSourceUpdate,
			TargetType:   "org",
			TargetID:     orgID.String(),
			After:        map[string]any{"report_source": stored},
			Reason:       strings.TrimSpace(req.Reason),
		})
	}
	return c.JSON(ReportSourceResponse{
		OrgID:        orgID,
		ReportSource: stored,
	})
}
