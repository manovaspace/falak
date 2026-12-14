package expenses

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// CategoryNature is the closed set of 10 financial natures (ADR-079, Money §3).
// Opposite entry direction means refund or correction of that nature.
type CategoryNature string

const (
	NatureSales         CategoryNature = "sales"
	NatureCostOfSales   CategoryNature = "cost_of_sales"
	NatureStaff         CategoryNature = "staff"
	NatureOperating     CategoryNature = "operating"
	NatureOtherIncome   CategoryNature = "other_income"
	NatureTax           CategoryNature = "tax"
	NatureAssets        CategoryNature = "assets"
	NatureOwner         CategoryNature = "owner"
	NatureFinancing     CategoryNature = "financing"
	NatureHeldForOthers CategoryNature = "held_for_others"
)

// MaxCategoryDepth is the maximum allowed depth of the category tree (Money §4.2).
const MaxCategoryDepth = 3

var allCategoryNatures = []CategoryNature{
	NatureSales,
	NatureCostOfSales,
	NatureStaff,
	NatureOperating,
	NatureOtherIncome,
	NatureTax,
	NatureAssets,
	NatureOwner,
	NatureFinancing,
	NatureHeldForOthers,
}

// AllNatures returns a copy of the 10 closed category natures.
func AllNatures() []CategoryNature {
	out := make([]CategoryNature, len(allCategoryNatures))
	copy(out, allCategoryNatures)
	return out
}

// ValidNature reports whether value is one of the 10 closed natures.
func ValidNature(value CategoryNature) bool {
	switch value {
	case NatureSales, NatureCostOfSales, NatureStaff, NatureOperating, NatureOtherIncome,
		NatureTax, NatureAssets, NatureOwner, NatureFinancing, NatureHeldForOthers:
		return true
	default:
		return false
	}
}

// NormalDirection returns the normal and opposite entry directions ("in" / "out")
// for a closed nature (Money §3). The opposite direction represents a refund,
// return, sale, or correction of that same nature.
func NormalDirection(nature CategoryNature) (normal, opposite string, ok bool) {
	switch nature {
	case NatureSales, NatureOtherIncome, NatureHeldForOthers:
		return "in", "out", true
	case NatureCostOfSales, NatureStaff, NatureOperating, NatureTax, NatureAssets, NatureOwner, NatureFinancing:
		return "out", "in", true
	default:
		return "", "", false
	}
}

// CoreFieldMode configures whether a core entry field is required, optional, or
// hidden for a category (ADR-079).
type CoreFieldMode string

const (
	FieldRequired CoreFieldMode = "required"
	FieldOptional CoreFieldMode = "optional"
	FieldHidden   CoreFieldMode = "hidden"
)

// ValidCoreFieldMode reports whether mode is required, optional, or hidden.
func ValidCoreFieldMode(mode CoreFieldMode) bool {
	switch mode {
	case FieldRequired, FieldOptional, FieldHidden:
		return true
	default:
		return false
	}
}

// CoreFieldToggles holds the 6 core-field toggles per category (ADR-079, Money §4.2).
type CoreFieldToggles struct {
	Counterparty CoreFieldMode `json:"counterparty"`
	Person       CoreFieldMode `json:"person"`
	Site         CoreFieldMode `json:"site"`
	ItemLines    CoreFieldMode `json:"item_lines"`
	Attachment   CoreFieldMode `json:"attachment"`
	Period       CoreFieldMode `json:"period"`
}

// CoreFieldTogglesPatch updates one or more core-field toggles.
type CoreFieldTogglesPatch struct {
	Counterparty *CoreFieldMode `json:"counterparty,omitempty"`
	Person       *CoreFieldMode `json:"person,omitempty"`
	Site         *CoreFieldMode `json:"site,omitempty"`
	ItemLines    *CoreFieldMode `json:"item_lines,omitempty"`
	Attachment   *CoreFieldMode `json:"attachment,omitempty"`
	Period       *CoreFieldMode `json:"period,omitempty"`
}

