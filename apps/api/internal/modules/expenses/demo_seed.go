package expenses

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// demoSeedNamespace keeps the demo IDs stable, so running the seed again finds
// the rows it wrote earlier instead of adding copies.
var demoSeedNamespace = uuid.MustParse("6a34b7d1-9e2c-4f58-8d17-2f0c5b9e4a63")

const (
	demoSeedSubject        = "seed-demo"
	demoSeedSubjectName    = "دمو"
	demoFinanceSubject     = "seed-finance"
	demoFinanceSubjectName = "حسابداری"
)

// DemoPartyWriter seeds parties for the shared Fryto fixture without expenses
// writing parties.* SQL directly (ADR-052).
type DemoPartyWriter interface {
	EnsureSeedParty(ctx context.Context, party FrytoPartySpec) error
}

// DemoRateWriter seeds manual rate quotes for the shared Fryto fixture without
// expenses writing rates.* SQL directly (ADR-052).
type DemoRateWriter interface {
	EnsureSeedManualQuote(ctx context.Context, quote FrytoRateQuoteSpec) error
}

// DemoSubjectPort combines Identity (for store reads) and SubjectWriter (for
// naming demo subjects without touching identity tables).
type DemoSubjectPort interface {
	Identity
	SubjectWriter
}

// DemoSeedDeps carries the cross-module ports and sites required to seed the
// Fryto fixture.
type DemoSeedDeps struct {
	Sites     DemoSites
	Subjects  DemoSubjectPort
	Parties   DemoPartyWriter
	PartyRead PartyReader
	Rates     DemoRateWriter
	RateRead  ValuationRateReader
}

// DemoSeedOptions configures time-relative and org-scoped demo seeding.
type DemoSeedOptions struct {
	OrgID      uuid.UUID
	AnchorDate time.Time
}

// SeedDemoExpenses idempotently seeds the shared Fryto M1 fixture across Qaren
// and Salman sites. Categories, money accounts, entries, transfers, drafts,
// attachments, payments, allocations, and valuation snapshots are written through
// the expenses store's normal paths; parties and rate quotes go through ports.
func SeedDemoExpenses(ctx context.Context, db *sql.DB, deps DemoSeedDeps) error {
	return SeedDemoExpensesAt(ctx, db, deps, DemoReferenceDate)
}

// SeedDemoExpensesAt idempotently seeds the Fryto fixture anchored to referenceDate.
func SeedDemoExpensesAt(ctx context.Context, db *sql.DB, deps DemoSeedDeps, referenceDate time.Time) error {
	return SeedDemoExpensesWithOptions(ctx, db, deps, DemoSeedOptions{
		AnchorDate: referenceDate,
	})
}

// SeedDemoExpensesWithOptions seeds the demo expenses fixture scoped to opts.OrgID
// and shifted to anchor on opts.AnchorDate.
func SeedDemoExpensesWithOptions(ctx context.Context, db *sql.DB, deps DemoSeedDeps, opts DemoSeedOptions) error {
	if deps.Sites.QarenID == uuid.Nil || deps.Sites.SalmanID == uuid.Nil {
		return errors.New("seed demo expenses: both Qaren and Salman site IDs are required")
	}
	anchor := opts.AnchorDate
	if anchor.IsZero() {
		anchor = DemoReferenceDate
	}
	fixture := BuildFrytoFixtureWithOptions(opts.OrgID, deps.Sites, anchor)

	if deps.Subjects != nil {
		for _, subj := range fixture.Subjects {
			if err := deps.Subjects.SetDisplayName(ctx, subj.Subject, subj.Name); err != nil {
				return fmt.Errorf("seed subject %s: %w", subj.Subject, err)
			}
		}
	}
	if deps.Rates != nil {
		for _, q := range fixture.RateQuotes {
			if err := deps.Rates.EnsureSeedManualQuote(ctx, q); err != nil {
				return fmt.Errorf("seed rate quote %s @ %s: %w", q.UnitCode, q.QuotedAt, err)
			}
		}
	}
	if deps.Parties != nil {
		for _, p := range fixture.Parties {
			if err := deps.Parties.EnsureSeedParty(ctx, p); err != nil {
				return fmt.Errorf("seed party %s: %w", p.Key, err)
			}
		}
	}

	store := NewPostgresStore(db, deps.Subjects).
		WithPartyReader(deps.PartyRead).
		WithRates(deps.RateRead)

	catIDs, err := seedFrytoCategories(ctx, store, fixture.Categories)
	if err != nil {
		return fmt.Errorf("seed categories: %w", err)
	}
	accIDs, err := seedFrytoMoneyAccounts(ctx, store, fixture.MoneyAccounts)
	if err != nil {
		return fmt.Errorf("seed money accounts: %w", err)
	}
	if err := seedFrytoProviders(ctx, store.db, fixture.Providers); err != nil {
		return fmt.Errorf("seed providers: %w", err)
	}
	if err := seedFrytoEntries(ctx, store, fixture.Entries, catIDs, accIDs); err != nil {
		return fmt.Errorf("seed entries: %w", err)
	}
	if err := seedFrytoDrafts(ctx, store, fixture.Drafts, catIDs, accIDs); err != nil {
		return fmt.Errorf("seed drafts: %w", err)
	}
	if err := seedFrytoPayments(ctx, store, fixture.Payments, accIDs); err != nil {
		return fmt.Errorf("seed payments: %w", err)
	}
	return nil
}

