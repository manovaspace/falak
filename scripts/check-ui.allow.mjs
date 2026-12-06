// Allowances for scripts/check-ui.mjs.
//
// Keys are paths relative to apps/web/src (forward slashes), e.g. "components/X.tsx".
// Each entry: { count, reason, issue? }
// - count: exact number of violations the file may keep (integer >= 1).
// - reason: why the violation stays (non-empty).
// - issue: GitHub issue URL. Required for KIT_CLASH, RAW_ELEMENT, and KIT_LOOK_OVERRIDE.
//
// Allowances only shrink: more violations than count fails the check; fewer
// violations than count fails as "stale allowlist" until count is lowered or
// the entry is removed. arbitrary-font-size has no allowlist.
//
// Entries need a reason and, where required, an issue.

export const INLINE_STYLE = {
  "features/inventory/ActivityChart.tsx": {
    count: 2,
    reason:
      "chart bar height and stack share are computed per bucket at runtime",
  },
};
export const RAW_ELEMENT = {
  "features/inventory/ActivityPage.tsx": {
    count: 1,
    reason:
      "transparent row-activation button in a table cell; kit Table has no interactive row",
    issue: "https://github.com/manovaspace/design-system/issues/136",
  },
  "features/inventory/ItemList.tsx": {
    count: 1,
    reason:
      "transparent row-activation button in a table cell; kit Table has no interactive row",
    issue: "https://github.com/manovaspace/design-system/issues/136",
  },
  "features/inventory/LocationList.tsx": {
    count: 1,
    reason:
      "transparent row-activation button in a table cell; kit Table has no interactive row",
    issue: "https://github.com/manovaspace/design-system/issues/136",
  },
  "features/inventory/CatalogTableRows.tsx": {
    count: 2,
    reason:
      "transparent row-activation buttons in table cells; kit Table has no interactive row",
    issue: "https://github.com/manovaspace/design-system/issues/136",
  },
  "features/inventory/CatalogItemFields.tsx": {
    count: 3,
    reason:
      "no-logo pressed pill, logo image tile and selectable colour swatch; kit has no selectable pill, image tile or swatch picker",
    issue: "https://github.com/manovaspace/design-system/issues/142",
  },
  "features/finance/expenses/ExpenseFile.tsx": {
    count: 1,
    reason: "receipt image tile that opens the lightbox; kit has no image tile",
    issue: "https://github.com/manovaspace/design-system/issues/142",
  },
  "features/inventory/HomePage.tsx": {
    count: 2,
    reason:
      "quick-operation tiles on the home dashboard; kit has no action tile",
    issue: "https://github.com/manovaspace/design-system/issues/142",
  },
  "features/finance/expenses/ExpenseWizardImageStep.tsx": {
    count: 5,
    reason:
      "receipt image tile and four hidden camera/file inputs; kit has no image tile or file-picker trigger",
    issue: "https://github.com/manovaspace/design-system/issues/142",
  },
  "features/finance/expenses/ExpenseWizardFieldsStep.tsx": {
    count: 1,
    reason:
      "receipt image tile in the attached-expense banner; kit has no image tile",
    issue: "https://github.com/manovaspace/design-system/issues/142",
  },
  "components/wizards/WizardComponents.tsx": {
    count: 1,
    reason:
      "button trigger for a server-paged location search; ComboboxAsync has no button trigger",
    issue: "https://github.com/manovaspace/design-system/issues/144",
  },
  "features/org/branding/BrandFields.tsx": {
    count: 1,
    reason:
      "hidden file input behind the logo upload button; kit has no file-picker trigger",
    issue: "https://github.com/manovaspace/design-system/issues/142",
  },
};
export const KIT_CLASH = {
  "components/Sheet.tsx": {
    count: 1,
    reason:
      "responsive sheet (modal/drawer/bottom/full, pinned footer, localized close, focus restore) the kit Sheet does not provide",
    issue: "https://github.com/manovaspace/design-system/issues/138",
  },
  "components/Dialog.tsx": {
    count: 1,
    reason:
      "promise confirm with warning tone, icon tile and focus restore the kit ConfirmDialog does not provide",
    issue: "https://github.com/manovaspace/design-system/issues/140",
  },
};
export const FONT_MONO = {
  "features/org/branding/BrandFields.tsx": {
    count: 1,
    reason:
      "the user types a hex colour code here; monospace keeps its six digits readable",
  },
};
export const ARBITRARY_PX = {};
export const HEX_COLOR = {
  "lib/branding/palette.ts": {
    count: 3,
    reason:
      "brand palette maths: the default brand colour and white/near-black anchors for contrast calculation",
  },
  "lib/i18n/copy/org.ts": {
    count: 2,
    reason:
      "the example hex code shown in the invalid-colour message (fa and en)",
  },
};