// DefaultCoreFieldToggles returns the backward-compatible default toggles
// where all 6 core fields are optional.
func DefaultCoreFieldToggles() CoreFieldToggles {
	return CoreFieldToggles{
		Counterparty: FieldOptional,
		Person:       FieldOptional,
		Site:         FieldOptional,
		ItemLines:    FieldOptional,
		Attachment:   FieldOptional,
		Period:       FieldOptional,
	}
}

// Validate checks that all 6 core-field toggles hold valid modes.
func (t CoreFieldToggles) Validate() error {
	for _, item := range []struct {
		name string
		mode CoreFieldMode
	}{
		{"counterparty", t.Counterparty},
		{"person", t.Person},
		{"site", t.Site},
		{"item_lines", t.ItemLines},
		{"attachment", t.Attachment},
		{"period", t.Period},
	} {
		if !ValidCoreFieldMode(item.mode) {
			return fmt.Errorf("%w: toggle %q must be required, optional, or hidden", ErrExpenseCategoryInvalidFieldToggles, item.name)
		}
	}
	return nil
}

// Merge applies patch onto t, validates each updated mode, and returns the
// resulting toggles.
func (t CoreFieldToggles) Merge(patch CoreFieldTogglesPatch) (CoreFieldToggles, error) {
	out := t
	if patch.Counterparty != nil {
		out.Counterparty = CoreFieldMode(strings.ToLower(strings.TrimSpace(string(*patch.Counterparty))))
	}
	if patch.Person != nil {
		out.Person = CoreFieldMode(strings.ToLower(strings.TrimSpace(string(*patch.Person))))
	}
	if patch.Site != nil {
		out.Site = CoreFieldMode(strings.ToLower(strings.TrimSpace(string(*patch.Site))))
	}
	if patch.ItemLines != nil {
		out.ItemLines = CoreFieldMode(strings.ToLower(strings.TrimSpace(string(*patch.ItemLines))))
	}
	if patch.Attachment != nil {
		out.Attachment = CoreFieldMode(strings.ToLower(strings.TrimSpace(string(*patch.Attachment))))
	}
	if patch.Period != nil {
		out.Period = CoreFieldMode(strings.ToLower(strings.TrimSpace(string(*patch.Period))))
	}
	if err := out.Validate(); err != nil {
		return CoreFieldToggles{}, err
	}
	return out, nil
}

func decodeFieldToggles(raw json.RawMessage) (CoreFieldToggles, error) {
	toggles := DefaultCoreFieldToggles()
	if len(raw) == 0 {
		return toggles, nil
	}
	if err := json.Unmarshal(raw, &toggles); err != nil {
		return CoreFieldToggles{}, fmt.Errorf("decode category field_toggles: %w", err)
	}
	if toggles.Counterparty == "" {
		toggles.Counterparty = FieldOptional
	}
	if toggles.Person == "" {
		toggles.Person = FieldOptional
	}
	if toggles.Site == "" {
		toggles.Site = FieldOptional
	}
	if toggles.ItemLines == "" {
		toggles.ItemLines = FieldOptional
	}
	if toggles.Attachment == "" {
		toggles.Attachment = FieldOptional
	}
	if toggles.Period == "" {
		toggles.Period = FieldOptional
	}
	return toggles, nil
}

// CoreFieldPresence captures whether each core field was supplied on an entry or
// expense write request.
type CoreFieldPresence struct {
	Counterparty bool
	Person       bool
	Site         bool
	ItemLines    bool
	Attachment   bool
	Period       bool
}

// CoreFieldValidationError reports a core field missing when required or
// supplied when hidden by the selected category.
type CoreFieldValidationError struct {
	Field string
	Rule  CoreFieldMode
}

func (e *CoreFieldValidationError) Error() string {
	if e.Rule == FieldRequired {
		return fmt.Sprintf("core field %q is required by this category", e.Field)
	}
	return fmt.Sprintf("core field %q is hidden by this category", e.Field)
}

// ValidateCategoryCoreFields enforces all 6 category core-field toggles
// against the fields supplied on an entry/expense create or draft post.
func ValidateCategoryCoreFields(toggles CoreFieldToggles, presence CoreFieldPresence) error {
	return validateCategoryCoreFields(toggles, presence, presence)
}

