package expenses

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/inbox"
	"github.com/manovaspace/falak/apps/api/internal/platform/outbox"
	"github.com/manovaspace/orbit-auth/tenancy"
	messagebus "github.com/manovaspace/orbit-kit/messagebus"
)

// Asset subjects (manovaspace/falak#624, design 2026-11-27-assets-module.md
// section 5, 6 and 8). Finance publishes the first two and consumes the last. The
// assets module publishes the disposal; finance turns a sale into a draft only.
const (
	SubjectAssetLinePosted = "finance.asset_line.posted"
	SubjectAssetLineVoided = "finance.asset_line.voided"
	SubjectAssetDisposed   = "assets.asset.disposed"
)

// Asset line kinds in finance.asset_line.posted. The nature of the line's
// category decides between repair and improvement.
const (
	assetLineRegister    = "register"
	assetLineRepair      = "repair"
	assetLineImprovement = "improvement"
)

// Split values of a registered line: one asset per unit, or one group asset.
const (
	AssetSplitPerUnit = "per_unit"
	AssetSplitGroup   = "group"
)

// maxAssetUnitsPerLine caps the drafts one bill line creates when it is split per
// unit, so a typo in the quantity cannot flood the module.
const maxAssetUnitsPerLine = 200

// ErrAssetMalformedEvent is returned for an asset event that cannot be used. The
// subscriber acknowledges it; a retry cannot make it valid.
var ErrAssetMalformedEvent = errors.New("expenses: malformed asset event")

// ErrAssetsModuleNotEnabled answers an asset line when the assets module is not
// enabled for the organization. Nothing is saved then.
var ErrAssetsModuleNotEnabled = errors.New("expenses: assets module is not enabled")

// AssetVerdict is the assets module's read-only answer for one asset id: whether
// the asset exists in the caller's organization and the site it belongs to.
type AssetVerdict struct {
	Found  bool
	SiteID uuid.UUID
}

// AssetPort is the read-only assets port (ADR-052). It is the only way finance
// learns about an asset: finance never reads the assets tables. Enabled answers
// the entitlement check for the caller's organization.
type AssetPort interface {
	AssetsEnabled(ctx context.Context) (bool, error)
	LookupAsset(ctx context.Context, id uuid.UUID) (AssetVerdict, error)
}

// assetLinePostedPayload is the finance.asset_line.posted body. It is the producer
// side of the contract that the assets consumer reads; the two structs are kept
// apart so neither package imports the other.
type assetLinePostedPayload struct {
	ExpenseID     string               `json:"expense_id"`
	OccurredOn    string               `json:"occurred_on"`
	CurrencyCode  string               `json:"currency_code"`
	SellerPartyID *string              `json:"seller_party_id,omitempty"`
	Lines         []assetLinePostedRow `json:"lines"`
}

type assetLinePostedRow struct {
	LineID           string  `json:"line_id"`
	Kind             string  `json:"kind"`
	Description      string  `json:"description"`
	Quantity         int     `json:"quantity"`
	Split            string  `json:"split"`
	SiteID           string  `json:"site_id"`
	AssetID          *string `json:"asset_id,omitempty"`
	AmountMinorUnits string  `json:"amount_minor_units"`
}

type assetLineVoidedPayload struct {
	ExpenseID string   `json:"expense_id"`
	LineIDs   []string `json:"line_ids"`
}

// assetDisposedPayload is the assets.asset.disposed body the finance consumer
// reads. The sale amount is in the same minor units as expense entries (rials).
type assetDisposedPayload struct {
	AssetID              string  `json:"asset_id"`
	Name                 string  `json:"name"`
	SiteID               string  `json:"site_id"`
	DisposalKind         string  `json:"disposal_kind"`
	DisposedOn           string  `json:"disposed_on"`
	SaleAmountMinorUnits *string `json:"sale_amount_minor_units,omitempty"`
	CurrencyCode         *string `json:"currency_code,omitempty"`
	BuyerPartyID         *string `json:"buyer_party_id,omitempty"`
}

