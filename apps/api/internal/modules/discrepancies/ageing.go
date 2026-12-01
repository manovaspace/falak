package discrepancies

import (
	"context"
	"log/slog"
	"time"
)

// AgeingRunner executes NotifyOverdue immediately at startup and then on a
// fixed interval until its context is canceled (mirroring identity.ExpiryRunner).
type AgeingRunner struct {
	notifier OverdueNotifier
	orgs     OrgLister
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

// RunOnce runs one overdue notification sweep at the runner's current clock time.
func (r *AgeingRunner) RunOnce(ctx context.Context) (int, error) {
	if r.notifier == nil {
		return 0, nil
	}
	clock := time.Now
	if r.Now != nil {
		clock = r.Now
	}
	return r.notifier.NotifyOverdue(ctx, r.orgs, clock().UTC())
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