// ValidateCategoryCoreFieldsUpdate enforces a category's core-field toggles on
// an entry/expense edit: required checks the field's value after the edit, while
// hidden refuses a field only when the request sets it to a value.
func ValidateCategoryCoreFieldsUpdate(toggles CoreFieldToggles, after, set CoreFieldPresence) error {
	return validateCategoryCoreFields(toggles, after, set)
}

func validateCategoryCoreFields(toggles CoreFieldToggles, requiredPresence, hiddenPresence CoreFieldPresence) error {
	checks := []struct {
		name           string
		mode           CoreFieldMode
		presentForReq  bool
		presentForHide bool
	}{
		{"counterparty", toggles.Counterparty, requiredPresence.Counterparty, hiddenPresence.Counterparty},
		{"person", toggles.Person, requiredPresence.Person, hiddenPresence.Person},
		{"site", toggles.Site, requiredPresence.Site, hiddenPresence.Site},
		{"item_lines", toggles.ItemLines, requiredPresence.ItemLines, hiddenPresence.ItemLines},
		{"attachment", toggles.Attachment, requiredPresence.Attachment, hiddenPresence.Attachment},
		{"period", toggles.Period, requiredPresence.Period, hiddenPresence.Period},
	}
	for _, check := range checks {
		switch check.mode {
		case FieldRequired:
			if !check.presentForReq {
				return &CoreFieldValidationError{Field: check.name, Rule: FieldRequired}
			}
		case FieldHidden:
			if check.presentForHide {
				return &CoreFieldValidationError{Field: check.name, Rule: FieldHidden}
			}
		}
	}
	return nil
}

// TemplateCategory defines one category in the restaurant industry template (Money §4.3).
type TemplateCategory struct {
	Slug         string
	ParentSlug   string
	Depth        int
	Nature       CategoryNature
	NameFA       string
	NameEN       string
	StandardCode string
	Toggles      CoreFieldToggles
	SortOrder    int
}

func templateWithToggles(overrides func(*CoreFieldToggles)) CoreFieldToggles {
	t := DefaultCoreFieldToggles()
	if overrides != nil {
		overrides(&t)
	}
	return t
}

