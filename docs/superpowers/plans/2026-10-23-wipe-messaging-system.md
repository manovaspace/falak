# Wipe Messaging System from Fryto Ops Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Completely eliminate the messaging system and all related types, store fields, mocks, UI components, styles, icons, and i18n keys from Fryto Ops.

**Architecture:** Remove `Message` type and `messages` state from `apps/web/src/lib/store.ts` along with `markMessageRead` and seed mock data. Clean up `apps/web/src/app/page.tsx` by removing the messages inbox section from `ProfilePage` and its parent caller. Remove the `"message"` icon path from `Icon.tsx`, purge unused messaging CSS rules from `globals.css`, and delete messaging translation keys from `i18n.tsx`. Ensure existing tests remain green and add regression tests proving messaging is wiped out.

**Tech Stack:** Next.js 16 (React 19), TypeScript, Tailwind CSS, Bun test runner, Biome.

## Global Constraints

- Never leave dead code, orphaned types, or unreferenced styles/keys.
- Bilingual consistency: ensure `i18n.tsx` keys are cleanly removed from both `fa` and `en` dictionaries.
- Strict type safety: verify with `tsc --noEmit -p apps/web/tsconfig.json`.
- All tests must pass with `bun test --cwd apps/web`.

---

### Task 1: Store & State Purge

**Files:**
- Modify: `apps/web/src/lib/store.ts`
- Modify: `apps/web/src/lib/store.test.ts`

**Interfaces:**
- Removes: `Message` type, `Store.messages`, `markMessageRead(store, messageId)`
- Preserves: All inventory, transactions, balances, users, categories, locations, and reasons logic.

- [ ] **Step 1: Update store.test.ts to remove `messages: []` and verify test failure if `messages` still expected**
- [ ] **Step 2: Remove `Message` type, `Store.messages`, `initialStore.messages`, and `markMessageRead` from `store.ts`**
- [ ] **Step 3: Add legacy localStorage cleanup in `loadStore` to strip `messages` if parsed from previous localStorage**
- [ ] **Step 4: Run bun test --cwd apps/web to verify store tests pass**
- [ ] **Step 5: Commit changes**
  ```bash
  rtk git -C clients/fryto/ops add apps/web/src/lib/store.ts apps/web/src/lib/store.test.ts
  rtk git -C clients/fryto/ops commit -m "refactor(web): remove messaging state, types, and mutations from store"
  ```

---

### Task 2: Page & UI Component Cleanup

**Files:**
- Modify: `apps/web/src/app/page.tsx`

**Interfaces:**
- Removes: `ProfilePage` message section, unread badge, accordion expander, and `messages`/`onReadMessage` props.
- Preserves: `ProfilePage` user detail DL facts (phone, role, status), Back button, and Logout button.

- [ ] **Step 1: Remove `Message` and `markMessageRead` imports from `apps/web/src/app/page.tsx`**
- [ ] **Step 2: Update `<ProfilePage />` invocation in `App` component to remove `messages` and `onReadMessage` props**
- [ ] **Step 3: Update `ProfilePage` signature and implementation to remove message state, props, and `<section className="section-block" aria-labelledby="messages-heading">`**
- [ ] **Step 4: Run typecheck to ensure zero compile errors in page.tsx**
  ```bash
  tsc --noEmit -p clients/fryto/ops/apps/web/tsconfig.json
  ```
- [ ] **Step 5: Commit changes**
  ```bash
  rtk git -C clients/fryto/ops add apps/web/src/app/page.tsx
  rtk git -C clients/fryto/ops commit -m "refactor(web): remove messages section and handlers from ProfilePage"
  ```

---

### Task 3: Dead CSS, Icon, and Translation Purge

**Files:**
- Modify: `apps/web/src/components/Icon.tsx`
- Modify: `apps/web/src/app/globals.css`
- Modify: `apps/web/src/lib/i18n.tsx`

**Interfaces:**
- Removes:
  - `IconName`: `"message"`
  - `paths`: `message: ...`
  - CSS: `.message-item*`, `.unread-badge`, `.unread-dot`
  - i18n keys: `messages`, `noMessages`, `newMessage`, `unreadMessages` in both `fa` and `en`

- [ ] **Step 1: Remove `"message"` icon definition from `Icon.tsx`**
- [ ] **Step 2: Remove `.message-item`, `.message-item:last-child`, `.message-item > .activity-row`, `.message-item .activity-row__arrow`, `.message-item .activity-row__arrow.is-open`, `.message-item__body`, `.unread-badge`, and `.unread-dot` from `globals.css`**
- [ ] **Step 3: Remove `messages`, `noMessages`, `newMessage`, `unreadMessages` keys from `fa` and `en` in `i18n.tsx`**
- [ ] **Step 4: Commit changes**
  ```bash
  rtk git -C clients/fryto/ops add apps/web/src/components/Icon.tsx apps/web/src/app/globals.css apps/web/src/lib/i18n.tsx
  rtk git -C clients/fryto/ops commit -m "refactor(web): purge messaging icon, css styles, and translation keys"
  ```

---

### Task 4: Comprehensive Verification & Regression Check

**Files:**
- Create: `apps/web/src/lib/messaging-wiped.test.ts`

- [ ] **Step 1: Add a test verifying that `messages`, `noMessages`, `newMessage`, `unreadMessages`, and `markMessageRead` do NOT exist anywhere in the runtime exports**
- [ ] **Step 2: Run all unit tests across apps/web**
  ```bash
  bun test --cwd clients/fryto/ops/apps/web
  ```
- [ ] **Step 3: Run full TypeScript check**
  ```bash
  tsc --noEmit -p clients/fryto/ops/apps/web/tsconfig.json
  ```
- [ ] **Step 4: Run workspace code search to ensure zero matches for messaging artifacts remain**
  ```bash
  git -C clients/fryto/ops grep -i "markMessageRead" || true
  git -C clients/fryto/ops grep -i "message-item" || true
  ```
- [ ] **Step 5: Commit verification test**
  ```bash
  rtk git -C clients/fryto/ops add apps/web/src/lib/messaging-wiped.test.ts
  rtk git -C clients/fryto/ops commit -m "test(web): verify total eradication of messaging system"
  ```
