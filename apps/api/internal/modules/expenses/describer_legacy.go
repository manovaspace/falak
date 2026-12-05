package expenses

import (
	"context"
	"fmt"

	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
)

// Legacy closing ref (#678). Unbilled receive records closed before #658 name the bill line
// they closed on as expenses/expense_line. The id is the bill line id, which finance now
// names as finance/document_line. The ref is kept as stored, so the inbox can still open it.
const (
	legacyLineModule = "expenses"
	legacyLineType   = "expense_line"
)

// LegacyLineDescriber answers the expenses/expense_line refs that closed records carry. It
// asks the bill line describer for the same id as finance/document_line, so the grant that
// shows a bill line also shows the legacy ref. Other expenses refs stay restricted.
type LegacyLineDescriber struct {
	bills refs.Describer
}

// NewLegacyLineDescriber wraps the bill line describer. The wrapper is registered under the
// expenses module name.
func NewLegacyLineDescriber(bills refs.Describer) LegacyLineDescriber {
	return LegacyLineDescriber{bills: bills}
}

// DescribeMany implements refs.Describer for the expenses module.
func (d LegacyLineDescriber) DescribeMany(ctx context.Context, targetRefs []refs.Ref) ([]refs.Summary, error) {
	out := make([]refs.Summary, len(targetRefs))
	var lineRefs []refs.Ref
	var positions []int
	for i, ref := range targetRefs {
		if ref.Module != legacyLineModule || ref.Type != legacyLineType {
			out[i] = refs.RestrictedSummary(ref)
			continue
		}
		positions = append(positions, i)
		lineRefs = append(lineRefs, refs.Ref{Module: "finance", Type: refTypeBillLine, ID: ref.ID, Version: ref.Version})
	}
	if len(lineRefs) == 0 {
		return out, nil
	}
	summaries, err := d.bills.DescribeMany(ctx, lineRefs)
	if err != nil {
		return nil, err
	}
	if len(summaries) != len(lineRefs) {
		return nil, fmt.Errorf("expenses: legacy line describer returned %d summaries for %d refs", len(summaries), len(lineRefs))
	}
	for j, i := range positions {
		summary := summaries[j]
		summary.Ref = targetRefs[i]
		out[i] = summary
	}
	return out, nil
}