// RestaurantTemplate returns the normalized restaurant category tree covering
// all 10 closed natures, up to depth 3, standard mappings, and §4.3 toggles.
func RestaurantTemplate() []TemplateCategory {
	salesCorrectionToggles := templateWithToggles(func(t *CoreFieldToggles) {
		t.Person = FieldHidden
		t.ItemLines = FieldHidden
		t.Period = FieldHidden
	})
	itemLinesOnlyToggles := templateWithToggles(func(t *CoreFieldToggles) {
		t.Person = FieldHidden
		t.Period = FieldHidden
	})
	salaryToggles := templateWithToggles(func(t *CoreFieldToggles) {
		t.Counterparty = FieldHidden
		t.Person = FieldRequired
		t.ItemLines = FieldHidden
	})
	staffMealsToggles := templateWithToggles(func(t *CoreFieldToggles) {
		t.Person = FieldRequired
		t.Period = FieldHidden
	})
	periodOnlyToggles := templateWithToggles(func(t *CoreFieldToggles) {
		t.Person = FieldHidden
		t.ItemLines = FieldHidden
	})
	logisticsToggles := templateWithToggles(func(t *CoreFieldToggles) {
		t.ItemLines = FieldHidden
		t.Period = FieldHidden
	})
	minimalToggles := templateWithToggles(func(t *CoreFieldToggles) {
		t.Person = FieldHidden
		t.ItemLines = FieldHidden
		t.Period = FieldHidden
	})
	ownerToggles := templateWithToggles(func(t *CoreFieldToggles) {
		t.Counterparty = FieldHidden
		t.Person = FieldRequired
		t.Site = FieldHidden
		t.ItemLines = FieldHidden
		t.Period = FieldHidden
	})
	staffAdvanceToggles := templateWithToggles(func(t *CoreFieldToggles) {
		t.Counterparty = FieldHidden
		t.Person = FieldRequired
		t.ItemLines = FieldHidden
		t.Period = FieldHidden
	})
	tipsToggles := templateWithToggles(func(t *CoreFieldToggles) {
		t.Counterparty = FieldHidden
		t.ItemLines = FieldHidden
		t.Attachment = FieldHidden
		t.Period = FieldHidden
	})

	return []TemplateCategory{
		// 1. sales
		{Slug: "sales-correction", Depth: 1, Nature: NatureSales, NameFA: "اصلاح فروش", NameEN: "Sales Correction", StandardCode: "sales_correction", Toggles: salesCorrectionToggles, SortOrder: 10},

		// 2. cost_of_sales (depth 1 -> 2 -> 3)
		{Slug: "ingredients", Depth: 1, Nature: NatureCostOfSales, NameFA: "مواد اولیه", NameEN: "Ingredients", StandardCode: "ingredients", Toggles: itemLinesOnlyToggles, SortOrder: 20},
		{Slug: "food-ingredients", ParentSlug: "ingredients", Depth: 2, Nature: NatureCostOfSales, NameFA: "خوراکی", NameEN: "Food & Beverage", StandardCode: "food_ingredients", Toggles: itemLinesOnlyToggles, SortOrder: 21},
		{Slug: "meat-poultry", ParentSlug: "food-ingredients", Depth: 3, Nature: NatureCostOfSales, NameFA: "گوشت و مرغ", NameEN: "Meat & Poultry", StandardCode: "meat_poultry", Toggles: itemLinesOnlyToggles, SortOrder: 22},
		{Slug: "bread", ParentSlug: "food-ingredients", Depth: 3, Nature: NatureCostOfSales, NameFA: "نان", NameEN: "Bread", StandardCode: "bread", Toggles: itemLinesOnlyToggles, SortOrder: 23},
		{Slug: "produce", ParentSlug: "food-ingredients", Depth: 3, Nature: NatureCostOfSales, NameFA: "سبزیجات و میوه", NameEN: "Produce", StandardCode: "produce", Toggles: itemLinesOnlyToggles, SortOrder: 24},
		{Slug: "beverages", ParentSlug: "food-ingredients", Depth: 3, Nature: NatureCostOfSales, NameFA: "نوشیدنی", NameEN: "Beverages", StandardCode: "beverages", Toggles: itemLinesOnlyToggles, SortOrder: 25},
		{Slug: "packaging", Depth: 1, Nature: NatureCostOfSales, NameFA: "بسته‌بندی و یکبار مصرف", NameEN: "Packaging & Disposables", StandardCode: "packaging", Toggles: itemLinesOnlyToggles, SortOrder: 26},

		// 3. staff (person required)
		{Slug: "salary", Depth: 1, Nature: NatureStaff, NameFA: "حقوق", NameEN: "Salary", StandardCode: "salary", Toggles: salaryToggles, SortOrder: 30},
		{Slug: "overtime-bonus", Depth: 1, Nature: NatureStaff, NameFA: "اضافه‌کار و پاداش", NameEN: "Overtime & Bonus", StandardCode: "overtime_bonus", Toggles: salaryToggles, SortOrder: 31},
		{Slug: "employer-insurance", Depth: 1, Nature: NatureStaff, NameFA: "بیمه کار", NameEN: "Employer Insurance", StandardCode: "employer_insurance", Toggles: salaryToggles, SortOrder: 32},
		{Slug: "staff-meals", Depth: 1, Nature: NatureStaff, NameFA: "غذای پرسنل", NameEN: "Staff Meals", StandardCode: "staff_meals", Toggles: staffMealsToggles, SortOrder: 33},

		// 4. operating
		{Slug: "rent", Depth: 1, Nature: NatureOperating, NameFA: "اجاره", NameEN: "Rent", StandardCode: "rent", Toggles: periodOnlyToggles, SortOrder: 40},
		{Slug: "energy", Depth: 1, Nature: NatureOperating, NameFA: "انرژی", NameEN: "Energy & Utilities", StandardCode: "utilities", Toggles: periodOnlyToggles, SortOrder: 41},
		{Slug: "water", ParentSlug: "energy", Depth: 2, Nature: NatureOperating, NameFA: "آب", NameEN: "Water", StandardCode: "water", Toggles: periodOnlyToggles, SortOrder: 42},
		{Slug: "electricity", ParentSlug: "energy", Depth: 2, Nature: NatureOperating, NameFA: "برق", NameEN: "Electricity", StandardCode: "electricity", Toggles: periodOnlyToggles, SortOrder: 43},
		{Slug: "gas", ParentSlug: "energy", Depth: 2, Nature: NatureOperating, NameFA: "گاز", NameEN: "Gas", StandardCode: "gas", Toggles: periodOnlyToggles, SortOrder: 44},
		{Slug: "logistics", Depth: 1, Nature: NatureOperating, NameFA: "لجستیک", NameEN: "Logistics", StandardCode: "logistics", Toggles: logisticsToggles, SortOrder: 45},
		{Slug: "repairs-maintenance", Depth: 1, Nature: NatureOperating, NameFA: "تعمیرات و نگهداری", NameEN: "Repairs & Maintenance", StandardCode: "repairs_maintenance", Toggles: itemLinesOnlyToggles, SortOrder: 46},
		{Slug: "cleaning-supplies", Depth: 1, Nature: NatureOperating, NameFA: "شوینده و بهداشتی", NameEN: "Cleaning Supplies", StandardCode: "cleaning_supplies", Toggles: itemLinesOnlyToggles, SortOrder: 47},
		{Slug: "consumables", Depth: 1, Nature: NatureOperating, NameFA: "لوازم مصرفی", NameEN: "Consumables", StandardCode: "consumables", Toggles: itemLinesOnlyToggles, SortOrder: 48},
		{Slug: "research-development", Depth: 1, Nature: NatureOperating, NameFA: "تحقیق و توسعه", NameEN: "Research & Development", StandardCode: "rd", Toggles: itemLinesOnlyToggles, SortOrder: 49},
		{Slug: "marketing", Depth: 1, Nature: NatureOperating, NameFA: "بازاریابی", NameEN: "Marketing", StandardCode: "marketing", Toggles: itemLinesOnlyToggles, SortOrder: 50},
		{Slug: "bank-platform-fees", Depth: 1, Nature: NatureOperating, NameFA: "کارمزد بانک و پلتفرم", NameEN: "Bank & Platform Fees", StandardCode: "bank_platform_fees", Toggles: minimalToggles, SortOrder: 51},
		{Slug: "services", Depth: 1, Nature: NatureOperating, NameFA: "خدمات", NameEN: "Services", StandardCode: "services", Toggles: itemLinesOnlyToggles, SortOrder: 52},
		{Slug: "property-insurance", Depth: 1, Nature: NatureOperating, NameFA: "بیمه اموال", NameEN: "Property Insurance", StandardCode: "property_insurance", Toggles: minimalToggles, SortOrder: 53},
		{Slug: "other", Depth: 1, Nature: NatureOperating, NameFA: "سایر", NameEN: "Other", StandardCode: "other", Toggles: minimalToggles, SortOrder: 54},

		// 5. other_income
		{Slug: "other-income", Depth: 1, Nature: NatureOtherIncome, NameFA: "سایر درآمدها", NameEN: "Other Income", StandardCode: "other_income", Toggles: minimalToggles, SortOrder: 60},

		// 6. tax
		{Slug: "income-tax", Depth: 1, Nature: NatureTax, NameFA: "مالیات بر درآمد", NameEN: "Income Tax", StandardCode: "income_tax", Toggles: periodOnlyToggles, SortOrder: 70},
		{Slug: "municipal-levies", Depth: 1, Nature: NatureTax, NameFA: "عوارض شهرداری", NameEN: "Municipal Levies", StandardCode: "municipal_levies", Toggles: periodOnlyToggles, SortOrder: 71},

		// 7. assets
		{Slug: "equipment", Depth: 1, Nature: NatureAssets, NameFA: "تجهیزات", NameEN: "Equipment", StandardCode: "equipment", Toggles: itemLinesOnlyToggles, SortOrder: 80},
		{Slug: "renovation-interior", Depth: 1, Nature: NatureAssets, NameFA: "بازسازی و طراحی داخلی", NameEN: "Renovation & Interior Design", StandardCode: "renovation_interior", Toggles: itemLinesOnlyToggles, SortOrder: 81},

		// 8. owner (person required)
		{Slug: "owner-withdrawal", Depth: 1, Nature: NatureOwner, NameFA: "برداشت مدیر", NameEN: "Owner Withdrawal", StandardCode: "owner_withdrawal", Toggles: ownerToggles, SortOrder: 90},
		{Slug: "owner-contribution", Depth: 1, Nature: NatureOwner, NameFA: "آورده شرکا", NameEN: "Owner Contribution", StandardCode: "owner_contribution", Toggles: ownerToggles, SortOrder: 91},

		// 9. financing
		{Slug: "deposit-lease", Depth: 1, Nature: NatureFinancing, NameFA: "رهن و ودیعه", NameEN: "Security Deposit", StandardCode: "deposit_lease", Toggles: periodOnlyToggles, SortOrder: 100},
		{Slug: "loan", Depth: 1, Nature: NatureFinancing, NameFA: "وام", NameEN: "Loan", StandardCode: "loan", Toggles: periodOnlyToggles, SortOrder: 101},
		{Slug: "staff-advance", Depth: 1, Nature: NatureFinancing, NameFA: "مساعده پرسنل", NameEN: "Staff Advance", StandardCode: "staff_advance", Toggles: staffAdvanceToggles, SortOrder: 102},

		// 10. held_for_others
		{Slug: "tips", Depth: 1, Nature: NatureHeldForOthers, NameFA: "انعام", NameEN: "Tips", StandardCode: "tips", Toggles: tipsToggles, SortOrder: 110},
	}
}