const legacyUtilitiesCategoryID = "c5555555-5555-5555-5555-555555555555"

func seedFrytoCategories(ctx context.Context, store *PostgresStore, specs []FrytoCategorySpec) (map[string]uuid.UUID, error) {
	existing, err := store.Categories(ctx, true)
	if err != nil {
		return nil, err
	}
	if err := deleteLegacySeedCategory(ctx, store, legacyUtilitiesCategoryID, "utilities"); err != nil {
		return nil, err
	}
	bySlug := make(map[string]uuid.UUID, len(existing)+len(specs))
	bySlugExisting := make(map[string]ExpenseCategory, len(existing))
	for _, c := range existing {
		if c.ID == legacyUtilitiesCategoryID && c.Slug == "utilities" {
			continue
		}
		id, parseErr := uuid.Parse(c.ID)
		if parseErr != nil {
			return nil, parseErr
		}
		bySlug[c.Slug] = id
		bySlugExisting[c.Slug] = c
	}
	for _, spec := range specs {
		var parentPtr *uuid.UUID
		if spec.ParentSlug != "" {
			pid, ok := bySlug[spec.ParentSlug]
			if !ok {
				return nil, fmt.Errorf("missing parent category %q for %q", spec.ParentSlug, spec.Slug)
			}
			parentPtr = &pid
		}
		nature := spec.Nature
		var stdPtr *string
		if spec.StandardCode != "" {
			code := spec.StandardCode
			stdPtr = &code
		}
		if current, ok := bySlugExisting[spec.Slug]; ok {
			if !categoryMatchesSeedSpec(current, spec, parentPtr, stdPtr) {
				if err := updateSeedCategory(ctx, store, current, spec, parentPtr, stdPtr); err != nil {
					return nil, fmt.Errorf("update category %q: %w", spec.Slug, err)
				}
			}
			continue
		}
		toggles := spec.Toggles
		created, err := store.InsertExpenseCategory(ctx, ExpenseCategoryInsert{
			ID:                   spec.ID.String(),
			ParentID:             parentPtr,
			Nature:               &nature,
			Slug:                 spec.Slug,
			NameFA:               spec.NameFA,
			NameEN:               spec.NameEN,
			StandardCategoryCode: stdPtr,
			FieldToggles:         &toggles,
			SortOrder:            spec.SortOrder,
			Actor:                demoFinanceSubject,
		})
		if err != nil {
			return nil, fmt.Errorf("insert category %q: %w", spec.Slug, err)
		}
		bySlug[spec.Slug] = uuid.MustParse(created.ID)
	}
	return bySlug, nil
}

