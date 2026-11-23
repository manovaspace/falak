---
read_with:
  - clients/manova/falak/docs/design/2026-11-10-system-admin-console-design.md
---

Read the repo guide first: [../../AGENTS.md](../../AGENTS.md).

# Falak Staff Console (`@falak/console`)

Port 10103. Platform staff administration interface for managing Falak tenants, subscriptions, limits, module upgrade requests, and audit logs.

Deploy: see [DEPLOYMENT.md, Staff console on the demo](../../DEPLOYMENT.md#staff-console-on-the-demo).

## Rules
- Neutral theme only (`@manovaspace/tokens` neutral Orbit palette).
- Zero raw hex colors; zero inline styles.
- Bilingual: Persian default with English switcher.
- Vazirmatn typography for Persian and English numbers (`DataValue`, `persianizeDigits`).
- Every administrative write must require an audit reason ($\ge 3$ characters).
- Icons strictly from `@manovaspace/ui` — never raw emoji.

<!-- BEGIN:nextjs-agent-rules -->

## This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` (resolved from this file's directory; in monorepos the `next` package may not be visible from the repo root) before writing any code. Heed deprecation notices.

This block is written and re-added by `next dev` — verify at `node_modules/next/dist/server/lib/generate-agent-files.js`. Removing it from a diff only re-creates the uncommitted change; committing it with your work keeps the tree clean.

<!-- END:nextjs-agent-rules -->