// EnsureRestaurantTemplateTx seeds the restaurant category template inside tx
// when orgID has no finance categories yet. Provisioning calls this for new
// organizations so existing tenants and repeated provisioning events never
// duplicate or collide with existing categories.
func EnsureRestaurantTemplateTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID) error {
	if orgID == uuid.Nil {
		return errors.New("organization id is required")
	}
	queries := sqlcgen.New(tx)
	hasCategories, err := queries.OrgHasExpenseCategories(ctx, orgID)
	if err != nil {
		return fmt.Errorf("check existing finance categories: %w", err)
	}
	if hasCategories {
		return nil
	}
	idsBySlug := make(map[string]uuid.UUID, 40)
	for _, item := range RestaurantTemplate() {
		id := uuid.New()
		idsBySlug[item.Slug] = id
		var parentID uuid.NullUUID
		if item.ParentSlug != "" {
			pid, ok := idsBySlug[item.ParentSlug]
			if !ok {
				return fmt.Errorf("template category %q references missing parent %q", item.Slug, item.ParentSlug)
			}
			parentID = uuid.NullUUID{UUID: pid, Valid: true}
		}
		var stdCode sql.NullString
		if item.StandardCode != "" {
			stdCode = sql.NullString{String: item.StandardCode, Valid: true}
		}
		togglesJSON, err := json.Marshal(item.Toggles)
		if err != nil {
			return fmt.Errorf("marshal toggles for %q: %w", item.Slug, err)
		}
		if _, err := queries.InsertExpenseCategory(ctx, sqlcgen.InsertExpenseCategoryParams{
			ID:                   id,
			OrgID:                orgID,
			ParentID:             parentID,
			Depth:                int16(item.Depth),
			Nature:               string(item.Nature),
			Slug:                 item.Slug,
			NameFa:               item.NameFA,
			NameEn:               item.NameEN,
			StandardCategoryCode: stdCode,
			FieldToggles:         togglesJSON,
			SortOrder:            int32(item.SortOrder),
		}); err != nil {
			return fmt.Errorf("insert template category %q: %w", item.Slug, err)
		}
	}
	return nil
}

