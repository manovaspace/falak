package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/sales"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/businessday"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
)

func seedPreviewSales(
	ctx context.Context,
	db *sql.DB,
	sites structure.DemoSites,
	partyStore *parties.PostgresStore,
	rateStore *rates.PostgresStore,
	subjects expenses.DemoSubjectPort,
	ref time.Time,
) error {
	discStore := discrepancies.NewPostgresStore(db)
	salesStore := sales.NewPostgresStore(db).WithDiscrepancies(seedSalesDiscrepancyAdapter{port: discrepancies.NewPort(discStore)})
	expStore := expenses.NewPostgresStore(db, subjects).
		WithPartyReader(seedPartyReader{store: partyStore}).
		WithRates(httpapi.NewRatePort(rateStore))

	// 1. Ensure Snappfood marketplace party exists.
	snappPartyID := previewSeedID("party", "marketplace-snappfood")
	if _, err := partyStore.GetParty(ctx, snappPartyID); errors.Is(err, parties.ErrNotFound) {
		if _, err := partyStore.CreateParty(ctx, parties.CreatePartyInput{
			ID:           &snappPartyID,
			Kind:         parties.PartyKind("organization"),
			DisplayName:  "اسنپ‌فود",
			Description:  strPtr("پلتفرم سفارش آنلاین غذا"),
			Roles:        []parties.RoleInput{{Role: parties.RoleSupplier}},
			ActorSubject: "seed-finance",
		}); err != nil {
			return fmt.Errorf("create snappfood party: %w", err)
		}
	} else if err != nil {
		return err
	}

	// 2. Ensure channels exist (dine_in, takeaway, own_delivery, marketplace).
	channels, err := salesStore.ListChannels(ctx, true)
	if err != nil {
		return fmt.Errorf("list sales channels: %w", err)
	}
	byKind := make(map[sales.ChannelKind]sales.Channel, len(channels))
	for _, ch := range channels {
		if _, exists := byKind[ch.Kind]; !exists {
			byKind[ch.Kind] = ch
		}
	}
	if _, ok := byKind[sales.KindDineIn]; !ok {
		ch, err := salesStore.CreateChannel(ctx, sales.CreateChannelInput{Kind: sales.KindDineIn, Name: "سالن"})
		if err != nil {
			return err
		}
		byKind[sales.KindDineIn] = ch
	}
	if _, ok := byKind[sales.KindTakeaway]; !ok {
		ch, err := salesStore.CreateChannel(ctx, sales.CreateChannelInput{Kind: sales.KindTakeaway, Name: "بیرون‌بر"})
		if err != nil {
			return err
		}
		byKind[sales.KindTakeaway] = ch
	}
	if _, ok := byKind[sales.KindOwnDelivery]; !ok {
		ch, err := salesStore.CreateChannel(ctx, sales.CreateChannelInput{Kind: sales.KindOwnDelivery, Name: "پیک مجموعه"})
		if err != nil {
			return err
		}
		byKind[sales.KindOwnDelivery] = ch
	}
	if _, ok := byKind[sales.KindMarketplace]; !ok {
		comm := int32(1500) // 15%
		delay := int32(7)
		ch, err := salesStore.CreateChannel(ctx, sales.CreateChannelInput{
			Kind:                  sales.KindMarketplace,
			Name:                  "اسنپ‌فود",
			PartyID:               &snappPartyID,
			CommissionBasisPoints: &comm,
			SettlementDelayDays:   &delay,
		})
		if err != nil {
			return err
		}
		byKind[sales.KindMarketplace] = ch
	}

	// 3. Resolve money accounts by label.
	accounts, err := expStore.MoneyAccounts(ctx, expenses.MoneyAccountListFilter{IncludeInactive: true})
	if err != nil {
		return err
	}
	accByLabel := make(map[string]uuid.UUID, len(accounts))
	for _, a := range accounts {
		accByLabel[a.Label] = uuid.MustParse(a.ID)
	}
	samanID := accByLabel["حساب جاری سامان مرکزی"]
	snappAccID := accByLabel["حساب تسویه اسنپ‌فود"]
	qarenCashID := accByLabel["صندوق نقدی قارن"]
	qarenPOSID := accByLabel["کارتخوان پذیرش قارن"]
	salmanCashID := accByLabel["صندوق نقدی سلمان"]
	salmanPOSID := accByLabel["کارتخوان پذیرش سلمان"]
	if samanID == uuid.Nil || snappAccID == uuid.Nil || qarenCashID == uuid.Nil || qarenPOSID == uuid.Nil || salmanCashID == uuid.Nil || salmanPOSID == uuid.Nil {
		return errors.New("preview sales: required money accounts not found")
	}

	// 4. Configure payment method -> money account mappings for Qaren & Salman.
	mktChID := byKind[sales.KindMarketplace].ID
	ensureMappings := func(siteID, cashID, posID uuid.UUID) error {
		desired := []sales.PaymentMethodAccountInput{
			{PaymentMethod: "cash", MoneyAccountID: cashID},
			{PaymentMethod: "card_on_pos", MoneyAccountID: posID},
			{PaymentMethod: "card_to_card", MoneyAccountID: samanID},
			{PaymentMethod: "bank_transfer", MoneyAccountID: samanID},
			{PaymentMethod: "cheque", MoneyAccountID: samanID},
			{PaymentMethod: "online_gateway", MoneyAccountID: samanID},
			{PaymentMethod: "wallet", MoneyAccountID: samanID},
			{PaymentMethod: "other", MoneyAccountID: samanID},
			{PaymentMethod: "marketplace", ChannelID: &mktChID, MoneyAccountID: snappAccID},
		}
		existing, err := salesStore.ListPaymentMethodAccounts(ctx, siteID)
		if err != nil {
			return err
		}
		keyOf := func(method string, channelID *uuid.UUID) string {
			if channelID == nil || *channelID == uuid.Nil {
				return method + "|"
			}
			return method + "|" + channelID.String()
		}
		want := make(map[string]uuid.UUID, len(desired))
		for _, d := range desired {
			want[keyOf(d.PaymentMethod, d.ChannelID)] = d.MoneyAccountID
		}
		have := make(map[string]uuid.UUID, len(existing))
		for _, e := range existing {
			have[keyOf(e.PaymentMethod, e.ChannelID)] = e.MoneyAccountID
		}
		if len(have) == len(want) {
			same := true
			for k, v := range want {
				if have[k] != v {
					same = false
					break
				}
			}
			if same {
				return nil
			}
		}
		_, err = salesStore.ReplacePaymentMethodAccounts(ctx, siteID, desired)
		return err
	}
	if err := ensureMappings(sites.QarenID, qarenCashID, qarenPOSID); err != nil {
		return fmt.Errorf("qaren payment mappings: %w", err)
	}
	if err := ensureMappings(sites.SalmanID, salmanCashID, salmanPOSID); err != nil {
		return fmt.Errorf("salman payment mappings: %w", err)
	}

	// 5. Load existing day closes for idempotency.
	existingDC, _, err := salesStore.ListDayCloses(ctx, sales.DayCloseListFilter{Page: 1, PageSize: 200})
	if err != nil {
		return err
	}
	hasDC := make(map[string]sales.DayClose, len(existingDC))
	for _, dc := range existingDC {
		hasDC[dc.SiteID.String()+"|"+dc.BusinessDate] = dc
	}

	channelNames := map[uuid.UUID]string{
		byKind[sales.KindDineIn].ID:      byKind[sales.KindDineIn].Name,
		byKind[sales.KindTakeaway].ID:    byKind[sales.KindTakeaway].Name,
		byKind[sales.KindOwnDelivery].ID: byKind[sales.KindOwnDelivery].Name,
		byKind[sales.KindMarketplace].ID: byKind[sales.KindMarketplace].Name,
	}
	poster := seedSalesFinancePort{poster: expStore}
	boxes := seedSalesCashBoxReader{store: expStore}

	dineInID := byKind[sales.KindDineIn].ID
	takeawayID := byKind[sales.KindTakeaway].ID
	ownDelivID := byKind[sales.KindOwnDelivery].ID

	staffMehdiID := previewExpensesSeedID("party", "staff-mehdi")
	staffNedaID := previewExpensesSeedID("party", "staff-neda")
	courierRezaID := previewExpensesSeedID("party", "courier-reza")

	// Day closes across both sites covering closed, mismatch, reopened and open states.
	type dcSpec struct {
		siteID      uuid.UUID
		daysAgo     int
		posAmt      int64 // minor units (IRR)
		cashAmt     int64
		mktAmt      int64
		tipAmt      int64
		cashDiff    int64
		difference  string
		close       bool
		reopen      bool
		reopenNote  string
		personTipID *uuid.UUID
		personTip   int64
	}
	mehdiPersonTip := &staffMehdiID
	specs := []dcSpec{
		{sites.QarenID, 9, 118_000_000, 30_000_000, 44_000_000, 5_500_000, -250_000, "کسری صندوق نقدی و ثبت‌نشده در شب", true, false, "", nil, 0},
		{sites.QarenID, 8, 125_000_000, 32_000_000, 48_000_000, 6_000_000, 0, "", true, false, "", nil, 0},
		{sites.QarenID, 6, 142_000_000, 38_000_000, 52_000_000, 7_500_000, 0, "", true, false, "", nil, 0},
		{sites.QarenID, 4, 136_000_000, 35_000_000, 44_000_000, 6_500_000, 0, "", true, false, "", nil, 0},
		{sites.QarenID, 3, 121_000_000, 31_000_000, 41_000_000, 5_800_000, 0, "", true, true, "اصلاح فروش نقدی ثبت‌نشده و بازبینی دسته چک", nil, 0},
		{sites.QarenID, 2, 158_000_000, 41_000_000, 59_000_000, 8_000_000, 0, "", true, false, "", mehdiPersonTip, 2_500_000},
		// Yesterday open day close at Qaren (lights up Needs-Attention!).
		{sites.QarenID, 1, 134_000_000, 29_000_000, 45_000_000, 5_000_000, 0, "", false, false, "", nil, 0},
		// Salman closed day closes.
		{sites.SalmanID, 7, 108_000_000, 26_000_000, 39_000_000, 4_500_000, 0, "", true, false, "", nil, 0},
		{sites.SalmanID, 5, 118_000_000, 31_000_000, 42_000_000, 5_000_000, 150_000, "اضافه پرداخت مشتری و اصلاح صندوق", true, false, "", nil, 0},
		{sites.SalmanID, 3, 129_000_000, 34_000_000, 46_000_000, 5_500_000, 0, "", true, false, "", nil, 0},
		// Yesterday open day close at Salman.
		{sites.SalmanID, 1, 112_000_000, 27_000_000, 40_000_000, 4_000_000, 0, "", false, false, "", nil, 0},
	}

	for _, sp := range specs {
		d := ref.AddDate(0, 0, -sp.daysAgo)
		bDate := businessday.NewDate(d.Year(), d.Month(), d.Day())
		key := sp.siteID.String() + "|" + bDate.String()
		dc, exists := hasDC[key]
		if !exists {
			openCash := int64(20_000_000)
			countedCash := openCash + sp.cashAmt + sp.cashDiff
			ordersPOS := int32(42)
			ordersCash := int32(16)
			ordersDeliv := int32(12)
			ordersMkt := int32(21)

			tips := []sales.DayCloseTipInput{
				{
					PaymentMethod: "cash",
					SplitMode:     sales.TipSplitShared,
					AmountMinor:   sp.tipAmt,
				},
			}
			if sp.personTipID != nil && sp.personTip > 0 {
				tips = append(tips, sales.DayCloseTipInput{
					PaymentMethod: "card_on_pos",
					SplitMode:     sales.TipSplitPerson,
					PersonPartyID: sp.personTipID,
					AmountMinor:   sp.personTip,
				})
			}

			dc, err = salesStore.CreateDayClose(ctx, sales.CreateDayCloseInput{
				SiteID:           sp.siteID,
				BusinessDate:     bDate,
				Notes:            strPtr("جمع‌بندی فروش شیفت روز و شب"),
				OpeningCashMinor: &openCash,
				CountedCashMinor: &countedCash,
				Lines: []sales.DayCloseLineInput{
					{ChannelID: &dineInID, PaymentMethod: "card_on_pos", AmountMinor: sp.posAmt, OrderCount: &ordersPOS},
					{ChannelID: &takeawayID, PaymentMethod: "cash", AmountMinor: sp.cashAmt, OrderCount: &ordersCash},
					{ChannelID: &ownDelivID, PaymentMethod: "card_to_card", AmountMinor: 18_000_000, OrderCount: &ordersDeliv},
					{ChannelID: &mktChID, PaymentMethod: "marketplace", AmountMinor: sp.mktAmt, OrderCount: &ordersMkt},
				},
				Tips:         tips,
				ActorSubject: "seed-demo",
			})
			if err != nil {
				return fmt.Errorf("create day close %s: %w", key, err)
			}
		}
		if sp.close {
			if dc.Status == sales.DayCloseStatusOpen {
				alreadyReopened := sp.reopen && dc.ReopenedAt != nil
				if !alreadyReopened {
					occAt := time.Date(d.Year(), d.Month(), d.Day(), 23, 30, 0, 0, tehranLoc()).UTC()
					winStart := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, tehranLoc()).UTC()
					winEnd := winStart.Add(24 * time.Hour)
					diffNote := "تطبیق صندوق پایان شیفت"
					if sp.difference != "" {
						diffNote = sp.difference
					}
					dc, err = salesStore.CloseDayClose(ctx, dc.ID, sales.CloseDayCloseInput{
						ExpectedVersion: &dc.Version,
						DifferenceNote:  strPtr(diffNote),
						OccurredAt:      occAt,
						WindowStart:     winStart,
						WindowEnd:       winEnd,
						ActorSubject:    "seed-finance",
						ChannelNames:    channelNames,
						Boxes:           boxes,
						Poster:          poster,
					})
					if err != nil {
						return fmt.Errorf("close day close %s: %w", key, err)
					}
				}
			}
			if sp.reopen && dc.Status == sales.DayCloseStatusClosed {
				reason := sp.reopenNote
				if reason == "" {
					reason = "بازبینی مجدد فروش"
				}
				dc, err = salesStore.ReopenDayClose(ctx, dc.ID, sales.ReopenDayCloseInput{
					ExpectedVersion: &dc.Version,
					Reason:          reason,
					ActorSubject:    "seed-finance",
					Poster:          poster,
				})
				if err != nil {
					return fmt.Errorf("reopen day close %s: %w", key, err)
				}
			}
		}
	}

	// 6. Tip payouts across shared and person pools (idempotent by IdempotencyKey).
	tipFin := seedTipPayoutFinance{poster: expStore}
	courierHosseinID := previewExpensesSeedID("party", "courier-hossein")
	tipPayouts := []sales.TipPayoutRequest{
		{
			SiteID:         sites.QarenID,
			Pool:           sales.TipPoolShared,
			Kind:           sales.TipPayoutKindCash,
			SplitMode:      sales.TipSplitEqual,
			IdempotencyKey: "seed:preview|tip-payout|qaren-1",
			Recipients: []sales.TipRecipient{
				{PartyID: staffMehdiID},
				{PartyID: courierRezaID},
			},
			ActorSubject: "seed-finance",
			OccurredAt:   ref.AddDate(0, 0, -1).UTC(),
		},
		{
			SiteID:         sites.SalmanID,
			Pool:           sales.TipPoolShared,
			Kind:           sales.TipPayoutKindCash,
			SplitMode:      sales.TipSplitEqual,
			IdempotencyKey: "seed:preview|tip-payout|salman-1",
			Recipients: []sales.TipRecipient{
				{PartyID: staffNedaID},
				{PartyID: courierHosseinID},
			},
			ActorSubject: "seed-finance",
			OccurredAt:   ref.AddDate(0, 0, -1).UTC(),
		},
		{
			SiteID:         sites.QarenID,
			Pool:           sales.TipPoolPerson,
			PersonPartyID:  &staffMehdiID,
			Kind:           sales.TipPayoutKindCash,
			SplitMode:      sales.TipSplitDirect,
			IdempotencyKey: "seed:preview|tip-payout|qaren-person-mehdi-1",
			Recipients: []sales.TipRecipient{
				{PartyID: staffMehdiID},
			},
			ActorSubject: "seed-finance",
			OccurredAt:   ref.AddDate(0, 0, -1).UTC(),
		},
	}
	for _, req := range tipPayouts {
		if _, _, err := salesStore.PayTips(ctx, req, tipFin); err != nil {
			return fmt.Errorf("pay preview tips %s: %w", req.IdempotencyKey, err)
		}
	}

	return nil
}

