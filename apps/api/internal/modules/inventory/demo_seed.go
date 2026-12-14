package inventory

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
)

// demoNamespace keeps demo IDs stable, so running the seed again finds the rows
// it wrote earlier instead of adding copies.
var demoNamespace = uuid.MustParse("3b1f6c52-8a4e-4d7b-9e21-5c0a7f9d2e64")

// demoBatchLimit matches the movement API, which accepts at most 100 entries in
// one batch.
const demoBatchLimit = 100

// demoLocation lists storage the seed adds to the four locations migration 00001
// creates (REST-MAIN, COLD-ROOM, FREEZER-1 and FRZ-1-SHELF-B). A parent code must
// appear before its children. An empty capability accepts any storage requirement.
type demoLocation struct {
	code, parent, nameFA, nameEN, typ, capability string
}

var demoLocations = []demoLocation{
	{"REST-MAIN", "", "رستوران مرکزی", "Main Restaurant", "STORE", ""},
	{"COLD-ROOM", "REST-MAIN", "سردخانه مرکزی", "Central Cold Room", "STORAGE", "fridge"},
	{"FREEZER-1", "COLD-ROOM", "فریزر ۱", "Freezer #1", "STORAGE", "icebox"},
	{"FRZ-1-SHELF-B", "FREEZER-1", "طبقه دوم فریزر ۱", "Freezer 1 Second Shelf", "STORAGE", "icebox"},
	{"WH-CENTRAL", "", "انبار مرکزی", "Central Warehouse", "STORE", ""},
	{"WH-CHILL", "WH-CENTRAL", "سردخانه انبار مرکزی", "Central Warehouse Chiller", "STORAGE", "fridge"},
	{"WH-FRZ", "WH-CENTRAL", "فریزر انبار مرکزی", "Central Warehouse Freezer", "STORAGE", "icebox"},
	{"WH-DRY", "WH-CENTRAL", "انبار خشک مرکزی", "Central Dry Store", "STORAGE", "ambient"},
	{"BRANCH-2", "", "شعبه ۲", "Salman Branch", "STORE", ""},
	{"BR2-CHILL", "BRANCH-2", "سردخانه شعبه ۲", "Salman Branch Chiller", "STORAGE", "fridge"},
	{"BR2-DRY", "BRANCH-2", "انبار خشک شعبه ۲", "Salman Branch Dry Store", "STORAGE", "ambient"},
	{"DRY-STORE", "REST-MAIN", "انبار خشک رستوران", "Restaurant Dry Store", "STORAGE", "ambient"},
	{"BEV-STORE", "REST-MAIN", "انبار نوشیدنی", "Beverage Store", "STORAGE", "ambient"},
	{"PKG-STORE", "REST-MAIN", "انبار بسته‌بندی و ملزومات", "Packaging & Supplies Store", "STORAGE", "ambient"},
	{"CHEM-STORE", "REST-MAIN", "انبار مواد شوینده", "Cleaning Chemicals Store", "STORAGE", "ambient"},
	{"LINE-FRY", "REST-MAIN", "یخچال خط سرخ‌کن", "Fryer Line Fridge", "STORAGE", "fridge"},
}

type demoReason struct {
	slug, typ, nameFA, nameEN string
	isOther                   bool
}

// demoWasteReasons are the codes the movement API accepts for waste. The seeded
// waste rows rotate through them.
var demoWasteReasons = []string{"spoiled", "damaged", "prep_error", "other"}

var demoReasons = []demoReason{
	{"spoiled", "waste", "فاسد شده", "Spoiled", false},
	{"damaged", "waste", "آسیب دیده", "Damaged", false},
	{"prep_error", "waste", "خطای آماده‌سازی", "Prep error", false},
	{"other", "waste", "سایر", "Other", true},
	{"staff_meal", "consume", "وعده غذایی کارکنان", "Staff meal", false},
	{"menu_testing", "consume", "تست منوی جدید", "Menu testing", false},
	{"customer_sampling", "consume", "نمونه مشتری", "Customer sampling", false},
}

var (
	demoStockClerk = demoOperator{"seed:u3", "مهدی کریمی"}
	demoManager    = demoOperator{"seed:u1", "سارا احمدی"}
	demoLineCook   = demoOperator{"seed:u2", "علی رضایی"}
	demoPrepCook   = demoOperator{"seed:u4", "ندا حسینی"}
)