func (h Handler) categories(c fiber.Ctx) error {
	includeInactive := c.Query("include_inactive") == "true"
	if includeInactive {
		if allowed, err := identity.ContextHasPermission(c.Context(), identity.PermFinanceCategoriesManage); err != nil || !allowed {
			return identity.ContextForbiddenError(c.Context(), identity.PermFinanceCategoriesManage)
		}
	}
	list, err := h.Store.Categories(c.Context(), includeInactive)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list expense categories")
	}
	return c.JSON(list)
}

func (h Handler) getCategory(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid category id")
	}
	cat, err := h.Store.Category(c.Context(), id)
	if err != nil {
		return mapCategoryStoreError(err, "unable to load expense category")
	}
	return c.JSON(cat)
}

type createCategoryRequest struct {
	NameFA               string                 `json:"name_fa"`
	NameEN               string                 `json:"name_en"`
	Nature               *string                `json:"nature,omitempty"`
	ParentID             *string                `json:"parent_id,omitempty"`
	StandardCategoryCode *string                `json:"standard_category_code,omitempty"`
	FieldToggles         *CoreFieldTogglesPatch `json:"field_toggles,omitempty"`
	SortOrder            *int                   `json:"sort_order,omitempty"`
}

func (h Handler) createCategory(c fiber.Ctx) error {
	var req createCategoryRequest
	if err := c.Bind().JSON(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid request body")
	}
	req.NameFA = strings.TrimSpace(req.NameFA)
	req.NameEN = strings.TrimSpace(req.NameEN)
	if req.NameFA == "" || req.NameEN == "" {
		return apierr.New(fiber.StatusBadRequest, apierr.NameRequired, "name_fa and name_en are required")
	}
	if len([]rune(req.NameFA)) > 100 || len([]rune(req.NameEN)) > 100 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidName, "names must not exceed 100 characters")
	}
	slug := slugify(req.NameEN)
	if slug == "" {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidName, "name_en must contain at least one alphanumeric character")
	}

	var nature *CategoryNature
	if req.Nature != nil {
		trimmed := CategoryNature(strings.ToLower(strings.TrimSpace(*req.Nature)))
		if !ValidNature(trimmed) {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryInvalidNature, "nature must be one of the 10 valid finance natures")
		}
		nature = &trimmed
	}

	var parentID *uuid.UUID
	if req.ParentID != nil {
		trimmed := strings.TrimSpace(*req.ParentID)
		if trimmed != "" {
			parsed, err := uuid.Parse(trimmed)
			if err != nil {
				return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryInvalidParent, "parent_id must be a valid UUID")
			}
			parentID = &parsed
		}
	}

	var standardCode *string
	if req.StandardCategoryCode != nil {
		trimmed := strings.ToLower(strings.TrimSpace(*req.StandardCategoryCode))
		if trimmed != "" {
			standardCode = &trimmed
		}
	}

	var toggles *CoreFieldToggles
	if req.FieldToggles != nil {
		merged, err := DefaultCoreFieldToggles().Merge(*req.FieldToggles)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryInvalidFieldToggles, err.Error())
		}
		toggles = &merged
	}

	sortOrder := 0
	if req.SortOrder != nil {
		if *req.SortOrder < 0 {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "sort_order must be non-negative")
		}
		sortOrder = *req.SortOrder
	}

	cat, err := h.Store.InsertExpenseCategory(c.Context(), ExpenseCategoryInsert{
		ID:                   uuid.New().String(),
		ParentID:             parentID,
		Nature:               nature,
		Slug:                 slug,
		NameFA:               req.NameFA,
		NameEN:               req.NameEN,
		StandardCategoryCode: standardCode,
		FieldToggles:         toggles,
		SortOrder:            sortOrder,
		Actor:                identity.Subject(c),
	})
	if err != nil {
		return mapCategoryStoreError(err, "unable to create expense category")
	}
	return c.Status(fiber.StatusCreated).JSON(cat)
}