type seedPartyReader struct{ store *parties.PostgresStore }

func (p seedPartyReader) PartyExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return p.store.PartyExists(ctx, id)
}

func (p seedPartyReader) PartyNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	return p.store.PartyNames(ctx, ids)
}

func (p seedPartyReader) SearchPartyIDs(ctx context.Context, q string) ([]uuid.UUID, error) {
	return p.store.SearchPartyIDs(ctx, q)
}

func (p seedPartyReader) PartyRoles(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID][]expenses.PartyRole, error) {
	raw, err := p.store.PartyRoles(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID][]expenses.PartyRole, len(raw))
	for k, roles := range raw {
		mapped := make([]expenses.PartyRole, len(roles))
		for i, r := range roles {
			mapped[i] = expenses.PartyRole(r)
		}
		out[k] = mapped
	}
	return out, nil
}

func (p seedPartyReader) PartyPaymentDetailBelongsToParty(ctx context.Context, partyID, detailID uuid.UUID) (bool, error) {
	return p.store.PartyPaymentDetailBelongsToParty(ctx, partyID, detailID)
}

type seedSalesCashBoxReader struct{ store *expenses.PostgresStore }

func (r seedSalesCashBoxReader) SiteCashBoxesSummary(ctx context.Context, query sales.SiteCashBoxesQuery) (sales.SiteCashBoxesSummary, error) {
	res, err := r.store.SiteCashBoxesSummary(ctx, expenses.SiteCashBoxesQuery{
		SiteID:             query.SiteID,
		PreferredCashBoxID: query.PreferredCashBoxID,
		WindowStart:        query.WindowStart,
		WindowEnd:          query.WindowEnd,
		ExcludeDayCloseID:  query.ExcludeDayCloseID,
	})
	if err != nil {
		return sales.SiteCashBoxesSummary{}, err
	}
	var out sales.SiteCashBoxesSummary
	if res.CashBox != nil {
		out.CashBox = &sales.SiteBoxSummary{
			AccountID:    res.CashBox.AccountID,
			Currency:     res.CashBox.Currency,
			OpeningMinor: res.CashBox.OpeningMinor,
			InMinor:      res.CashBox.InMinor,
			OutMinor:     res.CashBox.OutMinor,
		}
	}
	if res.TipBox != nil {
		out.TipBox = &sales.SiteBoxSummary{
			AccountID:    res.TipBox.AccountID,
			Currency:     res.TipBox.Currency,
			OpeningMinor: res.TipBox.OpeningMinor,
			InMinor:      res.TipBox.InMinor,
			OutMinor:     res.TipBox.OutMinor,
		}
	}
	return out, nil
}