type demoOperator struct{ id, name string }

// demoMovement is one ledger row. quantity is signed as stored in stock_movements.
type demoMovement struct {
	kind, sku, location, notes, reason string
	quantity                           float64
}

type demoBatch struct {
	key      string
	action   string
	operator demoOperator
	at       time.Time
	entries  []demoMovement
}

type demoPar struct {
	sku, location     string
	min, warn, target float64
}

// seedDemoCatalog writes the demo catalog, locations, reasons, thresholds and a
// stock history of about two weeks. It runs in one transaction. Every row has a
// stable ID, so running it again adds nothing.
func seedDemoCatalog(ctx context.Context, db *sql.DB, today time.Time) error {
	return seedDemoCatalogWithSites(ctx, db, nil, today)
}

func seedDemoCatalogWithSites(ctx context.Context, db *sql.DB, sites SiteReader, today time.Time) error {
	org := orgID(ctx)
	var siteList []SiteRef
	if sites != nil {
		var err error
		siteList, err = sites.ListStructureSites(ctx)
		if err != nil {
			return fmt.Errorf("list organization sites: %w", err)
		}
	}
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	locations, err := seedDemoLocations(ctx, tx, org, siteList)
	if err != nil {
		return err
	}
	items, err := seedDemoItems(ctx, tx, org)
	if err != nil {
		return err
	}
	if err := seedDemoReasons(ctx, tx, org); err != nil {
		return err
	}
	if err := seedDemoPars(ctx, tx, org, items, locations); err != nil {
		return err
	}
	if err := seedDemoMovements(ctx, tx, org, items, locations, buildDemoPlan(today)); err != nil {
		return err
	}
	return tx.Commit()
}

func resolveDemoSiteIDs(ctx context.Context, tx *sql.Tx, org uuid.UUID, siteList []SiteRef) (qarenSiteID, salmanSiteID uuid.UUID, err error) {
	for _, site := range siteList {
		switch site.Name {
		case "قارن":
			qarenSiteID = site.ID
		case "سلمان":
			salmanSiteID = site.ID
		default:
			if qarenSiteID == uuid.Nil && site.Active {
				qarenSiteID = site.ID
			}
		}
	}
	if qarenSiteID == uuid.Nil && len(siteList) > 0 {
		qarenSiteID = siteList[0].ID
	}
	if qarenSiteID == uuid.Nil {
		// Standalone callers that invoke seedDemoCatalog without SiteReader still
		// inherit an existing location's site when locations already exist.
		var existing uuid.UUID
		scanErr := tx.QueryRowContext(ctx, `SELECT site_id FROM inventory.locations WHERE org_id=$1 ORDER BY created_at ASC, id ASC LIMIT 1`, org).Scan(&existing)
		if scanErr != nil {
			return uuid.Nil, uuid.Nil, fmt.Errorf("resolve default site for demo locations: %w", scanErr)
		}
		qarenSiteID = existing
	}
	if salmanSiteID == uuid.Nil {
		salmanSiteID = qarenSiteID
	}
	return qarenSiteID, salmanSiteID, nil
}

func demoSiteForCode(code string, qarenSiteID, salmanSiteID uuid.UUID) uuid.UUID {
	if code == "BRANCH-2" || strings.HasPrefix(code, "BR2-") {
		return salmanSiteID
	}
	return qarenSiteID
}

