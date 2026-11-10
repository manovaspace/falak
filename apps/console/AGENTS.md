---
read_with:
  - clients/manova/falak/docs/design/2026-11-10-system-admin-console-design.md
---

Read the repo guide first: [../../AGENTS.md](../../AGENTS.md).

# Falak Staff Console (`@falak/console`)

Port 10103. Platform staff administration interface for managing Falak tenants, subscriptions, limits, module upgrade requests, and audit logs.

## Rules
- Neutral theme only (`@manovaspace/tokens` neutral Orbit palette).
- Zero raw hex colors; zero inline styles.
- Bilingual: Persian default with English switcher.
- Vazirmatn typography for Persian and English numbers (`DataValue`, `persianizeDigits`).
- Every administrative write must require an audit reason ($\ge 3$ characters).
- Icons strictly from `@manovaspace/ui` — never raw emoji.
