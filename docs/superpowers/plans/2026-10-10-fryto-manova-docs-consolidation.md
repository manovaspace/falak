# Fryto and Manova Documentation Consolidation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:subagent-driven-development` or `superpowers:executing-plans` to implement this plan task-by-task.

**Goal:** Remove contradictory and repeated Fryto/Manova guidance while preserving every current requirement and historical decision.

**Architecture:** Keep one authoritative source per concern: PRD for product rules, backend architecture for ownership/decisions, OpenAPI for HTTP, package docs for code invariants, and deployment docs for operations. Replace secondary copies with links; archive unique superseded material before removing it.

**Tech Stack:** Markdown handbook, Go package documentation, OpenAPI YAML.

**Spec:** `docs/superpowers/specs/2026-10-10-fryto-manova-api-foundations-design.md`

## Global Constraints

- Never silently discard a requirement or decision; move unique historical content to a dated archive and link it.
- OpenAPI owns paths, query parameters, response schemas, and status codes.
- `DEPLOYMENT.md` owns secrets, provisioning, backup, and restore instructions.
- Keep package invariants/setup in `doc.go` and focused API module docs; keep the overview short.
- Do not add or run tests for documentation changes.

## Review Focus

- Stale statements that inventory/admin lists are unpaged must be updated after implementation; search across active docs.
- People must remain browser-local and payroll rules unapproved; ensure consolidation does not imply API migration.
- Production database isolation and shared dev PostgreSQL decisions must remain intact; compare backend architecture and deployment docs.
- Receipt S3 privacy, upload limits, currency denomination, timezone, and CSV semantics must remain represented in an authoritative location.
- Archived MVP/PRD documents must remain discoverable through links and retain unique historical context.

---

### Task 1: Build a documentation ownership inventory

**Files:**
- Read: `handbook/docs/clients/fryto/products/ops/overview.md`
- Read: `handbook/docs/clients/fryto/products/ops/backend-architecture.md`
- Read: `handbook/docs/clients/fryto/products/ops/workflow-rework-spec.md`
- Read: `handbook/docs/clients/fryto/prd/ops-people-v1.md`
- Read: `DEPLOYMENT.md`, `apps/api/docs/README.md`, and `apps/api/docs/modules/*.md`

- [ ] Build a requirement/decision-to-authoritative-source checklist from all active docs before removing repeated text.
- [ ] Identify outdated states and contradictory statements after Tasks in the collection and platform plans land.
- [ ] Keep unique history already moved to `handbook/docs/clients/fryto/archive/ops/2026-10-09/` linked and intact.

### Task 2: Consolidate handbook product documentation

**Files:**
- Modify: `handbook/docs/clients/fryto/products/ops/overview.md`
- Modify: `handbook/docs/clients/fryto/products/ops/backend-architecture.md`
- Modify: `handbook/docs/clients/fryto/products/ops/workflow-rework-spec.md` only where duplicate backend/API behavior exists
- Modify: related PRD only where scope/business rules conflict with the approved architecture
- Create: dated archive page/file only if the inventory in Task 1 identifies unique superseded material

**Interfaces:**
- Produces: concise overview, architecture source, product workflow/PRD sources, and an archive link for unique historical material.

- [ ] Keep overview to product/module status and authoritative links; remove duplicated implementation details.
- [ ] Keep backend architecture focused on approved ownership, module boundaries, shared services, and decisions; point HTTP readers to OpenAPI and deployment readers to `DEPLOYMENT.md`.
- [ ] Correct any stale pagination/codegen/observability state after those workstreams are implemented.
- [ ] Preserve all product requirements and decisions by moving unique content before shortening/deleting any section.

### Task 3: Consolidate API module and deployment documentation

**Files:**
- Modify: `apps/api/docs/README.md`
- Modify: `apps/api/docs/modules/inventory.md`
- Modify: `apps/api/docs/modules/platform.md`
- Modify: `apps/api/docs/modules/receipts.md`
- Modify: `DEPLOYMENT.md`

**Interfaces:**
- Produces: module docs describing ownership/invariants and deployment docs describing operational procedure, with OpenAPI linked as HTTP authority.

- [ ] Remove endpoint tables and detailed query duplication from prose module docs when OpenAPI contains the complete contract.
- [ ] Keep inventory movement transaction invariants, receipt file/money/time rules, module ownership, and platform package responsibilities documented once at the right layer.
- [ ] Keep env var names, bucket/database provisioning, backup/restore, and deployment commands in `DEPLOYMENT.md`.
- [ ] Link from package/module docs to the relevant OpenAPI operation or deployment section.

### Task 4: Reconcile links and verify information preservation

**Files:**
- Verify: all changed Fryto and Manova docs and archive links.

- [ ] Search active docs for stale statements and duplicate authority using `rtk rg -n 'unpaged|unpaginated|5-plugin|People remains|S3|page_size'` across the affected handbook and Fryto docs.
- [ ] Check Markdown links/anchors with the repository's available non-test documentation checker, or manually inspect every changed link.
- [ ] Compare the Task 1 inventory against final authoritative locations and confirm each item remains represented.
- [ ] Run `rtk proxy git diff --check` in each worktree and inspect changed-file scope; do not run tests.