func seedDemoLocations(ctx context.Context, tx *sql.Tx, org uuid.UUID, siteList []SiteRef) (map[string]demoLocationRef, error) {
	qarenSiteID, salmanSiteID, err := resolveDemoSiteIDs(ctx, tx, org, siteList)
	if err != nil {
		return nil, err
	}
	refs := map[string]demoLocationRef{}
	rows, err := tx.QueryContext(ctx, `SELECT code, id, path::text FROM inventory.locations WHERE org_id=$1`, org)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var code string
		var ref demoLocationRef
		if err := rows.Scan(&code, &ref.id, &ref.path); err != nil {
			_ = rows.Close()
			return nil, err
		}
		refs[code] = ref
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, loc := range demoLocations {
		siteID := demoSiteForCode(loc.code, qarenSiteID, salmanSiteID)
		if existing, ok := refs[loc.code]; ok {
			if _, err := tx.ExecContext(ctx, `UPDATE inventory.locations
				SET site_id = $3, name_fa = $4, name_en = $5, type = $6, storage_capability = $7, updated_at = now()
				WHERE id = $1 AND org_id = $2
				  AND (site_id IS DISTINCT FROM $3 OR name_fa IS DISTINCT FROM $4
					OR name_en IS DISTINCT FROM $5 OR type IS DISTINCT FROM $6
					OR storage_capability IS DISTINCT FROM $7)`,
				existing.id, org, siteID, loc.nameFA, loc.nameEN, loc.typ, nullString(loc.capability)); err != nil {
				return nil, fmt.Errorf("update location %s: %w", loc.code, err)
			}
			continue
		}
		ref := demoLocationRef{id: demoOrgID(org, "location", loc.code), path: strings.ToLower(strings.ReplaceAll(loc.code, "-", "_"))}
		var parentID *uuid.UUID
		if loc.parent != "" {
			parent, ok := refs[loc.parent]
			if !ok {
				return nil, fmt.Errorf("location %s: unknown parent %s", loc.code, loc.parent)
			}
			parentID = &parent.id
			ref.path = parent.path + "." + ref.path
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO inventory.locations (id,site_id,parent_id,code,name_fa,name_en,type,path,is_active,is_facility,storage_capability,org_id)
			VALUES ($1,$2,$3,$4,$5,$6,$7,text2ltree($8),TRUE,$9,$10,$11)
			ON CONFLICT (org_id, code) DO UPDATE SET
				name_fa = EXCLUDED.name_fa,
				name_en = EXCLUDED.name_en,
				type = EXCLUDED.type,
				storage_capability = EXCLUDED.storage_capability`,
			ref.id, siteID, parentID, loc.code, loc.nameFA, loc.nameEN, loc.typ, ref.path, parentID == nil, nullString(loc.capability), org); err != nil {
			return nil, fmt.Errorf("location %s: %w", loc.code, err)
		}
		refs[loc.code] = ref
	}
	return refs, nil
}

type demoLocationRef struct {
	id   uuid.UUID
	path string
}

func seedDemoItems(ctx context.Context, tx *sql.Tx, org uuid.UUID) (map[string]uuid.UUID, error) {
	categories, err := demoUUIDs(ctx, tx, `SELECT slug, id FROM inventory.categories WHERE org_id=$1`, org)
	if err != nil {
		return nil, err
	}
	// The first seed put its five items in these categories. Move them to the
	// current categories; every other existing row keeps its category.
	legacy := []string{categories["raw-ingredients"].String(), categories["sauces"].String()}
	for _, item := range demoCatalog {
		categoryID, ok := categories[item.category]
		if !ok {
			return nil, fmt.Errorf("item %s: unknown category %s", item.sku, item.category)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO inventory.items (id,category_id,sku,name_fa,name_en,unit,min_threshold,warn_threshold,target_stock,storage_requirement,color,image_slug,org_id)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
			ON CONFLICT (org_id, sku) DO UPDATE SET
				category_id = CASE WHEN inventory.items.category_id = ANY($14::uuid[]) THEN EXCLUDED.category_id ELSE inventory.items.category_id END,
				name_fa = EXCLUDED.name_fa,
				name_en = EXCLUDED.name_en
			WHERE (inventory.items.category_id = ANY($14::uuid[])
				AND inventory.items.category_id IS DISTINCT FROM EXCLUDED.category_id)
				OR inventory.items.name_fa IS DISTINCT FROM EXCLUDED.name_fa
				OR inventory.items.name_en IS DISTINCT FROM EXCLUDED.name_en`,
			demoOrgID(org, "item", item.sku), categoryID, item.sku, item.nameFA, item.englishName(), item.unit,
			item.min, item.warn, item.target, item.storage, demoColors[item.category], nullString(item.logo), org, legacy); err != nil {
			return nil, fmt.Errorf("item %s: %w", item.sku, err)
		}
		// Rows from an earlier seed run have no logo yet; fill only those.
		if _, err := tx.ExecContext(ctx, `UPDATE inventory.items SET image_slug = $2 WHERE sku = $1 AND org_id = $3 AND image_slug IS NULL`, item.sku, item.logo, org); err != nil {
			return nil, fmt.Errorf("item %s logo: %w", item.sku, err)
		}
	}
	return demoUUIDs(ctx, tx, `SELECT sku, id FROM inventory.items WHERE org_id=$1`, org)
}

