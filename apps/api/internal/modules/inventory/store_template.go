package inventory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

type templateCategory struct {
	Slug       string
	NameFA     string
	NameEN     string
	Icon       string
	ParentSlug string
	SortOrder  int
}

// RestaurantTemplate returns the default 2-level inventory category tree
// matching 00005_inventory_categories.sql (2 root categories + 18 children).
func RestaurantTemplate() []templateCategory {
	return []templateCategory{
		{Slug: "food", NameFA: "خوراکی", NameEN: "Food", Icon: "food", SortOrder: 0},
		{Slug: "non_food", NameFA: "غیرخوراکی", NameEN: "Non-food", Icon: "category", SortOrder: 1},

		{Slug: "protein", NameFA: "پروتئین", NameEN: "Protein", Icon: "meat", ParentSlug: "food", SortOrder: 1},
		{Slug: "seafood", NameFA: "غذای دریایی", NameEN: "Seafood", Icon: "fish", ParentSlug: "food", SortOrder: 2},
		{Slug: "dairy_eggs", NameFA: "لبنیات و تخم‌مرغ", NameEN: "Dairy & Eggs", Icon: "egg", ParentSlug: "food", SortOrder: 3},
		{Slug: "produce", NameFA: "میوه و سبزی", NameEN: "Produce", Icon: "apple", ParentSlug: "food", SortOrder: 4},
		{Slug: "bakery", NameFA: "نانوایی", NameEN: "Bakery", Icon: "bread", ParentSlug: "food", SortOrder: 5},
		{Slug: "dry_goods", NameFA: "کالای خشک", NameEN: "Dry Goods", Icon: "package", ParentSlug: "food", SortOrder: 6},
		{Slug: "oils_fats", NameFA: "روغن و چربی", NameEN: "Oils & Fats", Icon: "droplet", ParentSlug: "food", SortOrder: 7},
		{Slug: "sauces_condiments", NameFA: "سس و چاشنی", NameEN: "Sauces & Condiments", Icon: "bottle", ParentSlug: "food", SortOrder: 8},
		{Slug: "spices", NameFA: "ادویه", NameEN: "Spices", Icon: "sparkles", ParentSlug: "food", SortOrder: 9},
		{Slug: "beverages", NameFA: "نوشیدنی", NameEN: "Beverages", Icon: "cup", ParentSlug: "food", SortOrder: 10},

		{Slug: "disposables", NameFA: "یک‌بارمصرف", NameEN: "Disposables", Icon: "package", ParentSlug: "non_food", SortOrder: 1},
		{Slug: "packaging", NameFA: "بسته‌بندی", NameEN: "Packaging", Icon: "box", ParentSlug: "non_food", SortOrder: 2},
		{Slug: "cleaning_chemicals", NameFA: "مواد شوینده", NameEN: "Cleaning Chemicals", Icon: "spray", ParentSlug: "non_food", SortOrder: 3},
		{Slug: "smallwares", NameFA: "ابزار کوچک", NameEN: "Smallwares", Icon: "utensils", ParentSlug: "non_food", SortOrder: 4},
		{Slug: "equipment", NameFA: "تجهیزات", NameEN: "Equipment", Icon: "wrench", ParentSlug: "non_food", SortOrder: 5},
		{Slug: "uniforms", NameFA: "لباس کار", NameEN: "Uniforms", Icon: "shirt", ParentSlug: "non_food", SortOrder: 6},
		{Slug: "office", NameFA: "اداری", NameEN: "Office", Icon: "briefcase", ParentSlug: "non_food", SortOrder: 7},
		{Slug: "other", NameFA: "سایر", NameEN: "Other", Icon: "ellipsis", ParentSlug: "non_food", SortOrder: 8},
	}
}

// EnsureRestaurantTemplateTx seeds the default restaurant inventory category
// tree inside tx when orgID has no inventory categories yet. Provisioning calls
// this for new organizations so repeated events never duplicate or collide.
func EnsureRestaurantTemplateTx(ctx context.Context, tx *sql.Tx, orgID uuid.UUID) error {
	if orgID == uuid.Nil {
		return errors.New("organization id is required")
	}
	var hasCategories bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM inventory.categories WHERE org_id = $1)`, orgID).Scan(&hasCategories); err != nil {
		return fmt.Errorf("check existing inventory categories: %w", err)
	}
	if hasCategories {
		return nil
	}
	idsBySlug := make(map[string]uuid.UUID, 24)
	pathsBySlug := make(map[string]string, 24)
	for _, item := range RestaurantTemplate() {
		id := uuid.New()
		label := treeLabel(item.Slug, "c_")
		path := label
		depth := 0
		var parentID any
		if item.ParentSlug != "" {
			pid, ok := idsBySlug[item.ParentSlug]
			if !ok {
				return fmt.Errorf("template inventory category %q references missing parent %q", item.Slug, item.ParentSlug)
			}
			parentID = pid
			path = pathsBySlug[item.ParentSlug] + "." + label
			depth = 1
		}
		idsBySlug[item.Slug] = id
		pathsBySlug[item.Slug] = path
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO inventory.categories (id, parent_id, slug, name_fa, name_en, icon, sort_order, path, depth, is_active, org_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, text2ltree($8), $9, TRUE, $10)`,
			id, parentID, item.Slug, item.NameFA, item.NameEN, item.Icon, item.SortOrder, path, depth, orgID,
		); err != nil {
			return fmt.Errorf("insert template inventory category %q: %w", item.Slug, err)
		}
	}
	return nil
}