type seedSalesFinancePort struct{ poster *expenses.PostgresStore }

func (p seedSalesFinancePort) PostDayCloseEntries(ctx context.Context, input sales.PostDayCloseInput) ([]uuid.UUID, error) {
	totals := make([]expenses.DayCloseAccountTotal, len(input.AccountTotals))
	for i, t := range input.AccountTotals {
		totals[i] = expenses.DayCloseAccountTotal{
			MoneyAccountID: t.MoneyAccountID,
			AmountMinor:    t.AmountMinor,
			PaymentMethod:  t.PaymentMethod,
		}
	}
	tips := make([]expenses.DayCloseTipPosting, len(input.TipPostings))
	for i, t := range input.TipPostings {
		tips[i] = expenses.DayCloseTipPosting{
			MoneyAccountID: t.MoneyAccountID,
			AmountMinor:    t.AmountMinor,
			PaymentMethod:  t.PaymentMethod,
			PersonPartyID:  t.PersonPartyID,
		}
	}
	var adj *expenses.DayCloseCashAdjustment
	if input.CashAdjustment != nil {
		adj = &expenses.DayCloseCashAdjustment{
			MoneyAccountID: input.CashAdjustment.MoneyAccountID,
			DeltaMinor:     input.CashAdjustment.DeltaMinor,
		}
	}
	return p.poster.PostDayCloseEntries(ctx, expenses.DayClosePostInput{
		DayCloseID:     input.DayCloseID,
		SiteID:         input.SiteID,
		BusinessDate:   input.BusinessDate.String(),
		Version:        input.Version,
		OccurredAt:     input.OccurredAt,
		ActorSubject:   input.ActorSubject,
		AccountTotals:  totals,
		TipPostings:    tips,
		CashAdjustment: adj,
	})
}

