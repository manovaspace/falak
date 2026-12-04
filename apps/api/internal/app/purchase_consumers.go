package app

import (
	"context"
	"errors"
	"log/slog"

	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// subscribePurchaseConsumers subscribes the bill-first purchase consumers in the
// modes that run their module. A malformed event is logged and acknowledged,
// because no retry can make it valid; any other error is returned so the transport
// redelivers the envelope.
func subscribePurchaseConsumers(ctx context.Context, bus messagebus.Bus, mode Mode, inv *inventory.PostgresStore, fin *expenses.PostgresStore, logger *slog.Logger) error {
	if mode == ModeAll || mode == ModeInventory {
		for _, subject := range []string{inventory.SubjectPurchasePosted, inventory.SubjectPurchaseVoided} {
			handler := func(ctx context.Context, env messagebus.Envelope) error {
				err := inv.ApplyPurchaseEvent(ctx, env)
				if errors.Is(err, inventory.ErrMalformedEvent) {
					inventory.LogMalformed(logger, env, err)
					return nil
				}
				return err
			}
			if err := bus.Subscribe(ctx, subject, handler); err != nil {
				return errors.New("purchase consumer initialization failed")
			}
		}
		logger.Info("inventory purchase consumer subscribed")
	}
	if mode == ModeAll || mode == ModeExpenses {
		for _, subject := range []string{expenses.SubjectReceiveRecorded, expenses.SubjectReceiveRefused, expenses.SubjectReceiveVoided} {
			handler := func(ctx context.Context, env messagebus.Envelope) error {
				var err error
				if env.Type == expenses.SubjectReceiveVoided {
					err = fin.ApplyReceiveVoided(ctx, env)
				} else {
					err = fin.ApplyReceiveOutcome(ctx, env)
				}
				if errors.Is(err, expenses.ErrReceiveMalformedEvent) {
					expenses.LogReceiveMalformed(logger, env, err)
					return nil
				}
				return err
			}
			if err := bus.Subscribe(ctx, subject, handler); err != nil {
				return errors.New("receive outcome consumer initialization failed")
			}
		}
		logger.Info("finance receive outcome consumer subscribed")
	}
	return nil
}
