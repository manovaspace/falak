package expenses

import (
	"context"
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// PayslipGate applies the finance permission rules to a payslip action. People
// calls it with the request, so a payslip is held to the same site scope and
// amount limit as a finance payment on the same account.
type PayslipGate struct {
	store *PostgresStore
}

// NewPayslipGate returns the payroll permission gate over the finance store.
func NewPayslipGate(store *PostgresStore) PayslipGate {
	return PayslipGate{store: store}
}

// CheckEntryPermission requires an organization-level finance permission. A
// site-scoped caller holds no organization-level grant, so it is refused.
func (g PayslipGate) CheckEntryPermission(ctx context.Context, perm authorization.Permission) error {
	if allowed, err := identity.ContextHasPermission(ctx, perm); err != nil || !allowed {
		return identity.ContextForbiddenError(ctx, perm)
	}
	return nil
}

// CheckPayslipPayment checks the method, the account and finance.payments.record
// on the account's site for the net amount. It runs before anything is written.
func (g PayslipGate) CheckPayslipPayment(ctx context.Context, accountID uuid.UUID, amountMinor int64, method string) error {
	if !ValidClosedPaymentMethod(method) {
		return apierr.New(fiber.StatusBadRequest, apierr.PaymentInvalidMethod, ErrPaymentClosedMethodInvalid.Error())
	}
	account, err := g.store.MoneyAccount(ctx, accountID)
	if err != nil {
		return paymentError(err, "unable to verify money account")
	}
	if !account.IsActive {
		return apierr.New(fiber.StatusBadRequest, apierr.AccountUnavailable, "money account is inactive")
	}
	if err := requireSitePermission(ctx, account.SiteID, identity.PermFinancePaymentsRecord); err != nil {
		return err
	}
	if err := requireAmountLimit(ctx, account.SiteID, identity.PermFinancePaymentsRecord, strconv.FormatInt(amountMinor, 10)); err != nil {
		return payslipAmountLimitError(ctx, err)
	}
	return nil
}

func payslipAmountLimitError(ctx context.Context, err error) error {
	var exceeded *amountLimitExceededError
	if errors.As(err, &exceeded) {
		var limitOut any = exceeded.Limit.String()
		if exceeded.Limit.IsInt64() {
			limitOut = exceeded.Limit.Int64()
		}
		return &apierr.Failure{
			Status:          fiber.StatusForbidden,
			Code:            apierr.AmountLimitExceeded,
			Message:         exceeded.Error(),
			Reason:          "amount_limit_exceeded",
			LimitMinorUnits: limitOut,
			FixableBy:       identity.ContextFixableByRoles(ctx, exceeded.Permission),
		}
	}
	return err
}

// CheckPayslipPaymentVoid applies the finance payment void rules to the payslip's
// payment: finance.payments.void on the payment's site and on the sites of the
// entries it settles, the same check a finance payment void makes.
func (g PayslipGate) CheckPayslipPaymentVoid(ctx context.Context, paymentID uuid.UUID) error {
	payment, err := g.store.GetFinancePayment(ctx, paymentID)
	if err != nil {
		return paymentError(err, "unable to load payment")
	}
	return requireVoidFinancePaymentPermissions(ctx, Handler{Store: g.store}, payment)
}
