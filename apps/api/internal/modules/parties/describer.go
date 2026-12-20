package parties

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// DescribeMany implements refs.Describer for cross-module drill-down into
// parties, payment details, and engagements. It evaluates parties.read and
// parties.sensitive.read under the caller's principal in ctx.
func (s *PostgresStore) DescribeMany(ctx context.Context, targetRefs []refs.Ref) ([]refs.Summary, error) {
	if err := refs.ValidateMany(targetRefs); err != nil {
		return nil, err
	}
	if len(targetRefs) == 0 {
		return []refs.Summary{}, nil
	}

	canRead, err := identity.ContextHasPermission(ctx, identity.PermPartiesRead)
	if err != nil {
		return nil, err
	}
	out := make([]refs.Summary, len(targetRefs))
	if !canRead {
		for i, ref := range targetRefs {
			out[i] = refs.RestrictedSummary(ref)
		}
		return out, nil
	}

	canSensitive, err := identity.ContextHasPermission(ctx, identity.PermPartiesSensitiveRead)
	if err != nil {
		return nil, err
	}

	var partyIDs, paymentDetailIDs, engagementIDs []uuid.UUID
	for _, ref := range targetRefs {
		switch ref.Type {
		case "party":
			partyIDs = append(partyIDs, ref.ID)
		case "payment_detail":
			paymentDetailIDs = append(paymentDetailIDs, ref.ID)
		case "engagement":
			engagementIDs = append(engagementIDs, ref.ID)
		}
	}

	org := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	partiesByID := make(map[uuid.UUID]refs.Summary, len(partyIDs))
	if len(partyIDs) > 0 {
		rows, err := tx.QueryContext(ctx, `
			SELECT id, display_name, is_active
			FROM parties.parties
			WHERE org_id = $1 AND id = ANY($2::uuid[])`, org, partyIDs)
		if err != nil {
			return nil, err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var id uuid.UUID
			var displayName string
			var isActive bool
			if err := rows.Scan(&id, &displayName, &isActive); err != nil {
				return nil, err
			}
			partiesByID[id] = refs.Summary{
				Accessible: true,
				Label:      displayName,
				Status:     activeStatusLabel(isActive),
				Path:       "/org/parties?open=" + id.String(),
			}
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	detailsByID := make(map[uuid.UUID]refs.Summary, len(paymentDetailIDs))
	if len(paymentDetailIDs) > 0 {
		rows, err := tx.QueryContext(ctx, `
			SELECT id, party_id, kind, value, bank_code, is_active
			FROM parties.party_payment_details
			WHERE org_id = $1 AND id = ANY($2::uuid[])`, org, paymentDetailIDs)
		if err != nil {
			return nil, err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var id, partyID uuid.UUID
			var kind, value string
			var bankCode sql.NullString
			var isActive bool
			if err := rows.Scan(&id, &partyID, &kind, &value, &bankCode, &isActive); err != nil {
				return nil, err
			}
			displayVal := value
			if !canSensitive && (kind == string(PaymentKindCard) || kind == string(PaymentKindIBAN)) {
				displayVal = MaskLast4(value)
			}
			label := fmt.Sprintf("%s: %s", kind, displayVal)
			if bankCode.Valid && bankCode.String != "" {
				label = fmt.Sprintf("%s (%s): %s", kind, bankCode.String, displayVal)
			}
			detailsByID[id] = refs.Summary{
				Accessible: true,
				Label:      label,
				Status:     activeStatusLabel(isActive),
				Path:       "/org/parties?open=" + partyID.String(),
			}
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	engagementsByID := make(map[uuid.UUID]refs.Summary, len(engagementIDs))
	if len(engagementIDs) > 0 {
		rows, err := tx.QueryContext(ctx, `
			SELECT e.id, e.party_id, p.display_name, e.type, e.is_active
			FROM parties.engagements e
			JOIN parties.parties p ON p.org_id = e.org_id AND p.id = e.party_id
			WHERE e.org_id = $1 AND e.id = ANY($2::uuid[])`, org, engagementIDs)
		if err != nil {
			return nil, err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var id, partyID uuid.UUID
			var displayName, engType string
			var isActive bool
			if err := rows.Scan(&id, &partyID, &displayName, &engType, &isActive); err != nil {
				return nil, err
			}
			engagementsByID[id] = refs.Summary{
				Accessible: true,
				Label:      displayName + " · " + engType,
				Status:     activeStatusLabel(isActive),
				Path:       "/org/parties?open=" + partyID.String(),
			}
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	for i, ref := range targetRefs {
		var summary refs.Summary
		var found bool
		switch ref.Type {
		case "party":
			summary, found = partiesByID[ref.ID]
		case "payment_detail":
			summary, found = detailsByID[ref.ID]
		case "engagement":
			summary, found = engagementsByID[ref.ID]
		}
		if !found {
			out[i] = refs.RestrictedSummary(ref)
			continue
		}
		summary.Ref = ref
		out[i] = refs.SanitizeSummary(summary)
	}
	return out, nil
}

func activeStatusLabel(active bool) string {
	if active {
		return "active"
	}
	return "inactive"
}