func deleteLegacySeedCategory(ctx context.Context, store *PostgresStore, id, slug string) error {
	tx, err := database.BeginTx(ctx, store.db, nil)
	if err != nil {
		return fmt.Errorf("begin legacy category cleanup: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM expenses.expense_categories c
		WHERE c.id = $1::uuid AND c.slug = $2
		  AND NOT EXISTS (
			SELECT 1 FROM expenses.expense_categories child
			WHERE child.org_id = c.org_id AND child.parent_id = c.id
		  )
		  AND NOT EXISTS (
			SELECT 1 FROM expenses.expenses e
			WHERE e.org_id = c.org_id AND e.category_id = c.id
		  )
		  AND NOT EXISTS (
			SELECT 1 FROM expenses.expense_lines l
			WHERE l.org_id = c.org_id AND l.category_id = c.id
		  )`, id, slug); err != nil {
		return fmt.Errorf("delete legacy category %q: %w", slug, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit legacy category cleanup: %w", err)
	}
	return nil
}

func categoryMatchesSeedSpec(current ExpenseCategory, spec FrytoCategorySpec, parentPtr *uuid.UUID, stdPtr *string) bool {
	if current.NameFA != spec.NameFA || current.NameEN != spec.NameEN {
		return false
	}
	if current.Nature != spec.Nature || current.SortOrder != spec.SortOrder || !current.IsActive {
		return false
	}
	if current.FieldToggles != spec.Toggles {
		return false
	}
	if !optionalUUIDMatchesString(parentPtr, current.ParentID) {
		return false
	}
	if !optionalStringMatches(stdPtr, current.StandardCategoryCode) {
		return false
	}
	return true
}

func optionalUUIDMatchesString(want *uuid.UUID, got *string) bool {
	if want == nil || got == nil {
		return want == nil && got == nil
	}
	return want.String() == *got
}

func optionalStringMatches(want *string, got *string) bool {
	if want == nil || got == nil {
		return want == nil && got == nil
	}
	return *want == *got
}

func updateSeedCategory(ctx context.Context, store *PostgresStore, current ExpenseCategory, spec FrytoCategorySpec, parentPtr *uuid.UUID, stdPtr *string) error {
	id, err := uuid.Parse(current.ID)
	if err != nil {
		return err
	}
	nature := spec.Nature
	active := true
	toggles := CoreFieldTogglesPatch{
		Counterparty: toggleModePtr(spec.Toggles.Counterparty),
		Person:       toggleModePtr(spec.Toggles.Person),
		Site:         toggleModePtr(spec.Toggles.Site),
		ItemLines:    toggleModePtr(spec.Toggles.ItemLines),
		Attachment:   toggleModePtr(spec.Toggles.Attachment),
		Period:       toggleModePtr(spec.Toggles.Period),
	}
	_, err = store.UpdateExpenseCategory(ctx, ExpenseCategoryUpdate{
		ID:                   id,
		Actor:                demoFinanceSubject,
		NameFA:               &spec.NameFA,
		NameEN:               &spec.NameEN,
		Nature:               &nature,
		SetParentID:          true,
		ParentID:             parentPtr,
		SetStandardCode:      true,
		StandardCategoryCode: stdPtr,
		FieldToggles:         &toggles,
		SortOrder:            &spec.SortOrder,
		SetActive:            true,
		Active:               active,
	})
	return err
}

func toggleModePtr(mode CoreFieldMode) *CoreFieldMode {
	value := mode
	return &value
}

func seedFrytoMoneyAccounts(ctx context.Context, store *PostgresStore, specs []FrytoMoneyAccountSpec) (map[string]uuid.UUID, error) {
	existing, err := store.MoneyAccounts(ctx, MoneyAccountListFilter{IncludeInactive: true})
	if err != nil {
		return nil, err
	}
	existingByID := make(map[string]MoneyAccount, len(existing))
	tipBoxBySite := make(map[string]uuid.UUID)
	for _, acc := range existing {
		existingByID[acc.ID] = acc
		if acc.IsTipBox && acc.IsActive && acc.SiteID != nil {
			tipBoxBySite[*acc.SiteID] = uuid.MustParse(acc.ID)
		}
	}
	orgID := tenancy.MustOrg(ctx)

	resolved := make(map[string]uuid.UUID, len(specs))
	for _, spec := range specs {
		if current, ok := existingByID[spec.ID.String()]; ok {
			if spec.Label != "" && current.Label != spec.Label {
				if _, err := store.db.ExecContext(ctx, `UPDATE expenses.accounts
					SET label = $3,
						holder_name = CASE WHEN holder_name = $4 THEN NULL ELSE holder_name END,
						updated_at = now()
					WHERE org_id = $1 AND id = $2 AND (label = '' OR holder_name = $4)`,
					orgID, spec.ID, spec.Label, spec.Key); err != nil {
					return nil, fmt.Errorf("heal seed money account %q: %w", spec.Key, err)
				}
			}
			resolved[spec.Key] = spec.ID
			continue
		}
		if spec.IsTipBox && spec.SiteID != nil {
			if existingTipID, ok := tipBoxBySite[spec.SiteID.String()]; ok {
				resolved[spec.Key] = existingTipID
				continue
			}
		}
		id := spec.ID
		created, err := store.InsertMoneyAccount(ctx, MoneyAccountInput{
			ID:            &id,
			Kind:          spec.Kind,
			Label:         spec.Label,
			Notes:         spec.Notes,
			SiteID:        spec.SiteID,
			HolderPartyID: spec.HolderPartyID,
			Currency:      "IRR",
			BankCode:      spec.BankCode,
			BankName:      spec.BankName,
			AccountNumber: spec.AccountNumber,
			IBAN:          spec.IBAN,
			CardNumber:    spec.CardNumber,
			IsTipBox:      spec.IsTipBox,
			ActorSubject:  demoFinanceSubject,
		})
		if err != nil {
			return nil, fmt.Errorf("insert money account %q: %w", spec.Key, err)
		}
		resolved[spec.Key] = uuid.MustParse(created.ID)
	}
	return resolved, nil
}

func seedFrytoProviders(ctx context.Context, db *sql.DB, specs []FrytoProviderSpec) error {
	if len(specs) == 0 {
		return nil
	}
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, spec := range specs {
		if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.providers
			(id, org_id, name, description, phone, is_active, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, true, now(), now())
			ON CONFLICT (id) DO UPDATE
			SET name = EXCLUDED.name,
				description = EXCLUDED.description,
				phone = EXCLUDED.phone,
				is_active = true,
				updated_at = now()
			WHERE expenses.providers.org_id = EXCLUDED.org_id
			  AND (expenses.providers.name IS DISTINCT FROM EXCLUDED.name
				OR expenses.providers.description IS DISTINCT FROM EXCLUDED.description
				OR expenses.providers.phone IS DISTINCT FROM EXCLUDED.phone
				OR NOT expenses.providers.is_active)`,
			spec.ID, orgID, spec.Name, spec.Description, spec.Phone); err != nil {
			return fmt.Errorf("upsert provider %q: %w", spec.Key, err)
		}
	}
	return tx.Commit()
}

