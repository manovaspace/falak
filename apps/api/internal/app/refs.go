package app

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
)

// DescriberRegistry routes cross-module DescribeMany requests to each module's
// registered Describer (in-process or HTTP), batching all references for each
// module into a single DescribeMany call and preserving input order.
type DescriberRegistry struct {
	mu         sync.RWMutex
	describers map[string]refs.Describer
}

// NewDescriberRegistry creates an empty DescriberRegistry.
func NewDescriberRegistry() *DescriberRegistry {
	return &DescriberRegistry{
		describers: make(map[string]refs.Describer),
	}
}

// Register binds a module name (such as "inventory" or "finance") to its
// Describer implementation. Empty module names and nil describers are ignored.
func (r *DescriberRegistry) Register(module string, describer refs.Describer) {
	if r == nil || module == "" || describer == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.describers == nil {
		r.describers = make(map[string]refs.Describer)
	}
	r.describers[module] = describer
}

// RegisterHTTP binds a module name to an HTTP Describer client targeting that
// module's /internal/refs/describe endpoint for split-process mode.
func (r *DescriberRegistry) RegisterHTTP(module, baseURL, token string, client *http.Client) {
	if baseURL == "" {
		return
	}
	r.Register(module, refs.NewHTTPClient(baseURL, token, client))
}

// DescribeMany validates targetRefs, batches references by Ref.Module (making
// one DescribeMany call per module for all N refs), and returns sanitized
// summaries aligned 1:1 with targetRefs. Unregistered modules fail closed with
// RestrictedSummary.
func (r *DescriberRegistry) DescribeMany(ctx context.Context, targetRefs []refs.Ref) ([]refs.Summary, error) {
	if err := refs.ValidateMany(targetRefs); err != nil {
		return nil, err
	}
	if len(targetRefs) == 0 {
		return []refs.Summary{}, nil
	}

	describers := r.snapshot()

	type moduleBatch struct {
		module  string
		unique  []refs.Ref
		seen    map[refs.Ref]int
		indices []int
	}
	var batches []*moduleBatch
	byModule := make(map[string]*moduleBatch)

	for i, ref := range targetRefs {
		batch, ok := byModule[ref.Module]
		if !ok {
			batch = &moduleBatch{
				module: ref.Module,
				seen:   make(map[refs.Ref]int),
			}
			byModule[ref.Module] = batch
			batches = append(batches, batch)
		}
		batch.indices = append(batch.indices, i)
		if _, exists := batch.seen[ref]; !exists {
			batch.seen[ref] = len(batch.unique)
			batch.unique = append(batch.unique, ref)
		}
	}

	out := make([]refs.Summary, len(targetRefs))
	for _, batch := range batches {
		describer, ok := describers[batch.module]
		if !ok {
			for _, idx := range batch.indices {
				out[idx] = refs.RestrictedSummary(targetRefs[idx])
			}
			continue
		}
		summaries, err := describer.DescribeMany(ctx, batch.unique)
		if err != nil {
			return nil, err
		}
		if len(summaries) != len(batch.unique) {
			return nil, fmt.Errorf("refs: module %q returned %d summaries for %d refs", batch.module, len(summaries), len(batch.unique))
		}
		for _, idx := range batch.indices {
			ref := targetRefs[idx]
			summary := summaries[batch.seen[ref]]
			if summary.Ref == (refs.Ref{}) {
				summary.Ref = ref
			}
			out[idx] = refs.SanitizeSummary(summary)
		}
	}
	return out, nil
}

func (r *DescriberRegistry) snapshot() map[string]refs.Describer {
	if r == nil {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]refs.Describer, len(r.describers))
	for k, v := range r.describers {
		out[k] = v
	}
	return out
}