type updateCategoryRequest struct {
	NameFA               *string                `json:"name_fa,omitempty"`
	NameEN               *string                `json:"name_en,omitempty"`
	Nature               *string                `json:"nature,omitempty"`
	ParentID             json.RawMessage        `json:"parent_id,omitempty"`
	StandardCategoryCode json.RawMessage        `json:"standard_category_code,omitempty"`
	FieldToggles         *CoreFieldTogglesPatch `json:"field_toggles,omitempty"`
	SortOrder            *int                   `json:"sort_order,omitempty"`
	IsActive             *bool                  `json:"is_active,omitempty"`
}

func (h Handler) updateCategory(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid category id")
	}
	var req updateCategoryRequest
	if err := c.Bind().JSON(&req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid request body")
	}
	update := ExpenseCategoryUpdate{ID: id, Actor: identity.Subject(c)}
	if req.NameFA != nil {
		v := strings.TrimSpace(*req.NameFA)
		if v == "" {
			return apierr.New(fiber.StatusBadRequest, apierr.NameRequired, "name_fa must not be empty")
		}
		if len([]rune(v)) > 100 {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidName, "names must not exceed 100 characters")
		}
		update.NameFA = &v
	}
	if req.NameEN != nil {
		v := strings.TrimSpace(*req.NameEN)
		if v == "" {
			return apierr.New(fiber.StatusBadRequest, apierr.NameRequired, "name_en must not be empty")
		}
		if len([]rune(v)) > 100 {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidName, "names must not exceed 100 characters")
		}
		update.NameEN = &v
	}
	if req.Nature != nil {
		v := CategoryNature(strings.ToLower(strings.TrimSpace(*req.Nature)))
		if !ValidNature(v) {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryInvalidNature, "nature must be one of the 10 valid finance natures")
		}
		update.Nature = &v
	}
	if len(req.ParentID) > 0 {
		update.SetParentID = true
		raw, err := optionalJSONString(req.ParentID)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryInvalidParent, "parent_id must be a UUID or null")
		}
		if raw != "" {
			parsed, err := uuid.Parse(raw)
			if err != nil {
				return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryInvalidParent, "parent_id must be a UUID or null")
			}
			update.ParentID = &parsed
		}
	}
	if len(req.StandardCategoryCode) > 0 {
		update.SetStandardCode = true
		raw, err := optionalJSONString(req.StandardCategoryCode)
		if err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryInvalidStandardCode, "standard_category_code must be a string or null")
		}
		if trimmed := strings.ToLower(strings.TrimSpace(raw)); trimmed != "" {
			update.StandardCategoryCode = &trimmed
		}
	}
	if req.FieldToggles != nil {
		if _, err := DefaultCoreFieldToggles().Merge(*req.FieldToggles); err != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryInvalidFieldToggles, err.Error())
		}
		update.FieldToggles = req.FieldToggles
	}
	if req.SortOrder != nil {
		if *req.SortOrder < 0 {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "sort_order must be non-negative")
		}
		update.SortOrder = req.SortOrder
	}
	if req.IsActive != nil {
		update.SetActive = true
		update.Active = *req.IsActive
	}
	cat, err := h.Store.UpdateExpenseCategory(c.Context(), update)
	if err != nil {
		return mapCategoryStoreError(err, "unable to update expense category")
	}
	return c.JSON(cat)
}