func seedFrytoEntries(
	ctx context.Context,
	store *PostgresStore,
	specs []FrytoEntrySpec,
	catIDs map[string]uuid.UUID,
	accIDs map[string]uuid.UUID,
) error {
	for _, spec := range specs {
		existing, err := store.Entry(ctx, spec.ID.String())
		if err != nil && !errors.Is(err, ErrExpenseNotFound) {
			return fmt.Errorf("lookup entry %q: %w", spec.Key, err)
		}
		shouldVoid := spec.Void && (errors.Is(err, ErrExpenseNotFound) || existing.RecordStatus != "void")
		if errors.Is(err, ErrExpenseNotFound) {
			minor, err := toMinorUnits(spec.EnteredAmount)
			if err != nil {
				return fmt.Errorf("entry %q amount: %w", spec.Key, err)
			}
			switch spec.Type {
			case EntryTypeTransfer:
				fromID, ok := accIDs[spec.MoneyAccountKey]
				if !ok {
					return fmt.Errorf("transfer %q unknown from account %q", spec.Key, spec.MoneyAccountKey)
				}
				toID, ok := accIDs[spec.ToMoneyAccountKey]
				if !ok {
					return fmt.Errorf("transfer %q unknown to account %q", spec.Key, spec.ToMoneyAccountKey)
				}
				title := spec.Title
				if err := store.InsertTransfer(ctx, TransferInsert{
					ID:               spec.ID,
					Title:            &title,
					Notes:            spec.Notes,
					EnteredAmount:    spec.EnteredAmount,
					AmountMinorUnits: minor,
					OccurredAt:       spec.OccurredAt,
					MoneyAccountID:   fromID,
					ToMoneyAccountID: toID,
					UploaderSubject:  spec.UploaderSubject,
				}); err != nil {
					return fmt.Errorf("insert transfer %q: %w", spec.Key, err)
				}
			case EntryTypeAdjustment:
				accID, ok := accIDs[spec.MoneyAccountKey]
				if !ok {
					return fmt.Errorf("adjustment %q unknown account %q", spec.Key, spec.MoneyAccountKey)
				}
				var minorInt int64
				if _, scanErr := fmt.Sscan(minor, &minorInt); scanErr != nil {
					return fmt.Errorf("adjustment %q minor units %q: %w", spec.Key, minor, scanErr)
				}
				_, movements, err := store.ListAccountMovements(ctx, accID)
				if err != nil {
					return fmt.Errorf("adjustment %q list movements: %w", spec.Key, err)
				}
				var upTo []AccountMovement
				for _, m := range movements {
					if !m.OccurredAt.After(spec.OccurredAt) {
						upTo = append(upTo, m)
					}
				}
				sysBalance := DeriveBalance(0, upTo)
				var counted int64
				switch spec.AdjustmentDirection {
				case EntryTypeIn:
					counted = sysBalance + minorInt
				case EntryTypeOut:
					counted = sysBalance - minorInt
				default:
					return fmt.Errorf("adjustment %q invalid direction %q", spec.Key, spec.AdjustmentDirection)
				}
				reason := spec.Notes
				if reason == nil {
					t := spec.Title
					reason = &t
				}
				recID := demoSeedID("reconciliation", spec.Key)
				entryID := spec.ID
				occAt := spec.OccurredAt
				if _, err := store.ReconcileMoneyAccount(ctx, ReconcileMoneyAccountInput{
					ID:                  &recID,
					EntryID:             &entryID,
					ReconciledAt:        &occAt,
					MoneyAccountID:      accID,
					CountedBalanceMinor: counted,
					Reason:              reason,
					ActorSubject:        spec.UploaderSubject,
				}); err != nil {
					return fmt.Errorf("reconcile adjustment %q: %w", spec.Key, err)
				}
			default:
				catID, ok := catIDs[spec.CategorySlug]
				if !ok {
					return fmt.Errorf("entry %q unknown category %q", spec.Key, spec.CategorySlug)
				}
				var accPtr *uuid.UUID
				if spec.MoneyAccountKey != "" {
					aid, ok := accIDs[spec.MoneyAccountKey]
					if !ok {
						return fmt.Errorf("entry %q unknown account %q", spec.Key, spec.MoneyAccountKey)
					}
					accPtr = &aid
				}
				var immPay *ImmediateEntryPaymentInput
				if spec.ImmediatePayment != nil {
					p := spec.ImmediatePayment
					pAccID, ok := accIDs[p.MoneyAccountKey]
					if !ok {
						return fmt.Errorf("entry %q immediate payment unknown account %q", spec.Key, p.MoneyAccountKey)
					}
					pMinor, err := toMinorUnits(p.EnteredAmount)
					if err != nil {
						return fmt.Errorf("entry %q immediate payment amount: %w", spec.Key, err)
					}
					immPay = &ImmediateEntryPaymentInput{
						ID:               p.ID,
						MoneyAccountID:   pAccID,
						SiteID:           p.SiteID,
						EnteredAmount:    p.EnteredAmount,
						AmountMinorUnits: pMinor,
						Method:           p.Method,
						PaidAt:           p.PaidAt,
						Reference:        p.Reference,
						Note:             p.Note,
						IdempotencyKey:   p.IdempotencyKey,
						ActorSubject:     p.ActorSubject,
					}
				}
				title := spec.Title
				var qUnit *string
				if spec.QuantityUnit != "" {
					u := spec.QuantityUnit
					qUnit = &u
				}
				if err := store.InsertEntry(ctx, EntryInsert{
					ID:                  spec.ID,
					Type:                spec.Type,
					Title:               &title,
					CategoryID:          catID,
					EnteredAmount:       spec.EnteredAmount,
					AmountMinorUnits:    minor,
					Quantity:            spec.Quantity,
					QuantityUnit:        qUnit,
					Notes:               spec.Notes,
					OccurredAt:          spec.OccurredAt,
					PeriodFrom:          spec.PeriodFrom,
					PeriodTo:            spec.PeriodTo,
					DueOn:               spec.DueOn,
					AccountID:           accPtr,
					ProviderID:          spec.ProviderID,
					CounterpartyPartyID: spec.CounterpartyPartyID,
					PersonPartyID:       spec.PersonPartyID,
					SiteID:              spec.SiteID,
					UploaderSubject:     spec.UploaderSubject,
					ImmediatePayment:    immPay,
				}); err != nil {
					return fmt.Errorf("insert entry %q: %w", spec.Key, err)
				}
			}
		}

		for _, att := range spec.Attachments {
			_, attErr := store.GetAttachment(ctx, AttachmentOwnerEntry, spec.ID, att.ID)
			if attErr == nil {
				continue
			}
			if !errors.Is(attErr, ErrAttachmentNotFound) {
				return fmt.Errorf("lookup attachment %q: %w", att.Key, attErr)
			}
			caption := att.Caption
			if _, err := store.AddAttachment(ctx, AttachmentInsert{
				ID:               att.ID,
				OwnerType:        AttachmentOwnerEntry,
				OwnerID:          spec.ID,
				Kind:             att.Kind,
				Caption:          &caption,
				ObjectKey:        att.ObjectKey,
				OriginalFilename: att.OriginalFilename,
				MediaType:        att.MediaType,
				SizeBytes:        att.SizeBytes,
				Position:         att.Position,
				CreatedBySubject: spec.UploaderSubject,
			}, false); err != nil {
				return fmt.Errorf("insert attachment %q: %w", att.Key, err)
			}
		}
		if shouldVoid {
			var reasonPtr *string
			if trimmed := strings.TrimSpace(spec.VoidReason); trimmed != "" {
				reasonPtr = &trimmed
			}
			if err := store.VoidEntry(ctx, VoidExpenseInput{
				ID:     spec.ID,
				Actor:  spec.UploaderSubject,
				Reason: reasonPtr,
			}); err != nil {
				return fmt.Errorf("void entry %q: %w", spec.Key, err)
			}
		}
	}
	return nil
}