func seedDemoReasons(ctx context.Context, tx *sql.Tx, org uuid.UUID) error {
	for _, reason := range demoReasons {
		if _, err := tx.ExecContext(ctx, `INSERT INTO inventory.reasons (id,slug,name_fa,name_en,type,is_other,is_active,created_at,org_id)
			VALUES ($1,$2,$3,$4,$5,$6,TRUE,now(),$7)
			ON CONFLICT (org_id, slug) DO UPDATE SET name_en = EXCLUDED.name_en
			WHERE inventory.reasons.org_id = EXCLUDED.org_id AND inventory.reasons.name_en = inventory.reasons.name_fa`,
			demoOrgID(org, "reason", reason.slug), reason.slug, reason.nameFA, reason.nameEN, reason.typ, reason.isOther, org); err != nil {
			return fmt.Errorf("reason %s: %w", reason.slug, err)
		}
	}
	return nil
}

func seedDemoPars(ctx context.Context, tx *sql.Tx, org uuid.UUID, items map[string]uuid.UUID, locations map[string]demoLocationRef) error {
	for _, item := range demoCatalog {
		for _, par := range demoPlanPars(item) {
			if _, err := tx.ExecContext(ctx, `INSERT INTO inventory.item_location_settings (id,item_id,location_id,min_threshold,warn_threshold,target_stock,org_id)
				VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (org_id, item_id, location_id) DO NOTHING`,
				demoOrgID(org, "par", par.sku, par.location), items[par.sku], locations[par.location].id, par.min, par.warn, par.target, org); err != nil {
				return fmt.Errorf("par %s at %s: %w", par.sku, par.location, err)
			}
		}
	}
	return nil
}

