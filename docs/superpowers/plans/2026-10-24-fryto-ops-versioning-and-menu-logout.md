# Fryto Ops Versioning and Menu Logout Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement non-WebSocket system versioning (update detection, system diagnostic dialog, update toast) via shared `@orbit/versioning` and relocate the logout action to the bottom of the navigation menu drawer and desktop rail in Fryto Ops.

**Architecture:**
1. Extend the shared `@orbit/versioning` workspace package with non-WebSocket update detection (`useAppVersionUpdate` hook using window-focus and periodic polling against `/api/v1/meta/version`) and a floating update banner (`AppVersionToast`).
2. Link `@orbit/versioning` to `clients/fryto/ops` via bun workspaces (`../../../orbit/orbit-frontend/packages/versioning`).
3. Update `MenuSheet` (mobile navigation sheet) and `AppShell` (desktop `NavRail`) to mount the logout button in their footer/bottom section alongside `<SystemVersion />`, matching the Abshodeh reference design.
4. Mount `<AppVersionToast />` inside `FrytoApp` to politely notify operators when a new deployment is detected.

**Tech Stack:** Next.js 16 (App Router), React 19, TypeScript, Bun, `@orbit/versioning`, `@manovaspace/ui`, `@manovaspace/tokens`, Tailwind CSS v4.

## Global Constraints

- Zero raw inline styles or hex codes: use Tailwind semantic tokens (`bg-card`, `border-border`, `text-foreground`, `text-destructive`).
- Import UI components from `@manovaspace/ui` or `@orbit/versioning`.
- Bilingual Persian/English consistency: use `t("logout")` ("خروج از حساب" / "Sign out").
- Pure REST / HTTP polling fallback only: do not add WebSocket connections for version checks in Fryto Ops.
- Follow ADR-026 branch and delivery practices.

---

### Task 1: Add `useAppVersionUpdate` Hook to `@orbit/versioning`

**Files:**
- Create: `orbit/orbit-frontend/packages/versioning/src/use-app-version-update.ts`
- Modify: `orbit/orbit-frontend/packages/versioning/src/types.ts`
- Modify: `orbit/orbit-frontend/packages/versioning/src/react/index.ts`
- Modify: `orbit/orbit-frontend/packages/versioning/src/index.ts`
- Test: `orbit/orbit-frontend/packages/versioning/tests/use-app-version-update.spec.ts`

**Interfaces:**
- Consumes: `resolveWebVersionIdentity()`, `fetchApiVersion()`, `WebVersionIdentity`, `ApiVersionMetadata`
- Produces:
  ```ts
  export interface UseAppVersionUpdateOptions {
    apiEndpoint?: string;
    pollIntervalMs?: number; // default 10 * 60 * 1000
    staleTimeMs?: number; // default 2 * 60 * 1000
    packageVersion?: string;
    storageKey?: string; // default "orbit.dismissed_update_build_id"
    enabled?: boolean; // default true
  }

  export interface UseAppVersionUpdateResult {
    isUpdateAvailable: boolean;
    currentVersion: string;
    currentBuildId: string;
    newVersion: string | null;
    newBuildId: string | null;
    newBuiltAt: string | null;
    isDismissed: boolean;
    reloadApp: () => void;
    dismissUpdate: () => void;
    notifyRemoteBuildId: (buildId: string, version?: string, builtAt?: string) => void;
  }
  ```

- [ ] **Step 1: Write the failing unit tests for `useAppVersionUpdate`**