// checkAssetLines applies the asset defaults to the lines of a bill and checks
// them. A line that names neither register_as_asset nor asset_id takes the default
// of defaultRegisters: it registers only when every condition holds, and it is
// otherwise saved with register_as_asset=false, so the default never refuses a
// bill. An explicit register_as_asset=true or an asset_id is checked strictly: an
// out entry, a valid split, a site the caller may write, and the assets entitlement
// (module_not_enabled). A line that names an asset must name one the caller may see
// on its site.
func (h Handler) checkAssetLines(c fiber.Ctx, entryType string, entryCategory, entrySite *uuid.UUID, lines []ExpenseLine) error {
	ctx := c.Context()
	needsModule := false
	for i := range lines {
		line := &lines[i]
		if line.AssetSplit == "" {
			line.AssetSplit = AssetSplitPerUnit
		}
		if line.RegisterAsAsset == nil {
			register, err := h.defaultRegisters(c, entryType, entryCategory, entrySite, line)
			if err != nil {
				return err
			}
			line.RegisterAsAsset = &register
		}
		register := *line.RegisterAsAsset
		if !register && line.AssetID == nil {
			continue
		}
		needsModule = true
		if entryType != EntryTypeOut {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "asset lines need an out entry")
		}
		if line.AssetSplit != AssetSplitPerUnit && line.AssetSplit != AssetSplitGroup {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "asset_split must be per_unit or group")
		}
		if register && line.AssetID != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "a line either registers new assets or names an existing one")
		}
		if register {
			if err := checkRegisterLine(c, line, entrySite); err != nil {
				return err
			}
			continue
		}
		assetID, err := uuid.Parse(strings.TrimSpace(*line.AssetID))
		if err != nil || assetID == uuid.Nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "invalid asset_id")
		}
		if err := h.checkAssetLink(c, assetID); err != nil {
			return err
		}
	}
	if needsModule {
		if h.Assets == nil {
			return apierr.New(fiber.StatusForbidden, apierr.ModuleNotEnabled, "assets module is not enabled for this organization")
		}
		enabled, err := h.Assets.AssetsEnabled(ctx)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check the assets module")
		}
		if !enabled {
			return apierr.New(fiber.StatusForbidden, apierr.ModuleNotEnabled, "assets module is not enabled for this organization")
		}
	}
	return nil
}

// defaultRegisters answers the server default of a line that names no flag. It is
// true only for an out entry, a line (or entry) category of nature assets, a valid
// split, a whole quantity from 1 to maxAssetUnitsPerLine, a site the caller may
// write, and an enabled assets module. Every other case is false and refuses
// nothing. Only an error reading the assets entitlement is returned.
func (h Handler) defaultRegisters(c fiber.Ctx, entryType string, entryCategory, entrySite *uuid.UUID, line *ExpenseLine) (bool, error) {
	if line.AssetID != nil || entryType != EntryTypeOut {
		return false, nil
	}
	if line.AssetSplit != AssetSplitPerUnit && line.AssetSplit != AssetSplitGroup {
		return false, nil
	}
	if line.Quantity < 1 || line.Quantity != math.Trunc(line.Quantity) || line.Quantity > maxAssetUnitsPerLine {
		return false, nil
	}
	catID := entryCategory
	if line.CategoryID != nil {
		parsed, err := uuid.Parse(*line.CategoryID)
		if err != nil {
			return false, nil
		}
		catID = &parsed
	}
	if catID == nil {
		return false, nil
	}
	cat, err := h.Store.Category(c.Context(), *catID)
	if err != nil || cat.Nature != NatureAssets {
		return false, nil
	}
	siteID := entrySite
	if line.SiteID != nil {
		parsed, err := uuid.Parse(strings.TrimSpace(*line.SiteID))
		if err != nil {
			return false, nil
		}
		siteID = &parsed
	}
	if siteID == nil {
		return false, nil
	}
	if err := requireSiteAnyPermission(c, uuidPtrText(siteID), identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn); err != nil {
		return false, nil
	}
	if h.Assets == nil {
		return false, nil
	}
	enabled, err := h.Assets.AssetsEnabled(c.Context())
	if err != nil {
		return false, apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check the assets module")
	}
	return enabled, nil
}

// checkRegisterLine checks the quantity, the unit cap and the site of a line that
// registers new assets.
func checkRegisterLine(c fiber.Ctx, line *ExpenseLine, entrySite *uuid.UUID) error {
	if line.Quantity < 1 || line.Quantity != math.Trunc(line.Quantity) {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "an asset line needs a whole quantity of at least 1")
	}
	if line.AssetSplit == AssetSplitPerUnit && line.Quantity > maxAssetUnitsPerLine {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, fmt.Sprintf("a per-unit asset line supports at most %d units", maxAssetUnitsPerLine))
	}
	if line.AssetSplit == AssetSplitGroup && line.Quantity < 1 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "a group asset line needs a quantity")
	}
	siteID := entrySite
	if line.SiteID != nil {
		parsed, err := uuid.Parse(*line.SiteID)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid line site_id")
		}
		siteID = &parsed
	}
	if siteID == nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "an asset line needs a site")
	}
	return requireSiteAnyPermission(c, uuidPtrText(siteID), identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn)
}

