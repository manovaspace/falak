# Guided Receive Prototype Delivery Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Validate and deliver the standalone guided-receive interaction prototype for design review without connecting it to inventory persistence.

**Architecture:** Keep the experience isolated in `prototypes/receive/index.html` with usage notes and screenshots in the sibling README. Exercise selection, quantity allocation, edit/back navigation, discard confirmation, and locale switching in a browser; confirm the product app remains untouched.

**Tech Stack:** Static HTML, CSS, JavaScript; browser-based interaction checks.

**Spec:** `prototypes/receive/README.md`; intended product direction in `handbook/docs/clients/fryto/products/ops/workflow-rework-spec.md`.

## Global Constraints

- Prototype remains standalone and does not write to Fryto inventory or alter production components.
- Inventory and Receipts target flows follow the API-backed contract; do not add API routes, localStorage persistence, or silent fallback to this prototype.
- User-visible Persian locale is RTL and semantically equivalent to English.

## Review Focus

- Incomplete, zero, over-allocated, or duplicate destinations must not allow review; verify Continue keeps the user on the allocation step and identifies the invalid item.
- Editing selections and navigating between items must preserve entered values; verify both the selection-edit and per-item edit paths.
- Discard confirmation and Escape must preserve work when canceled and clear the draft only after discard.
- Switching to Persian must update visible copy and direction while preserving values and item selections.
- Compatible destination sets must prevent adding unsupported/duplicate locations; verify dry goods and cold-chain item cases.

---

### Task 1: Confirm branch scope and isolate the deliverable

**Files:**
- Read: `prototypes/receive/index.html`
- Read: `prototypes/receive/README.md`
- Read: `AGENTS.md`

**Interfaces:**
- Consumes: standalone design-review prototype.
- Produces: a reviewable branch containing only changes required to deliver that prototype; coordinate unrelated backend-plan changes with PR #34.

- [x] Confirm the artifact has no app or backend imports and no persistence writes.
- [x] Identify unrelated branch commits and coordinate with the parent to keep them out of the prototype PR.

### Task 2: Verify browser interactions and responsive/locale paths

**Files:**
- Test: `prototypes/receive/index.html` in a browser.
- Read: `prototypes/receive/README.md`.

**Interfaces:**
- Consumes: standalone browser UI.
- Produces: fresh pass/fail evidence for every Review Focus scenario.

- [x] Verify item selection, invalid/valid allocation, item navigation, and review editing.
- [x] Verify cancel/discard behavior with both the close button and Escape.
- [x] Verify English/Persian direction and copy switching on desktop and mobile viewport sizes.
- [x] Verify the add-location action is constrained by item compatibility and uniqueness.

### Task 3: Independent review and delivery

**Files:**
- Review: prototype diff and verification evidence.

**Interfaces:**
- Consumes: tested, isolated prototype change.
- Produces: independent review verdict and PR/merge readiness report.

- [ ] Obtain an independent final review; address material findings.
- [x] Run standalone browser checks and confirm product source files are unchanged.
- [ ] Deliver through the repository's PR workflow; do not push directly to `main`.
- [ ] After merge, clean the feature worktree only if it has no protected user changes.

**Verification record:** Cached Playwright Chromium checks passed for item selection, valid and invalid allocation, compatible destinations, review/edit value retention, modal focus entry/trapping/restoration, accessible confirmation labels, Escape/cancel/discard, Persian RTL copy and digits, mobile width, no localStorage writes, and zero page errors. Extracted inline JavaScript passed `node --check`; `git diff --check` passed.


### Independent review follow-up

- [x] Keep the guided-flow step track and previous/current/next navigation in physical LTR order in Persian; set step and item copy direction to match the active locale.
- [x] Give category filter buttons `aria-pressed` values synchronized with the active category after initial render and category changes.
- [ ] Request independent review of the targeted follow-up; no merge until review passes.

**Follow-up browser evidence:** Cached Playwright Chromium at 1280×900 loaded the standalone file without page errors. In Persian, step rectangles were ordered left-to-right at x=141, 481.7, and 822.3 while label direction was RTL. The navigator reported LTR direction with previous/current/next positions ordered left-to-right and current copy RTL. Category chips began with All pressed; selecting Protein switched the values to Protein=true and All=false. At 390×844, the step and navigator tracks retained LTR order with no horizontal overflow or page errors.