```ts
// orbit/orbit-frontend/packages/versioning/tests/use-app-version-update.spec.ts
import { describe, expect, it } from "bun:test";
import { resolveUpdateAvailable } from "../src/use-app-version-update";

describe("resolveUpdateAvailable", () => {
  it("returns false if remote buildId matches local buildId", () => {
    expect(
      resolveUpdateAvailable({
        localBuildId: "build-123",
        localEnvironment: "production",
        remoteBuildId: "build-123",
      }),
    ).toBe(false);
  });

  it("returns false if local build is development local", () => {
    expect(
      resolveUpdateAvailable({
        localBuildId: "local",
        localEnvironment: "development",
        remoteBuildId: "build-456",
      }),
    ).toBe(false);
  });

  it("returns true if remote buildId differs from local buildId", () => {
    expect(
      resolveUpdateAvailable({
        localBuildId: "build-123",
        localEnvironment: "production",
        remoteBuildId: "build-456",
      }),
    ).toBe(true);
  });
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `bun test --cwd /home/opmc/Dev/Manova/orbit/orbit-frontend/packages/versioning tests/use-app-version-update.spec.ts`
Expected: FAIL due to missing `resolveUpdateAvailable`.

- [ ] **Step 3: Implement `useAppVersionUpdate` and helper functions**

In `orbit/orbit-frontend/packages/versioning/src/use-app-version-update.ts`:
- Implement `resolveUpdateAvailable({ localBuildId, localEnvironment, remoteBuildId })`.
- Implement `useAppVersionUpdate(options?: UseAppVersionUpdateOptions): UseAppVersionUpdateResult` with:
  - `window.addEventListener("focus", check)`
  - `setInterval(check, pollIntervalMs)`
  - Storage persistence for `dismissedBuildId` in `sessionStorage`
  - `reloadApp()` calling `window.location.reload()`
  - `notifyRemoteBuildId()` allowing external callers (e.g. response header inspectors) to feed build IDs.
- Export in `src/react/index.ts` and `src/index.ts`.

- [ ] **Step 4: Run test to verify it passes**

Run: `bun test --cwd /home/opmc/Dev/Manova/orbit/orbit-frontend/packages/versioning tests/use-app-version-update.spec.ts`
Expected: PASS.

- [ ] **Step 5: Build package to ensure dist files generate cleanly**

Run: `bun run --cwd /home/opmc/Dev/Manova/orbit/orbit-frontend/packages/versioning build`
Expected: PASS with ESM, CJS, and DTS output.

---

### Task 2: Add `AppVersionToast` Component to `@orbit/versioning`

**Files:**
- Create: `orbit/orbit-frontend/packages/versioning/src/components/app-version-toast.tsx`
- Modify: `orbit/orbit-frontend/packages/versioning/src/react/index.ts`
- Modify: `orbit/orbit-frontend/packages/versioning/src/index.ts`
- Test: `orbit/orbit-frontend/packages/versioning/tests/app-version-toast.spec.ts`

**Interfaces:**
- Consumes: `useAppVersionUpdate()`, `@manovaspace/ui` (`Button`)
- Produces:
  ```ts
  export interface AppVersionToastProps {
    apiEndpoint?: string;
    pollIntervalMs?: number;
    packageVersion?: string;
    locale?: "fa" | "en" | string;
    labels?: {
      updateAvailable?: string;
      reloadNow?: string;
      dismiss?: string;
      versionLabel?: string;
    };
    className?: string;
  }
  ```

- [ ] **Step 1: Write unit tests for `AppVersionToast` format and export**

```ts
// orbit/orbit-frontend/packages/versioning/tests/app-version-toast.spec.ts
import { describe, expect, it } from "bun:test";
import { formatToastVersionLabel } from "../src/components/app-version-toast";