// Mirror of biome.json overrides[].linter.rules.nursery.noTailwindArbitraryValue.options.allowedClasses.
// biome.json cannot hold comments, so the reasons live here. The key sets must be identical:
// check-ui.mjs fails when they differ. To sync: add or remove the class in biome.json and here.
export const BIOME_ARBITRARY_ALLOWED = {
  "bottom-[calc(3.5rem+env(safe-area-inset-bottom,0px))]":
    "safe-area: notch and home-indicator inset has no Tailwind utility",
  "pb-[calc(2.5rem+env(safe-area-inset-bottom,0px))]":
    "safe-area: notch and home-indicator inset has no Tailwind utility",
  "pb-[calc(4.5rem+env(safe-area-inset-bottom,0px))]":
    "safe-area: notch and home-indicator inset has no Tailwind utility",
  "pb-[env(safe-area-inset-bottom,0px)]":
    "safe-area: notch and home-indicator inset has no Tailwind utility",
  "pb-[max(0.75rem,env(safe-area-inset-bottom))]":
    "safe-area: notch and home-indicator inset has no Tailwind utility",
  "pt-[calc(3.75rem+env(safe-area-inset-top,0px))]":
    "safe-area: notch and home-indicator inset has no Tailwind utility",
  "[--entity-browser-sticky-top:calc(3.75rem+env(safe-area-inset-top,0px))]":
    "safe-area: notch and home-indicator inset has no Tailwind utility",
  "w-[var(--radix-popover-trigger-width)]":
    "Radix var: popover width must match its trigger, set at runtime by Radix",
  "[--entity-browser-sticky-top:4.5625rem]":
    "kit CSS-variable hook (no prop yet); typed props requested in manovaspace/design-system#147",
  "[--fab-bottom-offset:4rem]":
    "kit CSS-variable hook (no prop yet); typed props requested in manovaspace/design-system#147",
  "[--fab-bottom-offset:0px]":
    "kit CSS-variable hook (no prop yet); typed props requested in manovaspace/design-system#147",
  "[--page-gutter:0px]":
    "kit CSS-variable hook (no prop yet); typed props requested in manovaspace/design-system#147",
  "[--ui-row-gutter:0.5rem]":
    "kit CSS-variable hook (no prop yet); typed props requested in manovaspace/design-system#147",
  "[--tw-enter-scale:1]":
    "tw-animate-css hook: drops the zoom-in under motion-reduce",
  "max-h-[70vh]":
    "overlay viewport cap: a fraction of the viewport height has no Tailwind scale step",
  "max-h-[75vh]":
    "overlay viewport cap: a fraction of the viewport height has no Tailwind scale step",
  "max-h-[80dvh]":
    "overlay viewport cap: a fraction of the viewport height has no Tailwind scale step",
  "max-h-[85dvh]":
    "overlay viewport cap: a fraction of the viewport height has no Tailwind scale step",
  "h-[min(100dvh,52rem)]":
    "overlay viewport cap: a fraction of the viewport height has no Tailwind scale step",
};

