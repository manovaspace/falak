package app

import (
	"context"
	"errors"
	"log/slog"

	"github.com/manovaspace/falak/apps/api/internal/modules/assets"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// subscribeAssetConsumers subscribes the bill-driven asset consumers (manovaspace/falak#624)
// in the modes that run their module. The assets module (mounted in the default
// mode) consumes the finance asset-line events; finance (default and expenses modes)
// consumes the assets disposal. A malformed event is logged and acknowledged; any
// other error is returned so the transport retries it and then dead-letters it.
//
// Streams: finance.* and assets.* subjects need the JetStream streams "finance" and
// "assets". Subscribe creates a missing stream, so the first subscription in a
// process creates it. A subscribe error stops the process at start-up (run returns
// an error); with BUS_TRANSPORT=inproc there is no bus and no consumer runs.
func subscribeAssetConsumers(ctx context.Context, bus messagebus.Bus, mode Mode, assetStore *assets.PostgresStore, fin *expenses.PostgresStore, logger *slog.Logger) error {
	if mode == ModeAll {
		for _, subject := range []string{assets.SubjectAssetLinePosted, assets.SubjectAssetLineVoided} {
			subject := subject
			handler := func(ctx context.Context, env messagebus.Envelope) error {
				var err error
				if subject == assets.SubjectAssetLinePosted {
					err = assetStore.ApplyAssetLinePosted(ctx, env)
				} else {
					err = assetStore.ApplyAssetLineVoided(ctx, env)
				}
				if errors.Is(err, assets.ErrMalformedEvent) {
					logger.Warn("dropping malformed asset event", "subject", env.Type, "envelope_id", env.ID, "error", err.Error())
					return nil
				}
				return err
			}
			if err := bus.Subscribe(ctx, subject, handler); err != nil {
				return errors.New("asset line consumer initialization failed")
			}
		}
		logger.Info("assets bill consumers subscribed")
	}
	if mode == ModeAll || mode == ModeExpenses {
		handler := func(ctx context.Context, env messagebus.Envelope) error {
			err := fin.ApplyAssetDisposed(ctx, env)
			if errors.Is(err, expenses.ErrAssetMalformedEvent) {
				expenses.LogAssetMalformed(logger, env, err)
				return nil
			}
			return err
		}
		if err := bus.Subscribe(ctx, expenses.SubjectAssetDisposed, handler); err != nil {
			return errors.New("asset disposal consumer initialization failed")
		}
		logger.Info("finance asset disposal consumer subscribed")
	}
	return nil
}