func (p seedSalesFinancePort) ReverseDayCloseEntries(ctx context.Context, input sales.ReverseDayCloseInput) error {
	return p.poster.ReverseDayCloseEntries(ctx, expenses.DayCloseReverseInput{
		DayCloseID:    input.DayCloseID,
		ClosedVersion: input.ClosedVersion,
		ReopenVersion: input.ReopenVersion,
		ActorSubject:  input.ActorSubject,
		Reason:        input.Reason,
	})
}

func (p seedSalesFinancePort) DayCloseArtifacts(ctx context.Context, keys []sales.DayCloseArtifactKey) (map[uuid.UUID]sales.DayCloseArtifacts, error) {
	return nil, nil
}

type seedTipPayoutFinance struct{ poster *expenses.PostgresStore }

func (f seedTipPayoutFinance) PostTipPayout(ctx context.Context, input sales.TipPayoutPostInput) ([]uuid.UUID, error) {
	lines := make([]expenses.TipPayoutPostLine, 0, len(input.Lines))
	for _, line := range input.Lines {
		lines = append(lines, expenses.TipPayoutPostLine{PersonPartyID: line.PartyID, AmountMinor: line.AmountMinor})
	}
	return f.poster.PostTipPayout(ctx, expenses.TipPayoutPost{
		PayoutID:       input.PayoutID,
		SiteID:         input.SiteID,
		Kind:           input.Kind,
		TotalMinor:     input.TotalMinor,
		MenuValueMinor: input.MenuValueMinor,
		Lines:          lines,
		OccurredAt:     input.OccurredAt,
		ActorSubject:   input.ActorSubject,
	})
}

