package expenses

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
)

type reconcileMoneyAccountRequest struct {
	CountedBalanceMinor *int64  `json:"counted_balance_minor"`
	Reason              *string `json:"reason"`
	ReconciledAt        *string `json:"reconciled_at"`
}

func (h Handler) createReconciliation(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid money account ID")
	}
	var req reconcileMoneyAccountRequest
	if err := c.Bind().Body(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid reconciliation body")
	}
	if req.CountedBalanceMinor == nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "counted_balance_minor is required")
	}

	reconciledAt := time.Now().UTC()
	if req.ReconciledAt != nil && strings.TrimSpace(*req.ReconciledAt) != "" {
		parsed, parseErr := time.Parse(time.RFC3339Nano, strings.TrimSpace(*req.ReconciledAt))
		if parseErr != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "reconciled_at must be an RFC 3339 instant with offset")
		}
		reconciledAt = parsed.UTC()
	}

	account, err := h.Store.MoneyAccount(c.Context(), id)
	if err != nil {
		return mapMoneyAccountStoreError(err, "unable to load money account")
	}
	if err := requireSitePermission(c, account.SiteID, identity.PermFinanceAccountsReconcile); err != nil {
		return err
	}

	created, err := h.Store.ReconcileMoneyAccount(c.Context(), ReconcileMoneyAccountInput{
		MoneyAccountID:      id,
		CountedBalanceMinor: *req.CountedBalanceMinor,
		Reason:              req.Reason,
		ReconciledAt:        reconciledAt,
		ActorSubject:        identity.Subject(c),
	})
	if err != nil {
		return mapReconciliationStoreError(err, "unable to reconcile money account")
	}
	return c.Status(fiber.StatusCreated).JSON(created)
}

func (h Handler) listReconciliations(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid money account ID")
	}
	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}

	account, err := h.Store.MoneyAccount(c.Context(), id)
	if err != nil {
		return mapMoneyAccountStoreError(err, "unable to load money account")
	}
	if err := requireSitePermission(c, account.SiteID, identity.PermFinanceAccountsRead); err != nil {
		return err
	}

	items, total, err := h.Store.ListReconciliations(c.Context(), id, page.PageSize, page.Offset())
	if err != nil {
		return mapReconciliationStoreError(err, "unable to list reconciliations")
	}
	return c.JSON(pagination.Result[Reconciliation]{
		Items:    items,
		Page:     page.Page,
		PageSize: page.PageSize,
		Total:    total,
	})
}

func mapReconciliationStoreError(err error, fallback string) error {
	switch {
	case errors.Is(err, ErrMoneyAccountNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.MoneyAccountNotFound, err.Error())
	case errors.Is(err, ErrReconciliationReasonRequired):
		return apierr.New(fiber.StatusBadRequest, apierr.ReasonRequired, err.Error())
	case errors.Is(err, ErrReconciliationReasonTooLong):
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidReason, err.Error())
	case errors.Is(err, ErrPeriodClosed):
		return apierr.New(fiber.StatusForbidden, apierr.PeriodClosed, err.Error())
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, fallback)
	}
}