export const KIT_LOOK_OVERRIDE = {
  "shell/MeScreen.tsx": {
    count: 2,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, text-destructive)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/people/EmployeePage.tsx": {
    count: 2,
    reason: "pre-ADR-078 look classes on kit components (page-back, size-11)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/people/EmployeeKpiSection.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (min-h-11)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/people/EmployeePaySection.tsx": {
    count: 4,
    reason:
      "pre-ADR-078 look classes on kit components (border-status-warning, bg-status-warning/10, font-semibold, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/people/StaffPage.tsx": {
    count: 3,
    reason:
      "pre-ADR-078 look classes on kit components (touch-target, cursor-pointer, font-semibold)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "app/falak-home/page.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (size-7)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "app/global-error.tsx": {
    count: 2,
    reason: "pre-ADR-078 look classes on kit components (min-h-11)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "app/not-found.tsx": {
    count: 2,
    reason: "pre-ADR-078 look classes on kit components (min-h-11)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "app/tenant-not-found/page.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (size-7)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "app/tenant-unavailable/page.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (size-7)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/inventory/ActivityOptionPager.tsx": {
    count: 2,
    reason: "pre-ADR-078 look classes on kit components (min-h-11)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/inventory/ActivityPage.tsx": {
    count: 2,
    reason:
      "header TableRow bg-surface-sunken/40 (no kit header-row variant) and interactive body TableRow cursor-pointer (kit Table has no interactive row)",
    issue: "https://github.com/manovaspace/design-system/issues/136",
  },
  "features/inventory/activity/ActivityRow.tsx": {
    count: 2,
    reason: "pre-ADR-078 look classes on kit components (cursor-pointer)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "shell/AlertsSheet.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (cursor-pointer)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "shell/AppDrawer.tsx": {
    count: 13,
    reason:
      "pre-ADR-078 look classes on kit components (h-auto, min-h-11, rounded-lg, px-1.5, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "shell/AppShell.tsx": {
    count: 8,
    reason:
      "Avatar trigger rounded-full (no circular icon-button shape), Avatar size-9 (no 36px size step), AvatarFallback primary tint (bg-primary/10 font-semibold text-primary; no primary-tint variant), and logout ghost Button destructive tone (text-destructive hover:bg-destructive/10 hover:text-destructive; no ghost-destructive variant)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/AttentionStrip.tsx": {
    count: 2,
    reason:
      "pre-ADR-078 look classes on kit components (cursor-pointer, text-xs)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/inventory/CatalogItemFields.tsx": {
    count: 2,
    reason:
      "SelectContent max-h-60 (no maxHeight prop on kit SelectContent) and SearchInput search-field (4rem tall product search box, migrates in wave 1.5)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/inventory/CatalogLocationFields.tsx": {
    count: 6,
    reason:
      "pre-ADR-078 look classes on kit components (h-10, text-sm, rounded-lg, border-border, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/inventory/CatalogReasonFields.tsx": {
    count: 6,
    reason:
      "pre-ADR-078 look classes on kit components (h-10, text-sm, rounded-lg, border-border, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/inventory/CatalogTableRows.tsx": {
    count: 5,
    reason:
      "pre-ADR-078 look classes on kit components (text-center, text-muted-foreground on TableCell)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/inventory/CatalogMobileList.tsx": {
    count: 2,
    reason:
      "pre-ADR-078 look classes on kit components (cursor-pointer, [--page-gutter:0px] on RowList)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/inventory/CatalogTableHeader.tsx": {
    count: 4,
    reason:
      "pre-ADR-078 look classes on kit components (border-b, border-border, bg-surface-sunken/40, w-28, text-center, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/inventory/StatusBadge.tsx": {
    count: 5,
    reason:
      "pre-ADR-078 look classes on kit components (border-status-success/20, bg-status-success/15, text-xs, text-success-ink)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/Dialog.tsx": {
    count: 21,
    reason:
      "pre-ADR-078 look classes on kit components (rounded-2xl, border, border-border, bg-card, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/finance/expenses/ExpenseFile.tsx": {
    count: 2,
    reason:
      "pre-ADR-078 look classes on kit components (falak-skeleton, size-full, rounded-none)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/finance/expenses/ExpenseLightbox.tsx": {
    count: 8,
    reason:
      "pre-ADR-078 look classes on kit components (p-0, border-0, bg-transparent, shadow-none, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/finance/expenses/ExpensePaymentProgress.tsx": {
    count: 8,
    reason:
      "pre-ADR-078 look classes on kit components (h-1.5, bg-muted, [&>[data-slot=progress-indicator]]:motion-reduce:transition-none, [&>[data-slot=progress-indicator]]:bg-status-success, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/finance/expenses/ExpensePaymentsTimeline.tsx": {
    count: 3,
    reason:
      "retry Button keeps min-h-11 touch-target for components/touch-targets.test.tsx source check; void Button keeps min-h-11 for expense-touch-targets.test.tsx classList check (Button size=touch sets h-11, not min-h-11)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/LanguageSettings.tsx": {
    count: 4,
    reason:
      "pre-ADR-078 look classes on kit components (h-auto, min-h-11, [&>button]:min-h-11, [&>button]:min-w-11)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/ListToolbar.tsx": {
    count: 13,
    reason:
      "clear-all Button px-0 + hover:bg-transparent (no unpadded inline-text touch variant) and filter chip Button h-auto/rounded-full/border/border-border/bg-card/px-2.5/py-1/hover:bg-muted + 44px before: hit-area expansion (kit has no removable FilterChip or pill+hit-area Button props)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/LoginPage.tsx": {
    count: 4,
    reason:
      "pre-ADR-078 look classes on kit components (h-11, shadow-none, min-h-11, px-3, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/auth/login/LoginForm.tsx": {
    count: 4,
    reason:
      "pre-ADR-078 look classes on kit components (h-11, shadow-none, h-12, font-bold), moved out of components/LoginPage.tsx",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/auth/login/LoginMethods.tsx": {
    count: 4,
    reason:
      "pre-ADR-078 look classes on kit components (h-12, size-5), moved out of components/LoginPage.tsx",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "shell/ModuleUnavailable.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (min-h-11)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/NotAllowed.tsx": {
    count: 2,
    reason: "pre-ADR-078 look classes on kit components (size-7, min-h-11)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "shell/NotTenantMember.tsx": {
    count: 5,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, font-bold, size-7)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "shell/PendingAccess.tsx": {
    count: 2,
    reason: "pre-ADR-078 look classes on kit components (min-h-11, font-bold)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/PriceValue.tsx": {
    count: 2,
    reason:
      "pre-ADR-078 look classes on kit components (proportional-nums, tracking-tighter)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/me/ProfilePage.tsx": {
    count: 8,
    reason:
      "pre-ADR-078 look classes on kit components (h-auto, min-h-11, touch-target, whitespace-normal, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/inventory/ReportsPage.tsx": {
    count: 2,
    reason:
      "pre-ADR-078 look classes on kit components (h-auto, [&_button]:min-h-11)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/Sheet.tsx": {
    count: 17,
    reason:
      "pre-ADR-078 look classes on kit components (h-[min(100dvh,52rem)], p-0, max-md:h-dvh, max-h-[85dvh], …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "shell/SubscriptionNotice.tsx": {
    count: 3,
    reason:
      "pre-ADR-078 look classes on kit components (border-status-warning, bg-status-warning/10, text-foreground)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/inventory/TransactionPage.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (transaction-lines)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "shell/access-blocked.tsx": {
    count: 7,
    reason:
      "pre-ADR-078 look classes on kit components (size-7, min-h-11, text-destructive, hover:bg-destructive/10, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/auth/InvitePage.tsx": {
    count: 9,
    reason:
      "pre-ADR-078 look classes on kit components (h-12, font-medium, min-h-11, px-3, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/auth/invite/InviteAcceptStep.tsx": {
    count: 3,
    reason:
      "pre-ADR-078 look classes on kit components (h-12, font-medium, min-h-11, px-3, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/auth/invite/InviteCreateStep.tsx": {
    count: 4,
    reason:
      "pre-ADR-078 look classes on kit components (h-12, font-medium, min-h-11, px-3, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/auth/invite/InviteEntryStep.tsx": {
    count: 2,
    reason:
      "pre-ADR-078 look classes on kit components (h-12, font-medium, min-h-11, px-3, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/auth/invite/InviteGoogleAction.tsx": {
    count: 2,
    reason:
      "pre-ADR-078 look classes on kit components (h-12, font-medium, min-h-11, px-3, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/auth/invite/InvitePreviewStates.tsx": {
    count: 7,
    reason:
      "pre-ADR-078 look classes on kit components (h-12, font-medium, min-h-11, px-3, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/auth/invite/InviteSignInStep.tsx": {
    count: 2,
    reason:
      "pre-ADR-078 look classes on kit components (h-12, font-medium, min-h-11, px-3, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/org/branding/BrandPreview.tsx": {
    count: 7,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, px-3, font-semibold, ring-2, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/org/branding/BrandSettingsPage.tsx": {
    count: 5,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, size-4, font-mono, size-11, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/org/branding/BrandFields.tsx": {
    count: 8,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, size-4, font-mono, size-11, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/finance/expenses/ExpenseDetailAttachment.tsx": {
    count: 6,
    reason:
      "pre-ADR-078 look classes on kit components (h-7, px-2, text-xs, gap-1, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/finance/expenses/ExpenseDetailView.tsx": {
    count: 4,
    reason:
      "pre-ADR-078 look classes on kit components (text-xs, font-semibold, h-7, px-2, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/finance/expenses/ExpenseHistoryView.tsx": {
    count: 12,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, text-xs, falak-skeleton, h-4, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/finance/expenses/ExpenseRevisionView.tsx": {
    count: 11,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, text-xs, px-4, falak-skeleton, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/finance/expenses/ExpenseRow.tsx": {
    count: 3,
    reason:
      "pre-ADR-078 look classes on kit components ([--ui-row-gutter:0.5rem], text-xs, font-semibold)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/finance/expenses/ExpenseRowsSkeleton.tsx": {
    count: 9,
    reason:
      "pre-ADR-078 look classes on kit components ([--ui-row-gutter:0.5rem], falak-skeleton, h-3.5, rounded, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/finance/PartyFactsSkeleton.tsx": {
    count: 4,
    reason:
      "pre-ADR-078 look classes on kit components (falak-skeleton, h-3, rounded, h-4)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/finance/PartyRows.tsx": {
    count: 5,
    reason:
      "pre-ADR-078 look classes on kit components ([--ui-row-gutter:0.5rem], falak-skeleton, h-3.5, rounded, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/finance/PartyStatusToggle.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (min-h-11)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/finance/PartySummaryCards.tsx": {
    count: 4,
    reason:
      "pre-ADR-078 look classes on kit components (falak-skeleton, h-24, rounded-xl, min-h-24)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/finance/ProvidersPage.tsx": {
    count: 3,
    reason: "pre-ADR-078 look classes on kit components (min-h-11, text-xs)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/inventory/ItemDetailPage.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (activity-list)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/inventory/ItemList.tsx": {
    count: 5,
    reason:
      "header TableRow hover:bg-transparent + border-border (kit TableRow lacks border-border/static variant), interactive body TableRow cursor-pointer + border-border (kit Table has no interactive row) and h-13 (no row-density prop; asserted by InventoryPage.test.ts)",
    issue: "https://github.com/manovaspace/design-system/issues/136",
  },
  "features/inventory/ItemMovementRow.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (cursor-pointer)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/inventory/LocationList.tsx": {
    count: 4,
    reason:
      "header TableRow hover:bg-transparent + border-border (kit TableRow lacks border-border/static variant) and interactive body TableRow cursor-pointer + border-border (kit Table has no interactive row)",
    issue: "https://github.com/manovaspace/design-system/issues/136",
  },
  "features/inventory/StockStatusBadge.tsx": {
    count: 2,
    reason: "pre-ADR-078 look classes on kit components (text-xs, font-medium)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/loading/Skeletons.tsx": {
    count: 2,
    reason:
      "TableRow hover:bg-transparent (no static/loading TableRow variant, design-system#136) and Row [--ui-row-gutter:0.5rem] (no Row gutter prop, design-system#147)",
    issue: "https://github.com/manovaspace/design-system/issues/147",
  },
  "features/me/AccountActions.tsx": {
    count: 4,
    reason:
      "Button variant='outline' text-destructive (no outline-destructive variant) and AlertDialogAction bg-destructive text-white hover:bg-destructive-hover (no destructive variant on AlertDialogAction)",
    issue: "https://github.com/manovaspace/falak/issues/1035",
  },
  "features/me/SignInMethods.tsx": {
    count: 5,
    reason:
      "pre-ADR-078 look classes on kit components (h-11, min-h-11, font-bold)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/me/PasswordSheet.tsx": {
    count: 3,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, font-bold, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/org/members/AccountAccessSheet.tsx": {
    count: 7,
    reason:
      "touch-target on 3 Buttons (kept until Wave 1.5 touch-target* retirement), revoke Button px-3 text-xs text-destructive (no compact touch size or outline-destructive variant), and SelectContent max-h-60 (no maxHeight prop on kit SelectContent)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/org/members/ScopePicker.tsx": {
    count: 7,
    reason:
      "pre-ADR-078 look classes on kit components (h-11, rounded-lg, border-border, bg-card, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/org/members/InviteMemberDialog.tsx": {
    count: 6,
    reason:
      "pre-ADR-078 look classes on kit components (h-11, text-sm, rounded-lg, border-border, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/org/members/MemberActionsSheet.tsx": {
    count: 5,
    reason: "pre-ADR-078 look classes on kit components (touch-target)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/org/members/MemberListTable.tsx": {
    count: 5,
    reason:
      "pre-ADR-078 look classes on kit components (touch-target, border-b, border-border, bg-muted/30, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/org/members/MemberListItems.tsx": {
    count: 2,
    reason:
      "kit gaps: Button lacks responsive below-lg touch-target variant (also asserted by touch-targets.test.tsx); TableRow sets border-b without border-border",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/org/members/PendingInvites.tsx": {
    count: 11,
    reason:
      "pre-ADR-078 look classes on kit components (h-4, h-3, touch-target, px-3, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "shell/org-picker.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (min-h-11)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "shell/org-switch-list.tsx": {
    count: 2,
    reason: "pre-ADR-078 look classes on kit components (size-5)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/org/settings/AuditPage.tsx": {
    count: 1,
    reason: "header TableRow bg-surface-sunken/40 (no kit header-row variant)",
    issue: "https://github.com/manovaspace/design-system/issues/136",
  },
  "features/org/settings/ModulesSection.tsx": {
    count: 3,
    reason:
      "pre-ADR-078 look classes on kit components (font-normal, min-h-11, h-12)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/org/settings/PlanPage.tsx": {
    count: 4,
    reason:
      "pre-ADR-078 look classes on kit components (h-12, text-sm, font-semibold, text-foreground)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/org/settings/RolesPage.tsx": {
    count: 4,
    reason:
      "header TableRow bg-muted/30 (no kit header-row variant, design-system#136); mobile edit/delete Button px-2.5 and text-destructive (no compact touch size or outline-destructive variant)",
    issue: "https://github.com/manovaspace/design-system/issues/136",
  },
  "features/org/settings/RoleEditor.tsx": {
    count: 2,
    reason:
      "pre-ADR-078 look classes on kit components (touch-target) in the editor footer, moved from RolesPage.tsx",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/inventory/wizards/AdjustWizard.tsx": {
    count: 7,
    reason:
      "pre-ADR-078 look classes on kit components (h-10, text-sm, rounded-lg, border-border, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/wizards/EntityPicker.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (search-field)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/inventory/wizards/ItemPicker.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (selection-list)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/wizards/WizardComponents.tsx": {
    count: 8,
    reason:
      "pre-ADR-078 look classes on kit components (search-field, p-2, rounded-xl, border, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "features/inventory/wizards/movement/DetailsStep.tsx": {
    count: 12,
    reason:
      "pre-ADR-078 look classes on kit components (allocation-label, h-10, text-sm, rounded-lg, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "lib/list/list-results.tsx": {
    count: 9,
    reason:
      "pre-ADR-078 look classes on kit components (size-5, text-muted-foreground, min-h-11, size-11, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
};
