# Product constraints

Two constraints set by the product owner. They apply to every screen, flow and review in Falak. Read this before designing, building or reviewing UI.

## 1. Device priority: mobile and tablet first, together

Mobile and tablet are the primary target, as one group. Desktop is second.

Every screen, flow and review is designed and verified at **390 px and 768 px before 1440 px**.

### Rules

- **No horizontal scrolling at 390 px.** Tables become lists or cards below `md`.
- **Full-screen sheets for multi-step flows below `md`.** Centre dialogs only at `md+`.
- **Touch targets ≥ 44×44 px.** No hover-only affordances; every action has a visible, tappable control.
- **On-screen keyboard:** the focused input and the primary action stay reachable. No fixed footer covering the field or the button.
- **Safe-area insets respected** at every edge.
- **RTL at every width.**
- **List and page-size controls** usable with a thumb, not only with a pointer.

### Verification checklist

Run every check before calling UI work done:

- [ ] 390 px (phone)
- [ ] 768 px (tablet portrait)
- [ ] 1440 px (desktop)
- [ ] Light theme
- [ ] RTL
- [ ] Keyboard-only pass
- [ ] axe

## 2. Finance and expenses boundary (ADR-052, ADR-053)

Finance and expenses are an active, bounded module — not a pending separation. `finance` owns expenses, payments and expense categories; `inventory` owns stock, items, locations and movements. They are two bounded modules in one deployable.

### Rules

- **Cross-module access goes through Go port interfaces.** An expense references inventory items but never writes inventory tables. Do not query or join another module's tables directly; a new cross-module read needs a port method and a contract test.
- **The `inventory` and `finance` entitlement keys are the product boundary.** They gate screens and routes. Service extraction remains a later deploy decision, made possible by the ports, not a rewrite.
- **Expense data access stays behind typed API clients** — `apps/web/src/lib/data/expenses.ts` in the web app. Inventory, expenses and identity remain API/PostgreSQL-backed.
- **`expense_lines` is a real relational table.** Expense lines alter totals, tax calculations, reports and inventory movements, so they are not stored in the optional `extras` JSON. The organization capability `expense_lines_enabled` toggles UI presentation and API line-item validation; the table stays intact for every tenant.
- **Optional fields are configuration, not schema.** Required fields stay relational columns; optional fields live in a validated `extras` JSON column carrying a schema version, checked against a per-organization allowlist. No per-tenant DDL.
- **Expense work is active.** Do not describe expenses as paused or pending separation.
