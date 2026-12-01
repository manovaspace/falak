package rates

import (
	"context"
	"log/slog"
	"time"
)

// QuoteInserter persists fetched feed quotes.
type QuoteInserter interface {
	InsertQuotes(ctx context.Context, quotes []Quote) (int, error)
}

// Runner fetches quotes from a Source immediately at startup and then on a
// fixed interval until its context is canceled.
type Runner struct {
	source   Source
	store    QuoteInserter
	interval time.Duration
	logger   *slog.Logger
}

// NewRunner builds a rate feed runner with a 30m default interval and 5m floor.
func NewRunner(source Source, store QuoteInserter, interval time.Duration, logger *slog.Logger) *Runner {
	if interval <= 0 {
		interval = 30 * time.Minute
	}
	if interval < 5*time.Minute {
		interval = 5 * time.Minute
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Runner{
		source:   source,
		store:    store,
		interval: interval,
		logger:   logger,
	}
}

// RunOnce executes one fetch-and-insert cycle.
func (r *Runner) RunOnce(ctx context.Context) (int, error) {
	if r.source == nil || r.store == nil {
		return 0, nil
	}
	quotes, err := r.source.Fetch(ctx)
	if err != nil {
		return 0, err
	}
	if len(quotes) == 0 {
		return 0, nil
	}
	return r.store.InsertQuotes(ctx, quotes)
}

// Run executes one initial fetch and then ticks every interval until ctx ends.
func (r *Runner) Run(ctx context.Context) {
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

func (r *Runner) tick(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	inserted, err := r.RunOnce(ctx)
	if err != nil {
		r.logger.Warn("rate feed cycle failed",
			"source", r.source.Name(),
			"source_version", r.source.Version(),
			"error", err.Error(),
		)
		return
	}
	if inserted > 0 {
		r.logger.Info("rate feed inserted quotes",
			"source", r.source.Name(),
			"source_version", r.source.Version(),
			"inserted", inserted,
		)
	}
}
