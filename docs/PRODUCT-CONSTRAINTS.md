# Product constraints

Two constraints set by the product owner. They apply to every screen, flow and review in Fryto Ops. Read this before designing, building or reviewing UI.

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

## 2. Receipts boundary — decision pending, not actioned

The owner intends to separate receipts into their own sub-app. That is **not planned, not decided and not scheduled**; nothing has moved.

Until it is planned, treat receipts as a separate domain:

- Do not deepen coupling from inventory or movements into receipt code.
- Keep receipt data access behind `apps/web/src/lib/data/receipts.ts`.
- Do not build cross-domain features that would have to be split later.
- New receipt work is paused.