describe("formatToastVersionLabel", () => {
  it("formats version for Persian locale", () => {
    const label = formatToastVersionLabel("1.2.0", "fa");
    expect(label).toContain("۱.۲.۰");
  });

  it("formats version for English locale", () => {
    const label = formatToastVersionLabel("1.2.0", "en");
    expect(label).toContain("1.2.0");
  });
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `bun test --cwd /home/opmc/Dev/Manova/orbit/orbit-frontend/packages/versioning tests/app-version-toast.spec.ts`
Expected: FAIL.

- [ ] **Step 3: Implement `AppVersionToast`**

In `orbit/orbit-frontend/packages/versioning/src/components/app-version-toast.tsx`:
- Render fixed toast in bottom corner:
  `fixed bottom-6 start-6 z-50 flex max-w-md flex-col gap-3 rounded-2xl border border-border bg-card p-4 text-card-foreground shadow-2xl sm:flex-row sm:items-center animate-in fade-in slide-in-from-bottom-4 duration-200 motion-reduce:animate-none`
- Support Persian default labels:
  - `updateAvailable`: "بروزرسانی جدید در دسترس است"
  - `reloadNow`: "بارگذاری مجدد"
  - `dismiss`: "بعداً"
- When `locale === "en"`:
  - `updateAvailable`: "A new version is available"
  - `reloadNow`: "Reload now"
  - `dismiss`: "Later"
- Export in `src/react/index.ts` and `src/index.ts`.

- [ ] **Step 4: Run tests and rebuild `@orbit/versioning`**

Run: `bun test --cwd /home/opmc/Dev/Manova/orbit/orbit-frontend/packages/versioning`
Run: `bun run --cwd /home/opmc/Dev/Manova/orbit/orbit-frontend/packages/versioning build`
Expected: All tests pass and build succeeds.

---

### Task 3: Link `@orbit/versioning` into Fryto Ops Workspace

**Files:**
- Modify: `clients/fryto/ops/package.json`
- Modify: `clients/fryto/ops/apps/web/package.json`
- Modify: `clients/fryto/ops/apps/web/next.config.ts`

- [ ] **Step 1: Add workspace link to `clients/fryto/ops/package.json`**

In `clients/fryto/ops/package.json`, add `"../../../orbit/orbit-frontend/packages/versioning"` to `workspaces.packages`:
```json
  "workspaces": {
    "packages": [
      "apps/*",
      "packages/*",
      "../../../orbit/orbit-frontend/packages/versioning"
    ],
```

- [ ] **Step 2: Add `@orbit/versioning` to `clients/fryto/ops/apps/web/package.json`**

In `clients/fryto/ops/apps/web/package.json`, add:
```json
  "dependencies": {
    "@orbit/versioning": "*",
    ...
```

- [ ] **Step 3: Add `@orbit/versioning` to `transpilePackages` in `clients/fryto/ops/apps/web/next.config.ts`**

```ts
  transpilePackages: ["@manovaspace/ui", "@manovaspace/tokens", "@orbit/versioning"],
```

- [ ] **Step 4: Run `bun install` and verify package resolution**

Run: `bun install --cwd /home/opmc/Dev/Manova/clients/fryto/ops`
Run: `bun run --filter @fryto/ops-web typecheck`
Expected: Clean resolution with zero type errors.

---

### Task 4: Add Logout Action and `SystemVersion` to `MenuSheet` (Mobile Drawer)

**Files:**
- Modify: `clients/fryto/ops/apps/web/src/components/Icon.tsx`
- Modify: `clients/fryto/ops/apps/web/src/components/MenuSheet.tsx`
- Test: `clients/fryto/ops/apps/web/src/components/MenuSheet.test.ts`

- [ ] **Step 1: Add `logout` icon to `Icon.tsx`**

In `clients/fryto/ops/apps/web/src/components/Icon.tsx`:
Add `"logout"` to `IconName` union:
```tsx
  | "logout"
```
And add SVG path for door with outgoing arrow:
```tsx
  logout: (
    <>
      <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4" />
      <polyline points="16 17 21 12 16 7" />
      <line x1="21" y1="12" x2="9" y2="12" />
    </>
  ),
```

- [ ] **Step 2: Update `MenuSheet.test.ts` with test for logout and footer**

Add tests checking that `MenuSheet` renders the logout button in footer when `onLogout` is provided and handles click.

- [ ] **Step 3: Run `MenuSheet.test.ts` to verify it fails**

Run: `bun test --cwd /home/opmc/Dev/Manova/clients/fryto/ops apps/web/src/components/MenuSheet.test.ts`
Expected: FAIL.

- [ ] **Step 4: Update `MenuSheet.tsx`**

In `clients/fryto/ops/apps/web/src/components/MenuSheet.tsx`:
1. Import `Button` from `@manovaspace/ui`.
2. Import `SystemVersion` from `@orbit/versioning`.
3. Add `onLogout?: () => void` to `MenuSheetProps`.
4. Supply `footer` prop to `NavMobileSheet`:
```tsx
    <NavMobileSheet
      open={open}
      onOpenChange={onOpenChange}
      title={t("menu")}
      className="bg-[var(--surface)] text-[var(--ink)]"
      footer={
        <div className="w-full space-y-3">
          {onLogout && (
            <Button
              type="button"
              variant="outline"
              className="w-full gap-2 text-destructive hover:bg-destructive/10 hover:text-destructive"
              onClick={() => {
                onOpenChange(false);
                onLogout();
              }}
            >
              <Icon name="logout" />
              <span>{t("logout")}</span>
            </Button>
          )}
          <SystemVersion
            placement="inline"
            locale={locale === "fa" ? "fa-IR" : "en-US"}
            packageVersion="0.1.0"
          />
        </div>
      }
    >
```

- [ ] **Step 5: Run `MenuSheet.test.ts` to verify it passes**

Run: `bun test --cwd /home/opmc/Dev/Manova/clients/fryto/ops apps/web/src/components/MenuSheet.test.ts`
Expected: PASS.

---

### Task 5: Add Logout Action and `SystemVersion` to `AppShell` (Desktop NavRail)

**Files:**
- Modify: `clients/fryto/ops/apps/web/src/components/AppShell.tsx`
- Test: `clients/fryto/ops/apps/web/src/components/AppShell.test.ts`

- [ ] **Step 1: Write test in `AppShell.test.ts` for `onLogout` prop and footer elements**

Verify `AppShell` accepts `onLogout` callback and passes it to `MenuSheet`.

- [ ] **Step 2: Update `AppShell.tsx`**

In `clients/fryto/ops/apps/web/src/components/AppShell.tsx`:
1. Import `SystemVersion` from `@orbit/versioning`.
2. Add `onLogout?: () => void` to `AppShellProps`.
3. Pass `onLogout={onLogout}` to `<MenuSheet ... />`.
4. In `NavRail` `footer`:
   - Keep user profile button and language toggle.
   - Add logout button with `Icon name="logout"` and `t("logout")`.
   - Add `<SystemVersion placement="rail" locale={locale === "fa" ? "fa-IR" : "en-US"} packageVersion="0.1.0" />`.

- [ ] **Step 3: Run `AppShell.test.ts` to verify it passes**

Run: `bun test --cwd /home/opmc/Dev/Manova/clients/fryto/ops apps/web/src/components/AppShell.test.ts`
Expected: PASS.

---

### Task 6: Wire `onLogout` and `<AppVersionToast />` in Fryto Ops App

**Files:**
- Modify: `clients/fryto/ops/apps/web/src/app/page.tsx`

- [ ] **Step 1: Import `AppVersionToast` and pass `onLogout` in `page.tsx`**

In `clients/fryto/ops/apps/web/src/app/page.tsx`:
1. Import `AppVersionToast` from `@orbit/versioning`.
2. In `<AppShell>` invocation (line 183): pass `onLogout={logout}`.
3. At the bottom of `FrytoApp`: mount `<AppVersionToast locale={locale} />`.

- [ ] **Step 2: Run all tests in Fryto Ops**

Run: `bun test --cwd /home/opmc/Dev/Manova/clients/fryto/ops`
Expected: PASS for all test suites.

---

### Task 7: Full Verification Suite

**Commands:**
- `bun test --cwd /home/opmc/Dev/Manova/orbit/orbit-frontend/packages/versioning`
- `bun run --cwd /home/opmc/Dev/Manova/orbit/orbit-frontend/packages/versioning build`
- `bun test --cwd /home/opmc/Dev/Manova/clients/fryto/ops`
- `bun run --cwd /home/opmc/Dev/Manova/clients/fryto/ops lint`
- `bun run --cwd /home/opmc/Dev/Manova/clients/fryto/ops typecheck`

- [ ] **Step 1: Execute all verification commands**
- [ ] **Step 2: Confirm zero regressions and clean typecheck**
