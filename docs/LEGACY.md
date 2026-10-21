# Legacy Fryto Ops Application Architecture & Features

This document preserves the feature set, workflows, data models, and route hierarchy of the initial Fryto Ops application prior to the Next.js + NestJS monorepo refactor and Figma Make UI integration.

## 1. Overview

The original Fryto Ops system was built as an inventory and operations management platform for Fryto fast-food branches. It enabled branch managers, kitchen leads, and storekeepers to track ingredients, register stock movements, configure multi-location storage hierarchies, manage staff personas, and audit operational events.

## 2. Route Map & Screen Breakdown

| Route | Feature Area | Description & Key Functionality |
| :--- | :--- | :--- |
| `/` | Dashboard / Home | Branch summary view with quick KPI widgets, recent activities, low-stock warnings, and shortcut action triggers. |
| `/balances` | Inventory Balances | Live stock levels grouped by storage location or category. Displays current count vs min/max thresholds, unit indicators (kg, pcs, boxes), and status indicators (critical, low, adequate). |
| `/movements` | Stock Movements Hub | Unified log of all inventory transactions with type filters, date filters, and action triggers. |
| `/movements/receive` | Inbound Stock Receiving | Guided receiving wizard capturing supplier, invoice/PO reference, batch/lot number, expiry date, destination storage area, and quantity received. |
| `/movements/transfer` | Inter-location Transfer | Transfer items between storage areas (e.g., Central Freezer → Kitchen Line 1) with source/destination selection and transit verification. |
| `/movements/waste` | Waste & Spoilage Logging | Log discarded ingredients or cooked food loss, tagged with predefined waste reasons (expired, dropped/damaged, over-prepared, quality fail). |
| `/movements/issue` | Kitchen Issuance | Release raw materials and packaged goods to preparation lines or direct sales counters. |
| `/movements/adjust` | Physical Count Adjustment | Reconcile discrepancies after physical stock audits with variance logging and reason codes. |
| `/receipts` | Receipt Ledger | Purchase order and delivery receipt history with item breakdowns, pricing, and supplier tags. |
| `/catalog` | Item Master Catalog | Item definitions: SKU, barcode, title (EN & FA), primary unit, conversion rates, default category, and item thumbnail imagery. |
| `/locations` | Location Hierarchy | Nested storage tree (Warehouse → Cold Room → Shelf/Bin) with capacity indicators and active item assignments. |
| `/people` | Staff & Personas | Staff directory with role assignments (Admin, Storekeeper, Kitchen Staff, Auditor) and active shifts. |
| `/people/[id]` | Staff Profile | Individual profile displaying operational logs, movement registrations, and permissions. |
| `/people/config` | Role & Permissions Config | Role matrix defining read/write/approve capabilities per operational domain. |
| `/wizard` | Operations Wizard Hub | Mobile-first guided workflow launcher providing rapid shortcuts for common kitchen/store tasks. |
| `/alerts` | Operational Alerts | Priority queue of operational notifications: stockouts, expiring batches, and unverified transfers. |
| `/audit` | Audit Timeline | Comprehensive tamper-evident operational trail tracking which staff persona executed every action. |
| `/settings` | System Settings | Language selection (Persian RTL / English LTR), dark/light theme, and branch identity configuration. |
| `/data` | Data Management | Database backup, JSON export/import, and demo seed data tools. |

## 3. Core Business Workflows

### 3.1 Inventory Receiving Flow
1. Operator navigates to `/movements/receive`.
2. Selects supplier and enters delivery note / invoice identifier.
3. Selects items from catalog, specifies received quantity and unit.
4. Assigns target location within the branch storage tree.
5. System creates an inbound movement event and increments stock balance.

### 3.2 Inventory Transfer Flow
1. Operator initiates transfer at `/movements/transfer`.
2. Selects source location (validating available balance).
3. Specifies transfer quantity and selects destination location.
4. Balance is decremented at source and incremented at target in an atomic transaction.

### 3.3 Persona-Based Operations
- **Kitchen Staff:** Streamlined access to `/movements/issue` and `/movements/waste`.
- **Storekeeper:** Complete access to receiving, balances, transfers, and catalog.
- **Branch Manager:** Full access including `/people`, `/audit`, `/reports`, and settings.

## 4. Architectural Notes

- **Backend:** Originally implemented in Go (`apps/api`) with modular HTTP handlers and domain repositories.
- **Frontend:** Next.js App Router with React components, Persian numeral formatting utilities (`persianDigits.ts`), and localized messages (`i18n/messages/en.ts`, `i18n/messages/fa.ts`).
- **Styling:** Tailwind CSS with custom Fryto brand tokens and `@manovaspace/tokens` integration.