// checkAssetLink checks that a line's asset exists in the organization and that the
// caller may write to the asset's site.
func (h Handler) checkAssetLink(c fiber.Ctx, assetID uuid.UUID) error {
	verdict, err := h.Assets.LookupAsset(c.Context(), assetID)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to check the asset")
	}
	if !verdict.Found {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "asset_id is not an asset of this organization")
	}
	siteText := verdict.SiteID.String()
	return requireSiteAnyPermission(c, &siteText, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn)
}

func uuidPtrText(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	text := id.String()
	return &text
}

// rejectAssetLinesOutsideCreate refuses asset flags on draft saves and on bill
// edits that set lines. The asset lines of a bill are decided when it is created
// or posted; a later edit could drop or duplicate them.
func rejectAssetLinesOutsideCreate(lines []ExpenseLine) error {
	for _, line := range lines {
		if (line.RegisterAsAsset != nil && *line.RegisterAsAsset) || line.AssetID != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest,
				"asset lines are recorded when a bill is created or posted; they cannot be set by an edit")
		}
	}
	return nil
}

// assetSaleCategoryNatures are the categories an asset-sale draft may post under: the
// assets nature (the disposal's default), sales and other income.
var assetSaleCategoryNatures = map[CategoryNature]bool{
	NatureAssets:      true,
	NatureSales:       true,
	NatureOtherIncome: true,
}

// refuseAssetSaleLines refuses asset flags on the lines of an asset sale: an in entry
// never registers or links assets.
func refuseAssetSaleLines(lines []ExpenseLine) error {
	for _, line := range lines {
		if (line.RegisterAsAsset != nil && *line.RegisterAsAsset) || line.AssetID != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "an asset sale cannot register or link assets")
		}
	}
	return nil
}

// clearDraftAssetFlags refuses explicit asset flags on a draft save and clears the
// flag of every line. A draft never decides its asset lines; posting does.
func clearDraftAssetFlags(lines []ExpenseLine) error {
	if err := rejectAssetLinesOutsideCreate(lines); err != nil {
		return err
	}
	for i := range lines {
		lines[i].RegisterAsAsset = nil
	}
	return nil
}

// rejectAssetLineReplacement refuses an edit that replaces the lines of a bill that
// already has asset lines. Replacing them would give the lines new ids and the
// assets module would create drafts for them again.
func rejectAssetLineReplacement(current []ExpenseLine) error {
	for _, line := range current {
		if (line.RegisterAsAsset != nil && *line.RegisterAsAsset) || line.AssetID != nil {
			return apierr.New(fiber.StatusConflict, apierr.InvalidRequest,
				"the lines of a bill with asset lines cannot be replaced")
		}
	}
	return nil
}

// assetLineShare returns the minor-unit amount of one line: the entry amount in
// proportion to the line total. A bill without a positive total gives zero.
func assetLineShare(entryMinor int64, line ExpenseLine, total float64) int64 {
	if total <= 0 || entryMinor <= 0 {
		return 0
	}
	return int64(math.Round(float64(entryMinor) * lineTotal(line) / total))
}

// lineTotal is the total a line is stored with: total_price, or quantity*unit_price
// when the client sent no total_price. The stored row and the asset share both use it.
func lineTotal(line ExpenseLine) float64 {
	if line.TotalPrice == 0 && line.Quantity != 0 && line.UnitPrice != 0 {
		return line.Quantity * line.UnitPrice
	}
	return line.TotalPrice
}

