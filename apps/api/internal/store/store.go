package store

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/manovaspace/fryto-ops/apps/api/internal/models"
)

type Store struct {
	db       *sql.DB
	inMemory bool
	mu       sync.RWMutex

	categories []models.Category
	locations  []models.Location
	items      []models.Item
	movements  []models.StockMovement
}

func NewStore(dbURL string) (*Store, error) {
	if dbURL != "" {
		db, err := sql.Open("pgx", dbURL)
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			if err := db.PingContext(ctx); err == nil {
				return &Store{db: db, inMemory: false}, nil
			}
			db.Close()
		}
	}

	// In-memory store fallback
	s := &Store{inMemory: true}
	s.seedInMemory()
	return s, nil
}

func (s *Store) IsInMemory() bool {
	return s.inMemory
}

func (s *Store) seedInMemory() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().Add(-24 * time.Hour)

	// Seed Categories
	catRaw := models.Category{
		ID:        uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		Slug:      "raw-ingredients",
		NameFA:    "مواد اولیه",
		NameEN:    "Raw Ingredients",
		Icon:      "egg",
		SortOrder: 1,
		CreatedAt: now,
	}
	catProduce := models.Category{
		ID:        uuid.MustParse("22222222-2222-2222-2222-222222222222"),
		Slug:      "produce",
		NameFA:    "میوه و سبزیجات",
		NameEN:    "Produce",
		Icon:      "apple",
		SortOrder: 2,
		CreatedAt: now,
	}
	catSauces := models.Category{
		ID:        uuid.MustParse("33333333-3333-3333-3333-333333333333"),
		Slug:      "sauces",
		NameFA:    "سس‌ها و چاشنی‌ها",
		NameEN:    "Sauces",
		Icon:      "container",
		SortOrder: 3,
		CreatedAt: now,
	}
	catPkg := models.Category{
		ID:        uuid.MustParse("44444444-4444-4444-4444-444444444444"),
		Slug:      "packaging",
		NameFA:    "بسته‌بندی",
		NameEN:    "Packaging",
		Icon:      "box",
		SortOrder: 4,
		CreatedAt: now,
	}
	catBev := models.Category{
		ID:        uuid.MustParse("55555555-5555-5555-5555-555555555555"),
		Slug:      "beverages",
		NameFA:    "نوشیدنی‌ها",
		NameEN:    "Beverages",
		Icon:      "cup",
		SortOrder: 5,
		CreatedAt: now,
	}
	s.categories = []models.Category{catRaw, catProduce, catSauces, catPkg, catBev}

	// Seed Hierarchical Locations
	locMainID := uuid.MustParse("a1111111-1111-1111-1111-111111111111")
	locColdID := uuid.MustParse("a2222222-2222-2222-2222-222222222222")
	locFreezer1ID := uuid.MustParse("a3333333-3333-3333-3333-333333333333")
	locShelfBID := uuid.MustParse("a4444444-4444-4444-4444-444444444444")

	locMain := models.Location{
		ID:        locMainID,
		ParentID:  nil,
		Code:      "REST-MAIN",
		NameFA:    "رستوران مرکزی",
		NameEN:    "Main Restaurant",
		Type:      "STORE",
		Path:      "rest",
		IsActive:  true,
		CreatedAt: now,
	}
	locCold := models.Location{
		ID:        locColdID,
		ParentID:  &locMainID,
		Code:      "COLD-ROOM",
		NameFA:    "سردخانه مرکزی",
		NameEN:    "Central Cold Room",
		Type:      "STORAGE",
		Path:      "rest.cold_room",
		IsActive:  true,
		CreatedAt: now,
	}
	locFreezer1 := models.Location{
		ID:        locFreezer1ID,
		ParentID:  &locColdID,
		Code:      "FREEZER-1",
		NameFA:    "فریزر ۱",
		NameEN:    "Freezer #1",
		Type:      "STORAGE",
		Path:      "rest.cold_room.freezer_1",
		IsActive:  true,
		CreatedAt: now,
	}
	locShelfB := models.Location{
		ID:        locShelfBID,
		ParentID:  &locFreezer1ID,
		Code:      "FRZ-1-SHELF-B",
		NameFA:    "طبقه B فریزر ۱",
		NameEN:    "Shelf B, Freezer 1",
		Type:      "STORAGE",
		Path:      "rest.cold_room.freezer_1.shelf_b",
		IsActive:  true,
		CreatedAt: now,
	}
	s.locations = []models.Location{locMain, locCold, locFreezer1, locShelfB}

	// Seed Items
	item1 := models.Item{
		ID:           uuid.MustParse("b1111111-1111-1111-1111-111111111111"),
		CategoryID:   catRaw.ID,
		SKU:          "RAW-CHK-01",
		NameFA:       "فیله مرغ مرینیت شده",
		NameEN:       "Marinated Chicken Breast",
		Unit:         "kg",
		MinThreshold: 10.0,
		TargetStock:  50.0,
		CostPerUnit:  180000.0,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	item2 := models.Item{
		ID:           uuid.MustParse("b2222222-2222-2222-2222-222222222222"),
		CategoryID:   catProduce.ID,
		SKU:          "PRD-POT-01",
		NameFA:       "سیب‌زمینی تازه بلژیکی",
		NameEN:       "Belgian Fresh Potatoes",
		Unit:         "kg",
		MinThreshold: 20.0,
		TargetStock:  100.0,
		CostPerUnit:  35000.0,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	item3 := models.Item{
		ID:           uuid.MustParse("b3333333-3333-3333-3333-333333333333"),
		CategoryID:   catSauces.ID,
		SKU:          "SAU-FRY-01",
		NameFA:       "سس مخصوص فرایتو",
		NameEN:       "Special Fryto Sauce",
		Unit:         "kg",
		MinThreshold: 4.0,
		TargetStock:  20.0,
		CostPerUnit:  120000.0,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	item4 := models.Item{
		ID:           uuid.MustParse("b4444444-4444-4444-4444-444444444444"),
		CategoryID:   catPkg.ID,
		SKU:          "PKG-BOX-L",
		NameFA:       "جعبه سیب‌زمینی بزرگ",
		NameEN:       "Large Fry Box",
		Unit:         "pcs",
		MinThreshold: 100.0,
		TargetStock:  500.0,
		CostPerUnit:  4500.0,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	item5 := models.Item{
		ID:           uuid.MustParse("b5555555-5555-5555-5555-555555555555"),
		CategoryID:   catBev.ID,
		SKU:          "BEV-COL-01",
		NameFA:       "نوشابه قوطی کوکاکولا",
		NameEN:       "Coca-Cola Can",
		Unit:         "pack",
		MinThreshold: 15.0,
		TargetStock:  60.0,
		CostPerUnit:  45000.0,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	s.items = []models.Item{item1, item2, item3, item4, item5}

	// Seed Stock Movements
	ref1 := "PO-2026-001"
	ref2 := "PO-2026-002"
	note1 := "تحویل پارت اول خریدهای هفته"
	note2 := "مصرف بخش آشپزخانه شیفت ظهر"

	m1 := models.StockMovement{
		ID:           uuid.New(),
		ItemID:       item1.ID,
		LocationID:   locShelfBID,
		MovementType: models.MovementInbound,
		Quantity:     35.5,
		ReferenceID:  &ref1,
		OperatorID:   "op-alireza",
		OperatorName: "علیرضا",
		Notes:        &note1,
		CreatedAt:    now.Add(1 * time.Hour),
	}
	m2 := models.StockMovement{
		ID:           uuid.New(),
		ItemID:       item2.ID,
		LocationID:   locColdID,
		MovementType: models.MovementInbound,
		Quantity:     80.0,
		ReferenceID:  &ref1,
		OperatorID:   "op-sara",
		OperatorName: "سارا",
		Notes:        &note1,
		CreatedAt:    now.Add(2 * time.Hour),
	}
	m3 := models.StockMovement{
		ID:           uuid.New(),
		ItemID:       item3.ID,
		LocationID:   locShelfBID,
		MovementType: models.MovementInbound,
		Quantity:     15.0,
		ReferenceID:  &ref2,
		OperatorID:   "op-reza",
		OperatorName: "رضا",
		Notes:        nil,
		CreatedAt:    now.Add(3 * time.Hour),
	}
	m4 := models.StockMovement{
		ID:           uuid.New(),
		ItemID:       item1.ID,
		LocationID:   locShelfBID,
		MovementType: models.MovementOutbound,
		Quantity:     -12.0,
		ReferenceID:  nil,
		OperatorID:   "op-alireza",
		OperatorName: "علیرضا",
		Notes:        &note2,
		CreatedAt:    now.Add(4 * time.Hour),
	}
	m5 := models.StockMovement{
		ID:           uuid.New(),
		ItemID:       item4.ID,
		LocationID:   locMainID,
		MovementType: models.MovementInbound,
		Quantity:     450.0,
		ReferenceID:  &ref2,
		OperatorID:   "op-sara",
		OperatorName: "سارا",
		Notes:        nil,
		CreatedAt:    now.Add(5 * time.Hour),
	}
	m6 := models.StockMovement{
		ID:           uuid.New(),
		ItemID:       item5.ID,
		LocationID:   locMainID,
		MovementType: models.MovementInbound,
		Quantity:     40.0,
		ReferenceID:  nil,
		OperatorID:   "op-reza",
		OperatorName: "رضا",
		Notes:        nil,
		CreatedAt:    now.Add(6 * time.Hour),
	}
	s.movements = []models.StockMovement{m1, m2, m3, m4, m5, m6}
}

func (s *Store) GetCategories(ctx context.Context) ([]models.Category, error) {
	if s.inMemory {
		s.mu.RLock()
		defer s.mu.RUnlock()
		res := make([]models.Category, len(s.categories))
		copy(res, s.categories)
		return res, nil
	}

	query := `SELECT id, slug, name_fa, name_en, icon, sort_order, created_at FROM categories ORDER BY sort_order ASC`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Slug, &c.NameFA, &c.NameEN, &c.Icon, &c.SortOrder, &c.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, nil
}

func (s *Store) GetLocations(ctx context.Context) ([]models.Location, error) {
	if s.inMemory {
		s.mu.RLock()
		defer s.mu.RUnlock()
		res := make([]models.Location, len(s.locations))
		copy(res, s.locations)
		return res, nil
	}

	query := `SELECT id, parent_id, code, name_fa, name_en, type, path::text, is_active, created_at FROM locations ORDER BY path ASC`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Location
	for rows.Next() {
		var l models.Location
		var path string
		if err := rows.Scan(&l.ID, &l.ParentID, &l.Code, &l.NameFA, &l.NameEN, &l.Type, &path, &l.IsActive, &l.CreatedAt); err != nil {
			return nil, err
		}
		l.Path = path
		list = append(list, l)
	}
	return list, nil
}

func (s *Store) GetItems(ctx context.Context) ([]models.Item, error) {
	if s.inMemory {
		s.mu.RLock()
		defer s.mu.RUnlock()
		res := make([]models.Item, len(s.items))
		copy(res, s.items)
		return res, nil
	}

	query := `SELECT id, category_id, sku, name_fa, name_en, unit, min_threshold, target_stock, cost_per_unit, is_active, created_at, updated_at FROM items ORDER BY sku ASC`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Item
	for rows.Next() {
		var i models.Item
		if err := rows.Scan(&i.ID, &i.CategoryID, &i.SKU, &i.NameFA, &i.NameEN, &i.Unit, &i.MinThreshold, &i.TargetStock, &i.CostPerUnit, &i.IsActive, &i.CreatedAt, &i.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, i)
	}
	return list, nil
}

func (s *Store) GetInventoryBalances(ctx context.Context) ([]models.InventoryBalance, error) {
	if s.inMemory {
		s.mu.RLock()
		defer s.mu.RUnlock()

		// Calculate current stock per item
		stockMap := make(map[uuid.UUID]float64)
		lastMap := make(map[uuid.UUID]time.Time)

		for _, m := range s.movements {
			stockMap[m.ItemID] += m.Quantity
			if t, ok := lastMap[m.ItemID]; !ok || m.CreatedAt.After(t) {
				lastMap[m.ItemID] = m.CreatedAt
			}
		}

		defaultLocID := uuid.MustParse("a4444444-4444-4444-4444-444444444444")
		var balances []models.InventoryBalance

		for _, item := range s.items {
			stock := stockMap[item.ID]
			status := models.StockStatusNormal
			if stock < 0 {
				status = models.StockStatusNegative
			} else if stock == 0 {
				status = models.StockStatusOutOf
			} else if stock <= item.MinThreshold {
				status = models.StockStatusLow
			}

			var lastAt *time.Time
			if t, ok := lastMap[item.ID]; ok {
				lastAt = &t
			}

			balances = append(balances, models.InventoryBalance{
				ItemID:         item.ID,
				LocationID:     defaultLocID,
				ItemNameFA:     item.NameFA,
				ItemNameEN:     item.NameEN,
				Unit:           item.Unit,
				MinThreshold:   item.MinThreshold,
				TargetStock:    item.TargetStock,
				CurrentStock:   stock,
				StockStatus:    status,
				LastMovementAt: lastAt,
			})
		}
		return balances, nil
	}

	query := `
	SELECT 
		sm.item_id,
		sm.location_id,
		i.name_fa AS item_name_fa,
		i.name_en AS item_name_en,
		i.unit,
		COALESCE(ils.min_threshold, i.min_threshold) AS min_threshold,
		COALESCE(ils.target_stock, i.target_stock) AS target_stock,
		COALESCE(SUM(sm.quantity), 0.000) AS current_stock,
		CASE 
			WHEN COALESCE(SUM(sm.quantity), 0.000) < 0 THEN 'NEGATIVE_STOCK'
			WHEN COALESCE(SUM(sm.quantity), 0.000) = 0 THEN 'OUT_OF_STOCK'
			WHEN COALESCE(SUM(sm.quantity), 0.000) <= COALESCE(ils.min_threshold, i.min_threshold) THEN 'LOW_STOCK'
			ELSE 'NORMAL'
		END AS stock_status,
		MAX(sm.created_at) AS last_movement_at
	FROM items i
	CROSS JOIN locations l
	LEFT JOIN item_location_settings ils ON ils.item_id = i.id AND ils.location_id = l.id
	LEFT JOIN stock_movements sm ON sm.item_id = i.id AND sm.location_id = l.id
	WHERE i.is_active = TRUE AND l.is_active = TRUE
	GROUP BY sm.item_id, sm.location_id, i.id, i.name_fa, i.name_en, i.unit, i.min_threshold, i.target_stock, ils.min_threshold, ils.target_stock
	`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.InventoryBalance
	for rows.Next() {
		var b models.InventoryBalance
		var lastAt sql.NullTime
		if err := rows.Scan(&b.ItemID, &b.LocationID, &b.ItemNameFA, &b.ItemNameEN, &b.Unit, &b.MinThreshold, &b.TargetStock, &b.CurrentStock, &b.StockStatus, &lastAt); err != nil {
			return nil, err
		}
		if lastAt.Valid {
			b.LastMovementAt = &lastAt.Time
		}
		list = append(list, b)
	}
	return list, nil
}

func (s *Store) GetMovements(ctx context.Context) ([]models.StockMovement, error) {
	if s.inMemory {
		s.mu.RLock()
		defer s.mu.RUnlock()
		res := make([]models.StockMovement, len(s.movements))
		// reverse order so newest movements are first
		for i := 0; i < len(s.movements); i++ {
			res[i] = s.movements[len(s.movements)-1-i]
		}
		return res, nil
	}

	query := `SELECT id, item_id, location_id, movement_type, quantity, reference_id, operator_id, operator_name, notes, created_at FROM stock_movements ORDER BY created_at DESC`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.StockMovement
	for rows.Next() {
		var m models.StockMovement
		if err := rows.Scan(&m.ID, &m.ItemID, &m.LocationID, &m.MovementType, &m.Quantity, &m.ReferenceID, &m.OperatorID, &m.OperatorName, &m.Notes, &m.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, nil
}

func (s *Store) CreateMovement(ctx context.Context, req models.CreateMovementRequest) (models.StockMovement, error) {
	// Normalize quantity sign according to movement type
	qty := req.Quantity
	switch req.MovementType {
	case models.MovementOutbound, models.MovementWaste, models.MovementTransferOut:
		if qty > 0 {
			qty = -qty
		}
	case models.MovementInbound, models.MovementTransferIn:
		if qty < 0 {
			qty = math.Abs(qty)
		}
	}

	m := models.StockMovement{
		ID:           uuid.New(),
		ItemID:       req.ItemID,
		LocationID:   req.LocationID,
		MovementType: req.MovementType,
		Quantity:     qty,
		ReferenceID:  req.ReferenceID,
		OperatorID:   req.OperatorID,
		OperatorName: req.OperatorName,
		Notes:        req.Notes,
		CreatedAt:    time.Now(),
	}

	if s.inMemory {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.movements = append(s.movements, m)
		return m, nil
	}

	query := `INSERT INTO stock_movements (id, item_id, location_id, movement_type, quantity, reference_id, operator_id, operator_name, notes, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := s.db.ExecContext(ctx, query, m.ID, m.ItemID, m.LocationID, m.MovementType, m.Quantity, m.ReferenceID, m.OperatorID, m.OperatorName, m.Notes, m.CreatedAt)
	if err != nil {
		return models.StockMovement{}, err
	}
	return m, nil
}

func (s *Store) SeedDatabase(ctx context.Context) error {
	if s.inMemory {
		s.seedInMemory()
		return nil
	}

	ddl := `
	CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
	CREATE EXTENSION IF NOT EXISTS "ltree";

	CREATE TABLE IF NOT EXISTS categories (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		slug VARCHAR(50) NOT NULL UNIQUE,
		name_fa VARCHAR(100) NOT NULL,
		name_en VARCHAR(100) NOT NULL,
		icon VARCHAR(50) NOT NULL DEFAULT 'package',
		sort_order INT NOT NULL DEFAULT 0,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS locations (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		parent_id UUID REFERENCES locations(id) ON DELETE RESTRICT,
		code VARCHAR(30) NOT NULL UNIQUE,
		name_fa VARCHAR(100) NOT NULL,
		name_en VARCHAR(100) NOT NULL,
		type VARCHAR(30) NOT NULL DEFAULT 'STORAGE',
		path LTREE NOT NULL,
		is_active BOOLEAN NOT NULL DEFAULT TRUE,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS items (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		category_id UUID NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
		sku VARCHAR(30) NOT NULL UNIQUE,
		name_fa VARCHAR(150) NOT NULL,
		name_en VARCHAR(150) NOT NULL,
		unit VARCHAR(15) NOT NULL DEFAULT 'kg',
		min_threshold NUMERIC(12,3) NOT NULL DEFAULT 0.000,
		target_stock NUMERIC(12,3) NOT NULL DEFAULT 0.000,
		cost_per_unit NUMERIC(15,2) NOT NULL DEFAULT 0.00,
		is_active BOOLEAN NOT NULL DEFAULT TRUE,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS item_location_settings (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		item_id UUID NOT NULL REFERENCES items(id) ON DELETE CASCADE,
		location_id UUID NOT NULL REFERENCES locations(id) ON DELETE CASCADE,
		min_threshold NUMERIC(12,3) NOT NULL DEFAULT 0.000,
		target_stock NUMERIC(12,3) NOT NULL DEFAULT 0.000,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
		CONSTRAINT uq_item_location UNIQUE (item_id, location_id)
	);

	CREATE TABLE IF NOT EXISTS stock_movements (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		item_id UUID NOT NULL REFERENCES items(id) ON DELETE RESTRICT,
		location_id UUID NOT NULL REFERENCES locations(id) ON DELETE RESTRICT,
		movement_type VARCHAR(20) NOT NULL,
		quantity NUMERIC(12,3) NOT NULL,
		reference_id VARCHAR(100),
		operator_id VARCHAR(50) NOT NULL,
		operator_name VARCHAR(100) NOT NULL,
		notes TEXT,
		created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	`
	if _, err := s.db.ExecContext(ctx, ddl); err != nil {
		return fmt.Errorf("failed to run DDL: %w", err)
	}

	// Insert seed categories
	catSeed := `
	INSERT INTO categories (id, slug, name_fa, name_en, icon, sort_order) VALUES
		('11111111-1111-1111-1111-111111111111', 'raw-ingredients', 'مواد اولیه', 'Raw Ingredients', 'egg', 1),
		('22222222-2222-2222-2222-222222222222', 'produce', 'میوه و سبزیجات', 'Produce', 'apple', 2),
		('33333333-3333-3333-3333-333333333333', 'sauces', 'سس‌ها و چاشنی‌ها', 'Sauces', 'container', 3),
		('44444444-4444-4444-4444-444444444444', 'packaging', 'بسته‌بندی', 'Packaging', 'box', 4),
		('55555555-5555-5555-5555-555555555555', 'beverages', 'نوشیدنی‌ها', 'Beverages', 'cup', 5)
	ON CONFLICT (slug) DO NOTHING;
	`
	if _, err := s.db.ExecContext(ctx, catSeed); err != nil {
		return fmt.Errorf("failed to seed categories: %w", err)
	}

	// Insert seed hierarchical locations
	locSeed := `
	INSERT INTO locations (id, parent_id, code, name_fa, name_en, type, path) VALUES
		('a1111111-1111-1111-1111-111111111111', NULL, 'REST-MAIN', 'رستوران مرکزی', 'Main Restaurant', 'STORE', 'rest'),
		('a2222222-2222-2222-2222-222222222222', 'a1111111-1111-1111-1111-111111111111', 'COLD-ROOM', 'سردخانه مرکزی', 'Central Cold Room', 'STORAGE', 'rest.cold_room'),
		('a3333333-3333-3333-3333-333333333333', 'a2222222-2222-2222-2222-222222222222', 'FREEZER-1', 'فریزر ۱', 'Freezer #1', 'STORAGE', 'rest.cold_room.freezer_1'),
		('a4444444-4444-4444-4444-444444444444', 'a3333333-3333-3333-3333-333333333333', 'FRZ-1-SHELF-B', 'طبقه B فریزر ۱', 'Shelf B, Freezer 1', 'STORAGE', 'rest.cold_room.freezer_1.shelf_b')
	ON CONFLICT (code) DO NOTHING;
	`
	if _, err := s.db.ExecContext(ctx, locSeed); err != nil {
		return fmt.Errorf("failed to seed locations: %w", err)
	}

	// Insert seed items
	itemSeed := `
	INSERT INTO items (id, category_id, sku, name_fa, name_en, unit, min_threshold, target_stock, cost_per_unit) VALUES
		('b1111111-1111-1111-1111-111111111111', '11111111-1111-1111-1111-111111111111', 'RAW-CHK-01', 'فیله مرغ مرینیت شده', 'Marinated Chicken Breast', 'kg', 10.000, 50.000, 180000.00),
		('b2222222-2222-2222-2222-222222222222', '22222222-2222-2222-2222-222222222222', 'PRD-POT-01', 'سیب‌زمینی تازه بلژیکی', 'Belgian Fresh Potatoes', 'kg', 20.000, 100.000, 35000.00),
		('b3333333-3333-3333-3333-333333333333', '33333333-3333-3333-3333-333333333333', 'SAU-FRY-01', 'سس مخصوص فرایتو', 'Special Fryto Sauce', 'kg', 4.000, 20.000, 120000.00),
		('b4444444-4444-4444-4444-444444444444', '44444444-4444-4444-4444-444444444444', 'PKG-BOX-L', 'جعبه سیب‌زمینی بزرگ', 'Large Fry Box', 'pcs', 100.000, 500.000, 4500.00),
		('b5555555-5555-5555-5555-555555555555', '55555555-5555-5555-5555-555555555555', 'BEV-COL-01', 'نوشابه قوطی کوکاکولا', 'Coca-Cola Can', 'pack', 15.000, 60.000, 45000.00)
	ON CONFLICT (sku) DO NOTHING;
	`
	if _, err := s.db.ExecContext(ctx, itemSeed); err != nil {
		return fmt.Errorf("failed to seed items: %w", err)
	}

	return nil
}
