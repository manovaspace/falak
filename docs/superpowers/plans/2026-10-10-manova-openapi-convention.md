# Manova OpenAPI Convention Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:subagent-driven-development` or `superpowers:executing-plans` to implement this plan task-by-task.

**Goal:** Align Manova's TypeScript OpenAPI guidance with the approved Hey API setup used by Fryto.

**Architecture:** Keep `openapi-first.md` as the authoritative generator convention and make `orbit-data.md` describe how its auth/runtime adapter connects to generated clients. Require Hey API's TypeScript, Fetch client, and SDK plugins; describe Zod and TanStack Query as optional integrations.

**Tech Stack:** Markdown handbook, `@hey-api/openapi-ts`, Orbit Data.

**Spec:** `docs/superpowers/specs/2026-10-10-fryto-manova-api-foundations-design.md`

## Global Constraints

- Use `@hey-api/openapi-ts`; do not add Orval.
- Required generated core is types, Fetch client, and SDK; Zod and TanStack Query are optional based on actual needs.
- Generated code is never hand-edited; auth refresh/retry stays in a thin injected Fetch adapter.
- Do not add or run tests for this documentation change.

## Review Focus

- A reader must not infer that Zod or TanStack Query is a required runtime dependency; inspect every install/config example and checklist.
- The shared auth adapter must remain separate from generated SDK state; verify `orbit-data.md` describes the seam consistently.
- Existing OpenAPI artifact, canonical JSON, and drift guidance must remain intact; compare before/after sections and links.
- Go and non-TypeScript client guidance must remain valid; inspect multi-language sections after the edit.
- Relative links and anchors must still resolve; run handbook link validation if a non-test command is available, otherwise inspect changed links.

---

### Task 1: Make the OpenAPI guide the clear generator authority

**Files:**
- Modify: `/home/opmc/Dev/Manova/handbook/docs/orbit/guides/openapi-first.md`

**Interfaces:**
- Consumes: approved generator policy from the spec.
- Produces: one canonical description of the required Hey API core and optional plugins.

- [ ] Update workflow diagram, client codegen heading, plugin table, and checklist to require TypeScript, Fetch client, and SDK only.
- [ ] Retain optional Zod and TanStack Query examples, label each conditional, and remove language that mandates either dependency.
- [ ] Preserve canonical JSON, spec/route parity, generated-code drift, auth adapter, Scalar, and non-TypeScript guidance.
- [ ] Review all changed paragraphs and links for contradictory “mandatory five-plugin” language using `rtk rg -n '5-plugin|mandatory|zod|TanStack'` on the guide.

### Task 2: Align Orbit Data's generated-client description

**Files:**
- Modify: `/home/opmc/Dev/Manova/handbook/docs/orbit/guides/orbit-data.md`

**Interfaces:**
- Consumes: required/optional plugin policy from Task 1.
- Produces: consistent description of `@orbit/contracts`, `@orbit/data`, and product UI ownership.

- [ ] Update the codegen paragraph and layer table so they do not call Zod or React Query mandatory outputs.
- [ ] Make install examples include `zod` and `@tanstack/react-query` only for products that opt into those plugins.
- [ ] Keep `setupContractsClient` responsibilities and reference links unchanged unless needed for consistency.
- [ ] Search both guides for contradictory requirement language and inspect the final diff.

### Task 3: Verify handbook consistency

**Files:**
- Verify: both guides above.

- [ ] From the handbook worktree, run `rtk rg -n 'mandatory 5-plugin|five-plugin|5-plugin suite|mandatory plugins' docs/orbit/guides/openapi-first.md docs/orbit/guides/orbit-data.md` and resolve any current-policy contradiction.
- [ ] Run `rtk proxy git diff --check` in the handbook worktree and inspect the changed-section diff; do not run tests.