// insertAssetLineEventsTx emits finance.asset_line.posted for the asset lines of a
// bill, in the bill's transaction. A bill without asset lines emits nothing. The
// seller is the bill's counterparty; the line amount is its share of the entry.
func insertAssetLineEventsTx(ctx context.Context, tx *sql.Tx, orgID, expenseID uuid.UUID, actor string,
	occurredOn time.Time, currency string, seller *uuid.UUID, entryCategory, entrySite *uuid.UUID,
	entryMinorText string, lines []ExpenseLine) error {
	var total float64
	for _, line := range lines {
		total += lineTotal(line)
	}
	entryMinor, err := strconv.ParseInt(strings.TrimSpace(entryMinorText), 10, 64)
	if err != nil {
		return fmt.Errorf("expenses: entry amount minor units: %w", err)
	}
	payload := assetLinePostedPayload{
		ExpenseID:    expenseID.String(),
		OccurredOn:   occurredOn.UTC().Format(time.DateOnly),
		CurrencyCode: currency,
	}
	if seller != nil {
		payload.SellerPartyID = uuidPtrText(seller)
	}
	for _, line := range lines {
		if (line.RegisterAsAsset == nil || !*line.RegisterAsAsset) && line.AssetID == nil {
			continue
		}
		lineID, err := uuid.Parse(line.ID)
		if err != nil {
			return fmt.Errorf("expenses: asset line id: %w", err)
		}
		row := assetLinePostedRow{
			LineID:      lineID.String(),
			Description: line.Description,
			Quantity:    int(line.Quantity),
			Split:       line.AssetSplit,
		}
		lineSite := entrySite
		if line.SiteID != nil {
			parsed, err := uuid.Parse(*line.SiteID)
			if err != nil {
				return fmt.Errorf("expenses: asset line site: %w", err)
			}
			lineSite = &parsed
		}
		if lineSite != nil {
			row.SiteID = lineSite.String()
		}
		row.AmountMinorUnits = strconv.FormatInt(assetLineShare(entryMinor, line, total), 10)
		if line.AssetID != nil {
			assetID, err := uuid.Parse(*line.AssetID)
			if err != nil {
				return fmt.Errorf("expenses: asset line asset id: %w", err)
			}
			row.AssetID = uuidPtrText(&assetID)
			nature, err := categoryNatureTx(ctx, tx, orgID, line, entryCategory)
			if err != nil {
				return err
			}
			row.Kind = assetLineRepair
			if nature == NatureAssets {
				row.Kind = assetLineImprovement
			}
			row.Split = ""
		} else {
			row.Kind = assetLineRegister
		}
		payload.Lines = append(payload.Lines, row)
	}
	if len(payload.Lines) == 0 {
		return nil
	}
	env, err := outbox.NewCrossModuleEnvelope(SubjectAssetLinePosted, expenseID, orgID, actor, payload)
	if err != nil {
		return err
	}
	return outbox.Insert(ctx, tx, SubjectAssetLinePosted, env)
}

// categoryNatureTx reads the nature of the line's category, or of the entry's when
// the line has none.
func categoryNatureTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, line ExpenseLine, entryCategory *uuid.UUID) (CategoryNature, error) {
	catID := entryCategory
	if line.CategoryID != nil {
		parsed, err := uuid.Parse(*line.CategoryID)
		if err != nil {
			return "", err
		}
		catID = &parsed
	}
	if catID == nil {
		return "", nil
	}
	var nature string
	if err := tx.QueryRowContext(ctx, `SELECT nature FROM expenses.expense_categories WHERE org_id=$1 AND id=$2`, orgID, *catID).Scan(&nature); err != nil {
		return "", err
	}
	return CategoryNature(nature), nil
}

// voidAssetLineEventsTx emits finance.asset_line.voided for the asset lines of a
// voided bill, in the void's transaction. The bill and its lines stay as they are;
// the assets module unlinks what it made from them.
func voidAssetLineEventsTx(ctx context.Context, tx *sql.Tx, orgID, expenseID uuid.UUID, actor string) error {
	rows, err := tx.QueryContext(ctx, `SELECT id FROM expenses.expense_lines
		WHERE org_id=$1 AND expense_id=$2 AND (register_as_asset OR asset_id IS NOT NULL)
		ORDER BY created_at, id`, orgID, expenseID)
	if err != nil {
		return err
	}
	var lineIDs []string
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return err
		}
		lineIDs = append(lineIDs, id.String())
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()
	if len(lineIDs) == 0 {
		return nil
	}
	env, err := outbox.NewCrossModuleEnvelope(SubjectAssetLineVoided, expenseID, orgID, actor,
		assetLineVoidedPayload{ExpenseID: expenseID.String(), LineIDs: lineIDs})
	if err != nil {
		return err
	}
	return outbox.Insert(ctx, tx, SubjectAssetLineVoided, env)
}