func seedDemoMovements(ctx context.Context, tx *sql.Tx, org uuid.UUID, items map[string]uuid.UUID, locations map[string]demoLocationRef, batches []demoBatch) error {
	for _, batch := range batches {
		batchID := demoOrgID(org, "batch", batch.key)
		digest := sha256.Sum256([]byte(batch.key))
		res, err := tx.ExecContext(ctx, `INSERT INTO inventory.inventory_movement_batches (id,request_id,request_hash,action,operator_id,created_at,org_id)
			VALUES ($1,$1,$2,$3,$4,$5,$6) ON CONFLICT (id) DO NOTHING`,
			batchID, hex.EncodeToString(digest[:]), batch.action, batch.operator.id, batch.at, org)
		if err != nil {
			return fmt.Errorf("batch %s: %w", batch.key, err)
		}
		inserted, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if inserted == 0 {
			continue
		}
		for i, m := range batch.entries {
			itemID, ok := items[m.sku]
			if !ok {
				return fmt.Errorf("movement %d: unknown item %s", i, m.sku)
			}
			location, ok := locations[m.location]
			if !ok {
				return fmt.Errorf("movement %d: unknown location %s", i, m.location)
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO inventory.stock_movements (id,item_id,location_id,movement_type,quantity,reference_id,batch_id,operator_id,operator_name,notes,reason_code,created_at,org_id)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT (id) DO NOTHING`,
				demoOrgID(org, "movement", batch.key, strconv.Itoa(i)), itemID, location.id, m.kind, m.quantity, batchID.String(), batchID,
				batch.operator.id, batch.operator.name, nullString(m.notes), nullString(m.reason), batch.at, org); err != nil {
				return fmt.Errorf("movement %s: %w", batch.key, err)
			}
		}
	}
	return nil
}

// demoUUIDs reads a two-column query into a map from its text key to its UUID.
func demoUUIDs(ctx context.Context, tx *sql.Tx, query string, args ...any) (map[string]uuid.UUID, error) {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string]uuid.UUID{}
	for rows.Next() {
		var key string
		var id uuid.UUID
		if err := rows.Scan(&key, &id); err != nil {
			return nil, err
		}
		out[key] = id
	}
	return out, rows.Err()
}

// buildDemoPlan returns the stock history that leads from an empty database to
// the demo state. Each day runs in order: receiving at the warehouse, transfers
// to the restaurant, branch transfers, daily kitchen use, waste and counts. The
// stock simulation never lets a balance go below zero.
func buildDemoPlan(today time.Time) []demoBatch {
	p := &demoPlanner{today: today, stock: demoStock{}}
	for offset := -12; offset <= -1; offset++ {
		p.receive(offset)
		p.transfer(offset)
		p.branchTransfer(offset)
		p.consume(offset)
		p.waste(offset)
		p.adjust(offset)
	}
	return p.batches
}

type demoPlanner struct {
	today   time.Time
	stock   demoStock
	batches []demoBatch
}

func (p *demoPlanner) at(offset, hour int) time.Time {
	return time.Date(p.today.Year(), p.today.Month(), p.today.Day()+offset, hour, 0, 0, 0, time.UTC)
}

// dayOffset is the number of calendar days from the plan's day to at. Batch keys
// use it instead of the timestamp, so a later run of the seed resolves to the
// same batches and adds nothing.
func (p *demoPlanner) dayOffset(at time.Time) int {
	planDay := time.Date(p.today.Year(), p.today.Month(), p.today.Day(), 0, 0, 0, 0, time.UTC)
	day := time.Date(at.Year(), at.Month(), at.Day(), 0, 0, 0, 0, time.UTC)
	return int(day.Sub(planDay) / (24 * time.Hour))
}

// add splits entries into batches of at most demoBatchLimit rows.
func (p *demoPlanner) add(action string, operator demoOperator, at time.Time, label string, entries []demoMovement) {
	for chunk := 0; chunk*demoBatchLimit < len(entries); chunk++ {
		end := min((chunk+1)*demoBatchLimit, len(entries))
		p.batches = append(p.batches, demoBatch{
			key:      fmt.Sprintf("%s|%+d|%02d|%s|%d", action, p.dayOffset(at), at.Hour(), label, chunk),
			action:   action,
			operator: operator,
			at:       at,
			entries:  entries[chunk*demoBatchLimit : end],
		})
	}
}

func (p *demoPlanner) receive(offset int) {
	lines := map[string][]demoMovement{}
	for _, item := range demoCatalog {
		if item.receiveOffset() != offset {
			continue
		}
		location := item.warehouse()
		qty := item.quantity(item.target * item.receiveMultiple())
		p.stock.put(item.sku, location, qty)
		lines[location] = append(lines[location], demoMovement{kind: models.MovementInbound, sku: item.sku, location: location, quantity: qty, notes: "تحویل تامین‌کننده"})
	}
	for _, location := range []string{"WH-DRY", "WH-CHILL", "WH-FRZ"} {
		p.add(models.InventoryActionReceive, demoStockClerk, p.at(offset, 5), "receive-"+location, lines[location])
	}
}

func (p *demoPlanner) transfer(offset int) {
	var entries []demoMovement
	for i, item := range demoCatalog {
		if item.transferOffset() != offset {
			continue
		}
		// Most items move a day-and-a-half of stock. Every eleventh item moves
		// less, so it runs low, and every thirteenth moves almost nothing, so
		// it runs out.
		factor := 1.5
		switch {
		case i%13 == 4:
			factor = 0.15
		case i%11 == 3:
			factor = 0.4
		}
		warehouse, home := item.warehouse(), item.home()
		if qty := p.stock.take(item.sku, warehouse, item.quantity(item.target*factor)); qty > 0 {
			p.stock.put(item.sku, home, qty)
			entries = append(entries,
				demoMovement{kind: models.MovementTransferOut, sku: item.sku, location: warehouse, quantity: -qty, notes: "انتقال به رستوران"},
				demoMovement{kind: models.MovementTransferIn, sku: item.sku, location: home, quantity: qty, notes: "انتقال به رستوران"})
		}
		if item.station() {
			if qty := p.stock.take(item.sku, home, item.quantity(item.daily*5)); qty > 0 {
				p.stock.put(item.sku, "LINE-FRY", qty)
				entries = append(entries,
					demoMovement{kind: models.MovementTransferOut, sku: item.sku, location: home, quantity: -qty, notes: "موجودی خط سرخ‌کن"},
					demoMovement{kind: models.MovementTransferIn, sku: item.sku, location: "LINE-FRY", quantity: qty, notes: "موجودی خط سرخ‌کن"})
			}
		}
	}
	p.add(models.InventoryActionTransfer, demoManager, p.at(offset, 6), "restaurant", entries)
}

// branchTransfer sends beverages and packaging to Branch 2 once, on day -4.
func (p *demoPlanner) branchTransfer(offset int) {
	if offset != -4 {
		return
	}
	var entries []demoMovement
	for _, item := range demoCatalog {
		if item.storage == "icebox" || (item.category != "beverages" && item.category != "packaging") {
			continue
		}
		warehouse, branch := item.warehouse(), item.branch()
		qty := p.stock.take(item.sku, warehouse, item.quantity(item.target*0.5))
		if qty == 0 {
			continue
		}
		p.stock.put(item.sku, branch, qty)
		entries = append(entries,
			demoMovement{kind: models.MovementTransferOut, sku: item.sku, location: warehouse, quantity: -qty, notes: "تامین شعبه ۲"},
			demoMovement{kind: models.MovementTransferIn, sku: item.sku, location: branch, quantity: qty, notes: "تامین شعبه ۲"})
	}
	p.add(models.InventoryActionTransfer, demoManager, p.at(offset, 9), "branch-2", entries)
}

func (p *demoPlanner) consume(offset int) {
	var entries []demoMovement
	for _, item := range demoCatalog {
		if item.transferOffset() >= offset {
			continue
		}
		location := item.usage()
		if qty := p.stock.take(item.sku, location, item.quantity(item.daily)); qty > 0 {
			entries = append(entries, demoMovement{kind: models.MovementConsume, sku: item.sku, location: location, quantity: -qty, notes: "مصرف آشپزخانه"})
		}
	}
	operator := demoLineCook
	if offset%2 == 0 {
		operator = demoPrepCook
	}
	p.add(models.InventoryActionConsume, operator, p.at(offset, 19), "usage", entries)
}

func (p *demoPlanner) waste(offset int) {
	if offset != -3 {
		return
	}
	var entries []demoMovement
	for i, item := range demoCatalog {
		if i%37 != 5 || item.transferOffset() >= offset {
			continue
		}
		location := item.usage()
		if qty := p.stock.take(item.sku, location, item.quantity(item.daily*2)); qty > 0 {
			entries = append(entries, demoMovement{kind: models.MovementWaste, sku: item.sku, location: location, quantity: -qty, reason: demoWasteReasons[i%len(demoWasteReasons)], notes: "کشف‌شده در بازرسی صبح"})
		}
	}
	p.add(models.InventoryActionWaste, demoLineCook, p.at(offset, 15), "kitchen", entries)
}

// adjust counts about one item in twenty-three and records the shortfall. The
// API takes one item per adjustment, so each count is its own batch.
func (p *demoPlanner) adjust(offset int) {
	if offset != -1 {
		return
	}
	for i, item := range demoCatalog {
		if i%23 != 7 || item.transferOffset() >= offset {
			continue
		}
		location := item.usage()
		balance := p.stock.balance(item.sku, location)
		counted := item.quantity(balance * 0.9)
		if counted <= 0 || counted >= balance {
			continue
		}
		p.stock.set(item.sku, location, counted)
		p.add(models.InventoryActionAdjust, demoStockClerk, p.at(offset, 20), "count-"+item.sku, []demoMovement{
			{kind: models.MovementAdjustment, sku: item.sku, location: location, quantity: round3(counted - balance), notes: "شمارش ماهانه"},
		})
	}
}

// demoPlanPars sets thresholds at the restaurant, the warehouse and, for fryer
// stock, the fryer line.
func demoPlanPars(item demoItem) []demoPar {
	pars := []demoPar{
		{item.sku, item.home(), item.min, item.warn, item.target},
		{item.sku, item.warehouse(), item.quantity(item.min * 2), item.quantity(item.warn * 2), item.quantity(item.target * 3)},
	}
	if item.station() {
		pars = append(pars, demoPar{item.sku, "LINE-FRY", item.quantity(item.daily), item.quantity(item.daily * 2), item.quantity(item.daily * 5)})
	}
	return pars
}

func (item demoItem) receiveOffset() int {
	if item.storage == "ambient" {
		return -12
	}
	return -6
}

func (item demoItem) transferOffset() int {
	if item.storage == "ambient" {
		return -10
	}
	return -5
}

// receiveMultiple is how many weeks of stock a delivery brings. Dry goods come
// in bulk.
func (item demoItem) receiveMultiple() float64 {
	if item.storage == "ambient" {
		return 3
	}
	return 2
}

// station reports whether a chilled item is kept at the fryer line.
func (item demoItem) station() bool {
	return item.storage == "fridge" && (item.category == "protein" || item.category == "sauces_condiments")
}

// home is the restaurant storage that holds the item day to day.
func (item demoItem) home() string {
	switch item.storage {
	case "fridge":
		return "COLD-ROOM"
	case "icebox":
		return "FREEZER-1"
	}
	switch item.category {
	case "beverages":
		return "BEV-STORE"
	case "cleaning_chemicals":
		return "CHEM-STORE"
	case "packaging", "disposables", "smallwares", "uniforms", "equipment", "office", "other":
		return "PKG-STORE"
	}
	return "DRY-STORE"
}

// usage is where kitchen use draws the item from.
func (item demoItem) usage() string {
	if item.station() {
		return "LINE-FRY"
	}
	return item.home()
}

func (item demoItem) warehouse() string {
	switch item.storage {
	case "fridge":
		return "WH-CHILL"
	case "icebox":
		return "WH-FRZ"
	}
	return "WH-DRY"
}

// branch is the Branch 2 storage that matches the item. Icebox items are not sent.
func (item demoItem) branch() string {
	if item.storage == "fridge" {
		return "BR2-CHILL"
	}
	return "BR2-DRY"
}

// quantity rounds an amount to a value the unit allows: whole units for each and
// pack, otherwise three decimals.
func (item demoItem) quantity(v float64) float64 {
	if item.unit == "each" || item.unit == "pack" {
		return math.Max(1, math.Round(v))
	}
	return round3(v)
}

// demoStock holds the simulated balance per item and location.
type demoStock map[string]float64

func demoStockKey(sku, location string) string { return sku + "@" + location }

func (s demoStock) balance(sku, location string) float64 {
	return s[demoStockKey(sku, location)]
}

func (s demoStock) set(sku, location string, qty float64) {
	s[demoStockKey(sku, location)] = round3(qty)
}

func (s demoStock) put(sku, location string, qty float64) {
	s.set(sku, location, s.balance(sku, location)+qty)
}

// take removes up to want from a balance and returns the amount removed.
func (s demoStock) take(sku, location string, want float64) float64 {
	qty := math.Min(want, s.balance(sku, location))
	if qty <= 0 {
		return 0
	}
	s.set(sku, location, s.balance(sku, location)-qty)
	return qty
}

func round3(v float64) float64 { return math.Round(v*1000) / 1000 }

// DemoItemID returns the deterministic item UUID used by the demo seed for sku.
func DemoItemID(sku string) uuid.UUID {
	return demoID("item", sku)
}

// DemoItemIDForOrg returns the deterministic org-scoped item UUID used by the demo seed for sku.
func DemoItemIDForOrg(org uuid.UUID, sku string) uuid.UUID {
	return demoOrgID(org, "item", sku)
}

// DemoReceiveBatchID returns the deterministic receive batch UUID for a given
// warehouse location and day offset relative to today.
func DemoReceiveBatchID(today time.Time, offset int, warehouseCode string) uuid.UUID {
	key := fmt.Sprintf("%s|%+d|%02d|%s|%d", models.InventoryActionReceive, offset, 5, "receive-"+warehouseCode, 0)
	return demoID("batch", key)
}

// demoID derives a stable UUID from the parts that identify a row.
func demoID(parts ...string) uuid.UUID {
	return uuid.NewSHA1(demoNamespace, []byte(strings.Join(parts, "|")))
}

// demoOrgID derives a stable org-scoped UUID from the parts that identify a demo row.
func demoOrgID(org uuid.UUID, parts ...string) uuid.UUID {
	return uuid.NewSHA1(org, []byte(strings.Join(parts, "|")))
}

func nullString(v string) sql.NullString {
	return sql.NullString{String: v, Valid: v != ""}
}