func mapCategoryStoreError(err error, fallback string) error {
	switch {
	case errors.Is(err, ErrExpenseCategoryNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.ExpenseCategoryNotFound, "expense category not found")
	case errors.Is(err, ErrExpenseCategoryConflict):
		return apierr.New(fiber.StatusConflict, apierr.ExpenseCategoryExists, "a category with this name already exists")
	case errors.Is(err, ErrExpenseCategoryNatureLocked):
		return apierr.New(fiber.StatusConflict, apierr.ExpenseCategoryNatureLocked, err.Error())
	case errors.Is(err, ErrExpenseCategoryInvalidNature):
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryInvalidNature, err.Error())
	case errors.Is(err, ErrExpenseCategoryInvalidParent):
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryInvalidParent, err.Error())
	case errors.Is(err, ErrExpenseCategoryMaxDepth):
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryMaxDepth, err.Error())
	case errors.Is(err, ErrExpenseCategoryInvalidStandardCode):
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryInvalidStandardCode, err.Error())
	case errors.Is(err, ErrExpenseCategoryInvalidFieldToggles):
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCategoryInvalidFieldToggles, err.Error())
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, fallback)
	}
}

var nonAlphanumericRe = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonAlphanumericRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > 50 {
		s = s[:50]
	}
	return s
}

func coreFieldToggleError(err error) error {
	var toggleErr *CoreFieldValidationError
	if errors.As(err, &toggleErr) {
		if toggleErr.Rule == FieldRequired {
			return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCoreFieldRequired, toggleErr.Error())
		}
		return apierr.New(fiber.StatusBadRequest, apierr.ExpenseCoreFieldHidden, toggleErr.Error())
	}
	return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, err.Error())
}