func seedDiscrepancyUnit(unit string) string {
	switch strings.ToUpper(strings.TrimSpace(unit)) {
	case "", "IRR", "RIAL":
		return "ریال"
	case "IRT", "TOMAN":
		return "تومان"
	default:
		return strings.TrimSpace(unit)
	}
}

type seedSalesDiscrepancyAdapter struct{ port discrepancies.Port }

func (a seedSalesDiscrepancyAdapter) OpenCashOverShortDiscrepancy(ctx context.Context, input sales.CashOverShortDiscrepancyInput) (uuid.UUID, error) {
	tx, ok := database.TxFrom(ctx)
	if !ok {
		return uuid.Nil, fmt.Errorf("missing transaction in context")
	}
	detectedAt := input.OccurredAt.UTC()
	siteID := input.SiteID
	created, err := a.port.OpenTx(ctx, tx, discrepancies.OpenInput{
		SiteID:       &siteID,
		Kind:         discrepancies.KindCashOverShort,
		SourceRefs:   []refs.Ref{{Module: "sales", Type: "day_close", ID: input.DayCloseID, Version: int64(input.Version)}},
		Expected:     strconv.FormatInt(input.ExpectedMinor, 10),
		Actual:       strconv.FormatInt(input.ActualMinor, 10),
		Difference:   strconv.FormatInt(input.OverShortMinor, 10),
		Unit:         seedDiscrepancyUnit(input.Unit),
		DetectedAt:   &detectedAt,
		AssignedRole: "site_manager",
	})
	if err != nil {
		return uuid.Nil, err
	}
	return created.ID, nil
}

func (a seedSalesDiscrepancyAdapter) CloseBySource(ctx context.Context, source, closingRef refs.Ref, actor, note string) (int, error) {
	tx, ok := database.TxFrom(ctx)
	if !ok {
		return 0, fmt.Errorf("missing transaction in context")
	}
	return a.port.CloseBySourceTx(ctx, tx, source, closingRef, actor, note)
}

func (a seedSalesDiscrepancyAdapter) DiscrepanciesByDayClose(ctx context.Context, dayCloseIDs []uuid.UUID) ([]sales.DayCloseDiscrepancyRef, error) {
	raw, err := a.port.DiscrepanciesBySourceRecords(ctx, "sales", "day_close", dayCloseIDs)
	if err != nil {
		return nil, err
	}
	out := make([]sales.DayCloseDiscrepancyRef, len(raw))
	for i, r := range raw {
		out[i] = sales.DayCloseDiscrepancyRef{
			DiscrepancyID: r.DiscrepancyID,
			DayCloseID:    r.SourceRecordID,
			Version:       r.SourceVersion,
		}
	}
	return out, nil
}