// ApplyAssetDisposed consumes assets.asset.disposed. Only a sale with a positive
// price creates anything: a draft in entry of nature assets, with the buyer as
// counterparty, that a person must confirm. No entry is posted and no money moves.
// The inbox claim and the draft share one transaction, and the disposal source
// is unique per asset, so a replay or a second delivery creates nothing.
func (s *PostgresStore) ApplyAssetDisposed(ctx context.Context, env messagebus.Envelope) error {
	org, actor, err := inbox.Ownership(env)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrAssetMalformedEvent, err)
	}
	var payload assetDisposedPayload
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		return fmt.Errorf("%w: %v", ErrAssetMalformedEvent, err)
	}
	assetID, err := uuid.Parse(payload.AssetID)
	if err != nil {
		return fmt.Errorf("%w: asset_id", ErrAssetMalformedEvent)
	}
	siteID, err := uuid.Parse(payload.SiteID)
	if err != nil {
		return fmt.Errorf("%w: site_id", ErrAssetMalformedEvent)
	}
	disposedOn, err := time.Parse(time.DateOnly, payload.DisposedOn)
	if err != nil {
		return fmt.Errorf("%w: disposed_on", ErrAssetMalformedEvent)
	}
	ctx = tenancy.WithOrg(ctx, org)
	tx, err := database.BeginTx(ctx, s.db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	claimed, err := inbox.Claim(ctx, tx, inbox.SchemaExpenses, env)
	if err != nil {
		return err
	}
	if !claimed {
		return tx.Commit()
	}
	if payload.DisposalKind != "sale" || payload.SaleAmountMinorUnits == nil {
		return tx.Commit()
	}
	minor, err := strconv.ParseInt(strings.TrimSpace(*payload.SaleAmountMinorUnits), 10, 64)
	if err != nil || minor < 0 {
		return fmt.Errorf("%w: sale_amount_minor_units", ErrAssetMalformedEvent)
	}
	if minor == 0 {
		return tx.Commit()
	}
	var buyer uuid.NullUUID
	if payload.BuyerPartyID != nil && *payload.BuyerPartyID != "" {
		parsed, err := uuid.Parse(*payload.BuyerPartyID)
		if err != nil {
			return fmt.Errorf("%w: buyer_party_id", ErrAssetMalformedEvent)
		}
		buyer = uuid.NullUUID{UUID: parsed, Valid: true}
	}
	category, err := activeAssetCategoryTx(ctx, tx, org)
	if err != nil {
		return err
	}
	var deleted bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM expenses.asset_disposal_tombstones WHERE org_id=$1 AND source_id=$2)`, org, assetID).Scan(&deleted); err != nil {
		return err
	}
	if deleted {
		// The draft was deleted by a person; a replayed disposal does not bring it back.
		return tx.Commit()
	}
	siteText := siteID.String()
	title := "فروش " + payload.Name
	dateText := disposedOn
	entered := rialsToTomanText(minor)
	minorText := strconv.FormatInt(minor, 10)
	if err := insertDraftTx(ctx, tx, org, DraftInsert{
		ID:               uuid.NewString(),
		Title:            &title,
		CategoryID:       category,
		EnteredAmount:    &entered,
		AmountMinorUnits: &minorText,
		PurchaseAt:       &dateText,
		SiteID:           &siteText,
		UploaderSubject:  actor,
	}, EntryTypeIn, buyer, &assetDisposalSource{AssetID: assetID}); err != nil {
		return err
	}
	return tx.Commit()
}

// assetDisposalSource marks a draft created by the disposal consumer. The source
// columns of expenses.expenses make the draft unique per asset.
type assetDisposalSource struct {
	AssetID uuid.UUID
}

// activeAssetCategoryTx picks the organization's first active category of nature
// assets, which the asset-sale draft uses. A tenant without one gets a draft with no
// category, and the person who confirms it picks one.
func activeAssetCategoryTx(ctx context.Context, tx *sql.Tx, org uuid.UUID) (*string, error) {
	var id uuid.UUID
	err := tx.QueryRowContext(ctx, `SELECT id FROM expenses.expense_categories
		WHERE org_id=$1 AND nature=$2 AND is_active
		ORDER BY sort_order, name_fa, id LIMIT 1`, org, string(NatureAssets)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	text := id.String()
	return &text, nil
}

// rialsToTomanText renders a minor-unit amount (rials, ten per toman) as the toman
// text the draft form uses, with at most one decimal place.
func rialsToTomanText(minor int64) string {
	rat := new(big.Rat).SetFrac(big.NewInt(minor), big.NewInt(10))
	return rat.FloatString(1)
}

// LogAssetMalformed records a malformed asset event before it is acknowledged.
func LogAssetMalformed(logger *slog.Logger, env messagebus.Envelope, err error) {
	if logger == nil {
		logger = slog.Default()
	}
	logger.Warn("dropping malformed asset event", "subject", env.Type, "envelope_id", env.ID, "error", err.Error())
}
