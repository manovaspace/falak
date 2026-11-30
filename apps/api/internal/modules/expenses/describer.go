package expenses

import (
	"context"
	"database/sql"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// DescribeMany implements refs.Describer for cross-module drill-down into
// finance entries, expenses, and documents ("finance" module). Access follows
// finance.entries.read / finance.entries.read.own and site scope, and payroll
// items are masked unless the caller holds people.payroll.read or people.manage.
func (s *PostgresStore) DescribeMany(ctx context.Context, targetRefs []refs.Ref) ([]refs.Summary, error) {
	if err := refs.ValidateMany(targetRefs); err != nil {
		return nil, err
	}
	if len(targetRefs) == 0 {
		return []refs.Summary{}, nil
	}

	out := make([]refs.Summary, len(targetRefs))
	if !identity.HasAuthorization(ctx) {
		for i, ref := range targetRefs {
			out[i] = refs.RestrictedSummary(ref)
		}
		return out, nil
	}

	fullAll, fullSites, err := identity.AllowedSites(ctx, identity.PermFinanceEntriesRead)
	if err != nil {
		return nil, err
	}
	ownAll, ownSites, err := identity.AllowedSites(ctx, identity.PermFinanceEntriesReadOwn)
	if err != nil {
		return nil, err
	}
	fullSet := parseUUIDSet(fullSites)
	ownSet := parseUUIDSet(ownSites)
	if !fullAll && len(fullSet) == 0 && !ownAll && len(ownSet) == 0 {
		for i, ref := range targetRefs {
			out[i] = refs.RestrictedSummary(ref)
		}
		return out, nil
	}

	hasPayrollRead, err := identity.ContextHasPermission(ctx, permPeoplePayrollRead)
	if err != nil {
		return nil, err
	}
	hasPeopleManage, err := identity.ContextHasPermission(ctx, identity.PermPeopleManage)
	if err != nil {
		return nil, err
	}
	canPayroll := hasPayrollRead || hasPeopleManage

	ids := make([]uuid.UUID, 0, len(targetRefs))
	for _, ref := range targetRefs {
		switch ref.Type {
		case "entry", "expense", "document":
			ids = append(ids, ref.ID)
		}
	}
	if len(ids) == 0 {
		for i, ref := range targetRefs {
			out[i] = refs.RestrictedSummary(ref)
		}
		return out, nil
	}

	org := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, s.db, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	rows, err := tx.QueryContext(ctx, `
		SELECT r.id, r.type, r.title, r.amount_minor_units::text, r.currency_code, r.record_status,
			r.site_id, pa.site_id, pta.site_id, r.uploader_subject, r.source_module, r.extras,
			c.name_fa, c.name_en
		FROM expenses.expenses r
		LEFT JOIN expenses.expense_categories c ON c.org_id=r.org_id AND c.id=r.category_id
		LEFT JOIN expenses.accounts pa ON pa.org_id=r.org_id AND pa.id=r.account_id
		LEFT JOIN expenses.accounts pta ON pta.org_id=r.org_id AND pta.id=r.to_money_account_id
		WHERE r.org_id=$1 AND r.id = ANY($2::uuid[]) AND r.record_status IN ('posted','void')`,
		org, ids)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	type rowRecord struct {
		entryType       string
		title           sql.NullString
		amountMinor     sql.NullString
		currency        string
		recordStatus    string
		siteID          uuid.NullUUID
		fromAccSiteID   uuid.NullUUID
		toAccSiteID     uuid.NullUUID
		uploaderSubject string
		sourceModule    sql.NullString
		extrasRaw       []byte
		catFA, catEN    sql.NullString
	}
	byID := make(map[uuid.UUID]rowRecord, len(ids))
	for rows.Next() {
		var (
			id  uuid.UUID
			rec rowRecord
		)
		if err := rows.Scan(
			&id, &rec.entryType, &rec.title, &rec.amountMinor, &rec.currency, &rec.recordStatus,
			&rec.siteID, &rec.fromAccSiteID, &rec.toAccSiteID, &rec.uploaderSubject, &rec.sourceModule, &rec.extrasRaw,
			&rec.catFA, &rec.catEN,
		); err != nil {
			return nil, err
		}
		byID[id] = rec
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	callerSubject := middleware.SubjectFromContext(ctx)
	for i, ref := range targetRefs {
		rec, ok := byID[ref.ID]
		if !ok || (ref.Type != "entry" && ref.Type != "expense" && ref.Type != "document") {
			out[i] = refs.RestrictedSummary(ref)
			continue
		}
		if ref.Type == "expense" && rec.entryType != EntryTypeOut {
			out[i] = refs.RestrictedSummary(ref)
			continue
		}
		if !entryDescriberAccessible(rec.entryType, rec.siteID, rec.fromAccSiteID, rec.toAccSiteID, rec.uploaderSubject, callerSubject, fullAll, fullSet, ownAll, ownSet) {
			out[i] = refs.RestrictedSummary(ref)
			continue
		}

		extras, err := decodeExpenseExtras(rec.extrasRaw)
		if err != nil {
			return nil, err
		}
		payrollDoc := (rec.sourceModule.Valid && strings.EqualFold(strings.TrimSpace(rec.sourceModule.String), "people")) || mapSignalsPayroll(extras)

		label := strings.TrimSpace(rec.title.String)
		if label == "" {
			label = strings.TrimSpace(rec.catEN.String)
		}
		if label == "" {
			label = strings.TrimSpace(rec.catFA.String)
		}
		if label == "" {
			label = rec.entryType
		}
		var amount *refs.Money
		if rec.amountMinor.Valid && rec.amountMinor.String != "" {
			amount = &refs.Money{AmountMinorUnits: rec.amountMinor.String, Currency: rec.currency}
		}
		if payrollDoc && !canPayroll {
			label = revisions.RedactedPlaceholder
			amount = nil
		}
		path := "/entries/" + ref.ID.String()
		if ref.Type == "expense" {
			path = "/expenses/" + ref.ID.String()
		}
		out[i] = refs.SanitizeSummary(refs.Summary{
			Ref:        ref,
			Accessible: true,
			Label:      label,
			Status:     rec.recordStatus,
			Path:       path,
			Amount:     amount,
		})
	}
	return out, nil
}

func parseUUIDSet(values []string) map[uuid.UUID]struct{} {
	if len(values) == 0 {
		return nil
	}
	set := make(map[uuid.UUID]struct{}, len(values))
	for _, v := range values {
		if id, err := uuid.Parse(v); err == nil && id != uuid.Nil {
			set[id] = struct{}{}
		}
	}
	return set
}

func entryDescriberAccessible(
	entryType string,
	siteID, fromAccSiteID, toAccSiteID uuid.NullUUID,
	uploader, callerSubject string,
	fullAll bool, fullSet map[uuid.UUID]struct{},
	ownAll bool, ownSet map[uuid.UUID]struct{},
) bool {
	if fullAll {
		return true
	}
	if entryType == EntryTypeTransfer {
		if fromAccSiteID.Valid && toAccSiteID.Valid {
			_, fFull := fullSet[fromAccSiteID.UUID]
			_, tFull := fullSet[toAccSiteID.UUID]
			if fFull && tFull {
				return true
			}
			if callerSubject != "" && uploader == callerSubject {
				_, fOwn := ownSet[fromAccSiteID.UUID]
				_, tOwn := ownSet[toAccSiteID.UUID]
				if (fFull || fOwn) && (tFull || tOwn) {
					return true
				}
			}
		}
		return ownAll && callerSubject != "" && uploader == callerSubject
	}
	if siteID.Valid {
		if _, ok := fullSet[siteID.UUID]; ok {
			return true
		}
		if _, ok := ownSet[siteID.UUID]; ok && callerSubject != "" && uploader == callerSubject {
			return true
		}
	}
	return ownAll && callerSubject != "" && uploader == callerSubject
}