func seedFrytoDrafts(
	ctx context.Context,
	store *PostgresStore,
	specs []FrytoDraftSpec,
	catIDs map[string]uuid.UUID,
	accIDs map[string]uuid.UUID,
) error {
	for _, spec := range specs {
		_, _, err := store.Draft(ctx, spec.ID.String())
		if err == nil {
			continue
		}
		if !errors.Is(err, ErrExpenseNotFound) {
			return fmt.Errorf("lookup draft %q: %w", spec.Key, err)
		}
		catID, ok := catIDs[spec.CategorySlug]
		if !ok {
			return fmt.Errorf("draft %q unknown category %q", spec.Key, spec.CategorySlug)
		}
		catStr := catID.String()
		minor, err := toMinorUnits(spec.EnteredAmount)
		if err != nil {
			return fmt.Errorf("draft %q amount: %w", spec.Key, err)
		}
		var accStrPtr *string
		if spec.MoneyAccountKey != "" {
			aid, ok := accIDs[spec.MoneyAccountKey]
			if !ok {
				return fmt.Errorf("draft %q unknown account %q", spec.Key, spec.MoneyAccountKey)
			}
			s := aid.String()
			accStrPtr = &s
		}
		siteStr := spec.SiteID.String()
		var providerPtr *string
		if spec.ProviderID != nil {
			pid := spec.ProviderID.String()
			providerPtr = &pid
		}
		title := spec.Title
		entered := spec.EnteredAmount
		occ := spec.OccurredAt
		if err := store.InsertDraft(ctx, DraftInsert{
			ID:               spec.ID.String(),
			Title:            &title,
			CategoryID:       &catStr,
			EnteredAmount:    &entered,
			AmountMinorUnits: &minor,
			Notes:            spec.Notes,
			PurchaseAt:       &occ,
			DueOn:            spec.DueOn,
			AccountID:        accStrPtr,
			ProviderID:       providerPtr,
			SiteID:           &siteStr,
			Step:             spec.Step,
			UploaderSubject:  spec.UploaderSubject,
		}); err != nil {
			return fmt.Errorf("insert draft %q: %w", spec.Key, err)
		}
	}
	return nil
}

