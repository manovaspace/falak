package discrepancies

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

// UnbilledSweeper opens unbilled_receive records for one organization as of a
// clock time (ADR-084). The expenses module implements it: it owns receipts.
type UnbilledSweeper interface {
	SweepUnbilledReceives(ctx context.Context, orgID uuid.UUID, asOf time.Time) (int, error)
}

// AgeingRunner executes NotifyOverdue immediately at startup and then on a
// fixed interval until its context is canceled (mirroring identity.ExpiryRunner).
// When an UnbilledSweeper is set, each run sweeps unbilled receives first.
type AgeingRunner struct {
	notifier OverdueNotifier
	orgs     OrgLister
	unbilled UnbilledSweeper
	interval time.Duration
	Now      func() time.Time
	logger   *slog.Logger
}

// NewAgeingRunner builds a daily overdue discrepancy notification runner.
// Non-positive intervals default to 24 hours.
func NewAgeingRunner(notifier OverdueNotifier, orgs OrgLister, interval time.Duration, logger *slog.Logger) *AgeingRunner {
	if interval <= 0 {
		interval = 24 * time.Hour
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &AgeingRunner{
		notifier: notifier,
		orgs:     orgs,
		interval: interval,
		Now:      time.Now,
		logger:   logger,
	}
}

// WithUnbilledSweeper sets the sweeper that opens unbilled_receive records on each
// run. A nil sweeper leaves the sweep out; the runner still notifies.
func (r *AgeingRunner) WithUnbilledSweeper(sweeper UnbilledSweeper) *AgeingRunner {
	r.unbilled = sweeper
	return r
}

// RunOnce runs one ageing sweep at the runner's current clock time: unbilled receives
// first, then overdue notifications.
func (r *AgeingRunner) RunOnce(ctx context.Context) (int, error) {
	clock := time.Now
	if r.Now != nil {
		clock = r.Now
	}
	asOf := clock().UTC()
	r.sweepUnbilled(ctx, asOf)
	if r.notifier == nil {
		return 0, nil
	}
	return r.notifier.NotifyOverdue(ctx, r.orgs, asOf)
}

// sweepUnbilled runs the unbilled sweep for every organization. One failing
// organization is logged and does not stop the others.
func (r *AgeingRunner) sweepUnbilled(ctx context.Context, asOf time.Time) {
	if r.unbilled == nil || r.orgs == nil {
		return
	}
	ids, err := r.orgs.ListOrgIDs(ctx)
	if err != nil {
		r.logger.Warn("unbilled receive sweep could not list organizations", "error", err.Error())
		return
	}
	for _, orgID := range ids {
		opened, err := r.unbilled.SweepUnbilledReceives(ctx, orgID, asOf)
		if err != nil {
			r.logger.Warn("unbilled receive sweep failed", "org_id", orgID.String(), "error", err.Error())
			continue
		}
		if opened > 0 {
			r.logger.Info("unbilled receive sweep opened discrepancies", "org_id", orgID.String(), "count", opened)
		}
	}
}

// Run executes one initial sweep and then ticks every interval until ctx ends.
func (r *AgeingRunner) Run(ctx context.Context) {
	r.tick(ctx)
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.tick(ctx)
		}
	}
}

func (r *AgeingRunner) tick(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	sent, err := r.RunOnce(ctx)
	if err != nil {
		r.logger.Warn("discrepancy ageing sweep failed", "error", err.Error())
		return
	}
	if sent > 0 {
		r.logger.Info("discrepancy ageing sweep sent overdue notifications", "count", sent)
	}
}
