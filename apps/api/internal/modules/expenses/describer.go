package expenses

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// Bill-line ref types (ADR-084). A purchase discrepancy names its bill line as the
// source of a quantity or price record; the line is described by its bill.
const (
	refTypeBillLine      = "document_line"
	refTypeBillLinePrice = "document_line_price"
)

// DescribeMany implements refs.Describer for cross-module drill-down into
// finance entries, expenses, documents, bill lines, payments, and reconciliations ("finance" module).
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
	accAll, accSites, err := identity.AllowedSites(ctx, identity.PermFinanceAccountsRead)
	if err != nil {
		return nil, err
	}
	chqAll, chqSites, err := identity.AllowedSites(ctx, identity.PermFinanceChequesRead)
	if err != nil {
		return nil, err
	}
	fullSet := parseUUIDSet(fullSites)
	ownSet := parseUUIDSet(ownSites)
	accSet := parseUUIDSet(accSites)
	chqSet := parseUUIDSet(chqSites)
	if !fullAll && len(fullSet) == 0 && !ownAll && len(ownSet) == 0 && !accAll && len(accSet) == 0 && !chqAll && len(chqSet) == 0 {
		for i, ref := range targetRefs {
			out[i] = refs.RestrictedSummary(ref)
		}
		return out, nil
	}

	canPayroll, err := identity.ContextHasPermission(ctx, identity.PermPeoplePayrollRead)
	if err != nil {
		return nil, err
	}

	ids := make([]uuid.UUID, 0, len(targetRefs))
	payIDs := make([]uuid.UUID, 0)
	recIDs := make([]uuid.UUID, 0)
	chqIDs := make([]uuid.UUID, 0)
	lineIDs := make([]uuid.UUID, 0)
	for _, ref := range targetRefs {
		switch ref.Type {
		case "entry", "expense", "document":
			ids = append(ids, ref.ID)
		case "payment":
			payIDs = append(payIDs, ref.ID)
		case "reconciliation":
			recIDs = append(recIDs, ref.ID)
		case "cheque":
			chqIDs = append(chqIDs, ref.ID)
		case refTypeBillLine, refTypeBillLinePrice, "document_line_conversion":
			lineIDs = append(lineIDs, ref.ID)
		}
	}
	if len(ids) == 0 && len(payIDs) == 0 && len(recIDs) == 0 && len(chqIDs) == 0 && len(lineIDs) == 0 {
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
	if len(ids) > 0 {
		rows, err := sqlcgen.New(tx).ListExpensesForDescriber(ctx, sqlcgen.ListExpensesForDescriberParams{OrgID: org, IdsCsv: uuidListCSV(ids)})
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			byID[row.ID] = rowRecord{
				entryType:       row.Type,
				title:           row.Title,
				amountMinor:     sql.NullString{String: row.AmountMinorUnits, Valid: true},
				currency:        row.CurrencyCode,
				recordStatus:    row.RecordStatus,
				siteID:          row.SiteID,
				fromAccSiteID:   row.FromAccountSiteID,
				toAccSiteID:     row.ToAccountSiteID,
				uploaderSubject: row.UploaderSubject,
				sourceModule:    row.SourceModule,
				extrasRaw:       row.Extras,
				catFA:           row.NameFa,
				catEN:           row.NameEn,
			}
		}
	}

	type payRecord struct {
		direction   string
		amountMinor string
		siteID      uuid.NullUUID
		voided      bool
		ref, note   sql.NullString
	}
	payByID := make(map[uuid.UUID]payRecord, len(payIDs))
	if len(payIDs) > 0 {
		rows, err := sqlcgen.New(tx).ListPaymentsForDescriber(ctx, sqlcgen.ListPaymentsForDescriberParams{OrgID: org, IdsCsv: uuidListCSV(payIDs)})
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			payByID[row.ID] = payRecord{
				direction:   row.Direction,
				amountMinor: row.AmountMinorUnits,
				siteID:      row.SiteID,
				voided:      row.Voided,
				ref:         row.Reference,
				note:        row.Note,
			}
		}
	}

	type recRecord struct {
		accountID uuid.UUID
		label     string
		currency  string
		siteID    uuid.NullUUID
		diffMinor int64
	}
	recByID := make(map[uuid.UUID]recRecord, len(recIDs))
	if len(recIDs) > 0 {
		rows, err := sqlcgen.New(tx).ListReconciliationsForDescriber(ctx, sqlcgen.ListReconciliationsForDescriberParams{OrgID: org, IdsCsv: uuidListCSV(recIDs)})
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			recByID[row.ID] = recRecord{
				accountID: row.MoneyAccountID,
				label:     row.Label,
				currency:  row.Currency,
				siteID:    row.SiteID,
				diffMinor: row.DifferenceMinor,
			}
		}
	}

	type chqRecord struct {
		serial      string
		status      string
		currency    string
		amountMinor int64
		siteID      uuid.NullUUID
	}
	chqByID := make(map[uuid.UUID]chqRecord, len(chqIDs))
	if len(chqIDs) > 0 {
		rows, err := sqlcgen.New(tx).ListChequesForDescriber(ctx, sqlcgen.ListChequesForDescriberParams{OrgID: org, IdsCsv: uuidListCSV(chqIDs)})
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			chqByID[row.ID] = chqRecord{
				serial:      row.Serial,
				status:      row.Status,
				currency:    row.Currency,
				amountMinor: row.AmountMinorUnits,
				siteID:      row.SiteID,
			}
		}
	}

	type lineRecord struct {
		expenseID       uuid.UUID
		entryType       string
		description     string
		title           sql.NullString
		recordStatus    string
		siteID          uuid.NullUUID
		uploaderSubject string
		sourceModule    sql.NullString
		extrasRaw       []byte
	}
	lineByID := make(map[uuid.UUID]lineRecord, len(lineIDs))
	if len(lineIDs) > 0 {
		lineIDsCSV := make([]string, 0, len(lineIDs))
		for _, id := range lineIDs {
			lineIDsCSV = append(lineIDsCSV, id.String())
		}
		rows, err := sqlcgen.New(tx).ListBillLinesForDescriber(ctx, sqlcgen.ListBillLinesForDescriberParams{
			OrgID:      org,
			LineIdsCsv: strings.Join(lineIDsCSV, ","),
		})
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			lineByID[row.LineID] = lineRecord{
				expenseID:       row.ExpenseID,
				entryType:       row.EntryType,
				description:     row.Description,
				title:           row.Title,
				recordStatus:    row.RecordStatus,
				siteID:          row.SiteID,
				uploaderSubject: row.UploaderSubject,
				sourceModule:    row.SourceModule,
				extrasRaw:       row.Extras,
			}
		}
	}

	callerSubject := middleware.SubjectFromContext(ctx)
	for i, ref := range targetRefs {
		switch ref.Type {
		case refTypeBillLine, refTypeBillLinePrice, "document_line_conversion":
			rec, ok := lineByID[ref.ID]
			if !ok || rec.entryType != EntryTypeOut || !entryDescriberAccessible(rec.entryType, rec.siteID, uuid.NullUUID{}, uuid.NullUUID{}, rec.uploaderSubject, callerSubject, fullAll, fullSet, ownAll, ownSet) {
				out[i] = refs.RestrictedSummary(ref)
				continue
			}
			extras, err := decodeExpenseExtras(rec.extrasRaw)
			if err != nil {
				return nil, err
			}
			payrollDoc := (rec.sourceModule.Valid && strings.EqualFold(strings.TrimSpace(rec.sourceModule.String), "people")) || mapSignalsPayroll(extras)
			label := strings.TrimSpace(rec.description)
			if label == "" {
				label = strings.TrimSpace(rec.title.String)
			}
			if label == "" {
				label = rec.entryType
			}
			if payrollDoc && !canPayroll {
				label = revisions.RedactedPlaceholder
			}
			// A bill line's amount is the bill's; the summary carries no amount of its own.
			out[i] = refs.SanitizeSummary(refs.Summary{
				Ref:        ref,
				Accessible: true,
				Label:      label,
				Status:     rec.recordStatus,
				Path:       "/finance/expenses?expense=" + rec.expenseID.String(),
			})
			continue
		case "cheque":
			rec, ok := chqByID[ref.ID]
			if !ok || !siteAllowedForDescriber(rec.siteID, chqAll, chqSet) {
				out[i] = refs.RestrictedSummary(ref)
				continue
			}
			out[i] = refs.SanitizeSummary(refs.Summary{
				Ref:        ref,
				Accessible: true,
				Label:      "چک " + rec.serial,
				Status:     rec.status,
				Path:       "/finance/cheques?open=" + ref.ID.String(),
				Amount:     &refs.Money{AmountMinorUnits: fmt.Sprintf("%d", rec.amountMinor), Currency: rec.currency},
			})
			continue
		case "payment":
			rec, ok := payByID[ref.ID]
			if !ok || !siteAllowedForDescriber(rec.siteID, fullAll, fullSet) {
				out[i] = refs.RestrictedSummary(ref)
				continue
			}
			label := strings.TrimSpace(rec.note.String)
			if label == "" {
				label = strings.TrimSpace(rec.ref.String)
			}
			if label == "" {
				label = "payment (" + rec.direction + ")"
			}
			status := "posted"
			if rec.voided {
				status = "void"
			}
			out[i] = refs.SanitizeSummary(refs.Summary{
				Ref:        ref,
				Accessible: true,
				Label:      label,
				Status:     status,
				Path:       "/finance/payments?open=" + ref.ID.String(),
				Amount:     &refs.Money{AmountMinorUnits: rec.amountMinor, Currency: "IRR"},
			})
			continue
		case "reconciliation":
			rec, ok := recByID[ref.ID]
			if !ok || !siteAllowedForDescriber(rec.siteID, accAll, accSet) {
				out[i] = refs.RestrictedSummary(ref)
				continue
			}
			absDiff := rec.diffMinor
			status := "matched"
			if absDiff < 0 {
				absDiff = -absDiff
				status = "adjusted"
			} else if absDiff > 0 {
				status = "adjusted"
			}
			out[i] = refs.SanitizeSummary(refs.Summary{
				Ref:        ref,
				Accessible: true,
				Label:      fmt.Sprintf("تطبیق حساب %s", rec.label),
				Status:     status,
				Path:       "/finance/accounts?open=" + rec.accountID.String(),
				Amount:     &refs.Money{AmountMinorUnits: fmt.Sprintf("%d", absDiff), Currency: rec.currency},
			})
			continue
		case "entry", "expense", "document":
		default:
			out[i] = refs.RestrictedSummary(ref)
			continue
		}

		rec, ok := byID[ref.ID]
		if !ok {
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
		path := "/finance/expenses?expense=" + ref.ID.String()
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

func siteAllowedForDescriber(siteID uuid.NullUUID, all bool, set map[uuid.UUID]struct{}) bool {
	if all {
		return true
	}
	if !siteID.Valid {
		return false
	}
	_, ok := set[siteID.UUID]
	return ok
}