func seedFrytoPayments(
	ctx context.Context,
	store *PostgresStore,
	specs []FrytoPaymentSpec,
	accIDs map[string]uuid.UUID,
) error {
	for _, spec := range specs {
		accID, ok := accIDs[spec.MoneyAccountKey]
		if !ok {
			return fmt.Errorf("payment %q unknown account %q", spec.Key, spec.MoneyAccountKey)
		}
		minor, err := toMinorUnits(spec.EnteredAmount)
		if err != nil {
			return fmt.Errorf("payment %q amount: %w", spec.Key, err)
		}
		allocs := make([]Allocation, 0, len(spec.Allocations))
		var allocParts []string
		for _, a := range spec.Allocations {
			aMinorStr, err := toMinorUnits(a.EnteredAmount)
			if err != nil {
				return fmt.Errorf("payment %q allocation amount: %w", spec.Key, err)
			}
			var aMinor int64
			if _, scanErr := fmt.Sscan(aMinorStr, &aMinor); scanErr != nil {
				return scanErr
			}
			allocs = append(allocs, Allocation{EntryID: a.EntryID, AmountMinor: aMinor})
			allocParts = append(allocParts, a.EntryID.String()+":"+aMinorStr)
		}
		cpStr := ""
		if spec.CounterpartyPartyID != nil {
			cpStr = spec.CounterpartyPartyID.String()
		}
		pdStr := ""
		if spec.PaymentDetailID != nil {
			pdStr = spec.PaymentDetailID.String()
		}
		reqHash := financePaymentRequestHash(spec.Direction, accID.String(), minor, spec.Method, cpStr, pdStr, strings.Join(allocParts, ","))
		created, err := store.CreateFinancePayment(ctx, FinancePaymentCreateInput{
			ID:                  spec.ID,
			Direction:           spec.Direction,
			MoneyAccountID:      &accID,
			SiteID:              spec.SiteID,
			CounterpartyPartyID: spec.CounterpartyPartyID,
			PaymentDetailID:     spec.PaymentDetailID,
			EnteredAmount:       spec.EnteredAmount,
			AmountMinorUnits:    minor,
			PaidAt:              spec.PaidAt,
			Method:              spec.Method,
			Reference:           spec.Reference,
			Note:                spec.Note,
			IdempotencyKey:      spec.IdempotencyKey,
			RequestHash:         reqHash,
			ActorSubject:        spec.ActorSubject,
			Allocations:         allocs,
		})
		if err != nil {
			return fmt.Errorf("create payment %q: %w", spec.Key, err)
		}
		if spec.Voided && created.VoidedAt == nil {
			payID, parseErr := uuid.Parse(created.ID)
			if parseErr != nil {
				return parseErr
			}
			if _, err := store.VoidFinancePayment(ctx, payID, spec.ActorSubject, spec.VoidReason); err != nil {
				return fmt.Errorf("void payment %q: %w", spec.Key, err)
			}
		}
	}
	return nil
}

// demoSeedID derives a stable UUID from the parts that identify a demo row.
func demoSeedID(parts ...string) uuid.UUID {
	return uuid.NewSHA1(demoSeedNamespace, []byte(strings.Join(parts, "|")))
}
