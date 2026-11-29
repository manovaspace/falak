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
  "components/ActivityChart.tsx": {
    count: 2,
    reason:
      "chart bar height and stack share are computed per bucket at runtime",
  },
};
export const RAW_ELEMENT = {
  "components/ActivityPage.tsx": {
    count: 1,
    reason:
      "transparent row-activation button in a table cell; kit Table has no interactive row",
    issue: "https://github.com/manovaspace/design-system/issues/136",
  },
  "components/CatalogPage.tsx": {
    count: 2,
    reason:
      "transparent row-activation buttons in table cells; kit Table has no interactive row",
    issue: "https://github.com/manovaspace/design-system/issues/136",
  },
  "components/inventory/ItemList.tsx": {
    count: 1,
    reason:
      "transparent row-activation button in a table cell; kit Table has no interactive row",
    issue: "https://github.com/manovaspace/design-system/issues/136",
  },
  "components/inventory/LocationList.tsx": {
    count: 1,
    reason:
      "transparent row-activation button in a table cell; kit Table has no interactive row",
    issue: "https://github.com/manovaspace/design-system/issues/136",
  },
  "components/branding/BrandSettingsPage.tsx": {
    count: 1,
    reason:
      "hidden file input behind the logo upload button; kit has no file-picker trigger",
    issue: "https://github.com/manovaspace/design-system/issues/142",
  },
  "components/CatalogEntryDialog.tsx": {
    count: 3,
    reason:
      "no-logo pressed pill, logo image tile and selectable colour swatch; kit has no selectable pill, image tile or swatch picker",
    issue: "https://github.com/manovaspace/design-system/issues/142",
  },
  "components/ExpenseFile.tsx": {
    count: 1,
    reason: "receipt image tile that opens the lightbox; kit has no image tile",
    issue: "https://github.com/manovaspace/design-system/issues/142",
  },
  "components/HomePage.tsx": {
    count: 2,
    reason:
      "quick-operation tiles on the home dashboard; kit has no action tile",
    issue: "https://github.com/manovaspace/design-system/issues/142",
  },
  "components/wizards/ExpenseWizard.tsx": {
    count: 6,
    reason:
      "two receipt image tiles and four hidden camera/file inputs; kit has no image tile or file-picker trigger",
    issue: "https://github.com/manovaspace/design-system/issues/142",
  },
  "components/wizards/EntityPicker.tsx": {
    count: 1,
    reason:
      "select-like field trigger that opens the picker sheet; kit does not export its field trigger",
    issue: "https://github.com/manovaspace/design-system/issues/144",
  },
  "components/wizards/WizardComponents.tsx": {
    count: 1,
    reason:
      "button trigger for a server-paged location search; ComboboxAsync has no button trigger",
    issue: "https://github.com/manovaspace/design-system/issues/144",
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
  "components/PriceInput.tsx": {
    count: 1,
    reason:
      "local Toman amount input pending kit AmountInput string-digits mode (Slice 1b/1d)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/wizards/EntityPicker.tsx": {
    count: 1,
    reason: "EntityPickerTrigger predates kit PickerTrigger (Slice 1a/1d)",
    issue: "https://github.com/manovaspace/design-system/issues/144",
  },
};
export const FONT_MONO = {
  "components/branding/BrandSettingsPage.tsx": {
    count: 1,
    reason:
      "the user types a hex colour code here; monospace keeps its six digits readable",
  },
};
export const ARBITRARY_PX = {};
export const HEX_COLOR = {
  "lib/branding/palette.ts": {
    count: 7,
    reason:
      "brand palette maths: the default brand colour, white/black/surface anchors for contrast calculation",
  },
  "lib/i18n.tsx": {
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
  "app/(ops)/me/page.tsx": {
    count: 2,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, text-destructive)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "app/(ops)/people/payroll/page.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (min-h-11)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "app/(ops)/people/staff/[id]/page.tsx": {
    count: 7,
    reason:
      "pre-ADR-078 look classes on kit components (page-back, size-11, min-h-11, border-status-warning, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "app/(ops)/people/staff/page.tsx": {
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
  "app/privacy/page.tsx": {
    count: 55,
    reason:
      "pre-ADR-078 look classes on kit components (border-b, border-border, bg-muted, whitespace-normal, …)",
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
  "components/ActivityFilters.tsx": {
    count: 2,
    reason: "pre-ADR-078 look classes on kit components (min-h-11)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/ActivityPage.tsx": {
    count: 68,
    reason:
      "pre-ADR-078 look classes on kit components (cursor-pointer, min-h-11, border-b, border-border, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/AlertsSheet.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (cursor-pointer)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/AppDrawer.tsx": {
    count: 13,
    reason:
      "pre-ADR-078 look classes on kit components (h-auto, min-h-11, rounded-lg, px-1.5, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/AppShell.tsx": {
    count: 30,
    reason:
      "pre-ADR-078 look classes on kit components (text-foreground, shadow-none, hover:bg-muted, px-4, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/AttentionStrip.tsx": {
    count: 2,
    reason:
      "pre-ADR-078 look classes on kit components (cursor-pointer, text-xs)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/CatalogEntryDialog.tsx": {
    count: 38,
    reason:
      "pre-ADR-078 look classes on kit components (h-10, text-sm, rounded-lg, border-border, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/CatalogPage.tsx": {
    count: 16,
    reason:
      "pre-ADR-078 look classes on kit components (border-status-success/20, bg-status-success/15, text-xs, text-success-ink, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/Dialog.tsx": {
    count: 21,
    reason:
      "pre-ADR-078 look classes on kit components (rounded-2xl, border, border-border, bg-card, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/ExpenseFile.tsx": {
    count: 3,
    reason:
      "pre-ADR-078 look classes on kit components (falak-skeleton, size-full, rounded-none)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/ExpenseLightbox.tsx": {
    count: 8,
    reason:
      "pre-ADR-078 look classes on kit components (p-0, border-0, bg-transparent, shadow-none, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/ExpensePaymentProgress.tsx": {
    count: 8,
    reason:
      "pre-ADR-078 look classes on kit components (h-1.5, bg-muted, [&>[data-slot=progress-indicator]]:motion-reduce:transition-none, [&>[data-slot=progress-indicator]]:bg-status-success, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/ExpensePaymentsTimeline.tsx": {
    count: 19,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, touch-target, px-3, text-xs, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/LanguageSettings.tsx": {
    count: 4,
    reason:
      "pre-ADR-078 look classes on kit components (h-auto, min-h-11, [&>button]:min-h-11, [&>button]:min-w-11)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/ListToolbar.tsx": {
    count: 28,
    reason:
      "pre-ADR-078 look classes on kit components (chip-enter, min-h-11, px-0, text-xs, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/LoginPage.tsx": {
    count: 12,
    reason:
      "pre-ADR-078 look classes on kit components (h-11, shadow-none, min-h-11, px-3, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/ModuleUnavailable.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (min-h-11)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/NotAllowed.tsx": {
    count: 2,
    reason: "pre-ADR-078 look classes on kit components (size-7, min-h-11)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/NotTenantMember.tsx": {
    count: 5,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, font-bold, size-7)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/OptionalWheelDatePicker.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (touch-target)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/PaymentSheet.tsx": {
    count: 28,
    reason:
      "pre-ADR-078 look classes on kit components (px-3, text-xs, font-medium, min-h-11, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/PendingAccess.tsx": {
    count: 2,
    reason: "pre-ADR-078 look classes on kit components (min-h-11, font-bold)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/PriceInput.tsx": {
    count: 5,
    reason:
      "pre-ADR-078 look classes on kit components (font-data, tabular-nums, text-start, min-h-11, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/PriceValue.tsx": {
    count: 2,
    reason:
      "pre-ADR-078 look classes on kit components (proportional-nums, tracking-tighter)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/ProfilePage.tsx": {
    count: 8,
    reason:
      "pre-ADR-078 look classes on kit components (h-auto, min-h-11, touch-target, whitespace-normal, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/ReportsPage.tsx": {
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
  "components/SubscriptionNotice.tsx": {
    count: 3,
    reason:
      "pre-ADR-078 look classes on kit components (border-status-warning, bg-status-warning/10, text-foreground)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/TransactionPage.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (transaction-lines)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/VoidPaymentSheet.tsx": {
    count: 14,
    reason:
      "pre-ADR-078 look classes on kit components (bg-destructive, text-white, hover:bg-destructive-hover, p-2.5, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/access-blocked.tsx": {
    count: 7,
    reason:
      "pre-ADR-078 look classes on kit components (size-7, min-h-11, text-destructive, hover:bg-destructive/10, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/auth/InvitePage.tsx": {
    count: 29,
    reason:
      "pre-ADR-078 look classes on kit components (h-12, font-medium, min-h-11, px-3, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/auth/PasswordField.tsx": {
    count: 4,
    reason:
      "pre-ADR-078 look classes on kit components (px-3, font-bold, text-primary, shadow-none)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/branding/BrandPreview.tsx": {
    count: 7,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, px-3, font-semibold, ring-2, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/branding/BrandSettingsPage.tsx": {
    count: 16,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, size-4, font-mono, size-11, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/expenses/ExpenseCategoriesPage.tsx": {
    count: 16,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, cursor-pointer, border-status-success/20, bg-status-success/15, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/expenses/ExpenseCategoryDetailPage.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components ([--page-gutter:0px])",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/expenses/ExpenseDetailView.tsx": {
    count: 13,
    reason:
      "pre-ADR-078 look classes on kit components (text-xs, font-semibold, h-7, px-2, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/expenses/ExpenseEditFields.tsx": {
    count: 4,
    reason:
      "pre-ADR-078 look classes on kit components (h-11, text-sm, resize-y)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/expenses/ExpenseEditView.tsx": {
    count: 18,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, text-xs, px-4, falak-skeleton, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/expenses/ExpenseHistoryView.tsx": {
    count: 16,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, text-xs, falak-skeleton, h-4, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/expenses/ExpenseRevisionView.tsx": {
    count: 14,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, text-xs, px-4, falak-skeleton, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/expenses/ExpenseRow.tsx": {
    count: 3,
    reason:
      "pre-ADR-078 look classes on kit components ([--ui-row-gutter:0.5rem], text-xs, font-semibold)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/expenses/ExpenseRowsSkeleton.tsx": {
    count: 13,
    reason:
      "pre-ADR-078 look classes on kit components ([--ui-row-gutter:0.5rem], falak-skeleton, h-3.5, rounded, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/finance/FinanceAccountsPage.tsx": {
    count: 3,
    reason: "pre-ADR-078 look classes on kit components (min-h-11, text-xs)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/finance/PartyFactsSkeleton.tsx": {
    count: 6,
    reason:
      "pre-ADR-078 look classes on kit components (falak-skeleton, h-3, rounded, h-4)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/finance/PartyRows.tsx": {
    count: 7,
    reason:
      "pre-ADR-078 look classes on kit components ([--ui-row-gutter:0.5rem], falak-skeleton, h-3.5, rounded, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/finance/PartyStatusToggle.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (min-h-11)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/finance/PartySummaryCards.tsx": {
    count: 5,
    reason:
      "pre-ADR-078 look classes on kit components (falak-skeleton, h-24, rounded-xl, min-h-24)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/finance/ProvidersPage.tsx": {
    count: 3,
    reason: "pre-ADR-078 look classes on kit components (min-h-11, text-xs)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/inventory/ItemDetailPage.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (activity-list)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/inventory/ItemList.tsx": {
    count: 39,
    reason:
      "pre-ADR-078 look classes on kit components (border-b, border-border, hover:bg-transparent, h-10, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/inventory/ItemMovementRow.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (cursor-pointer)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/inventory/LocationList.tsx": {
    count: 30,
    reason:
      "pre-ADR-078 look classes on kit components (border-b, border-border, hover:bg-transparent, h-10, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/inventory/StockStatusBadge.tsx": {
    count: 2,
    reason: "pre-ADR-078 look classes on kit components (text-xs, font-medium)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/loading/Skeletons.tsx": {
    count: 71,
    reason:
      "pre-ADR-078 look classes on kit components (hover:bg-transparent, py-3, px-4, falak-skeleton, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/me/AccountActions.tsx": {
    count: 13,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, text-destructive, rounded-2xl, border, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/me/SignInMethods.tsx": {
    count: 8,
    reason:
      "pre-ADR-078 look classes on kit components (h-11, min-h-11, font-bold)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/members/AccountAccessSheet.tsx": {
    count: 21,
    reason:
      "pre-ADR-078 look classes on kit components (h-11, rounded-lg, border-border, bg-card, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/members/InviteMemberDialog.tsx": {
    count: 10,
    reason:
      "pre-ADR-078 look classes on kit components (h-11, text-sm, touch-target, rounded-lg, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/members/MemberActionsSheet.tsx": {
    count: 5,
    reason: "pre-ADR-078 look classes on kit components (touch-target)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/members/MemberListItems.tsx": {
    count: 15,
    reason:
      "pre-ADR-078 look classes on kit components (touch-target, border-b, border-border, last:border-b-0, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/members/MembersPage.tsx": {
    count: 5,
    reason:
      "pre-ADR-078 look classes on kit components (touch-target, border-b, border-border, bg-muted/30, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/members/PendingInvites.tsx": {
    count: 11,
    reason:
      "pre-ADR-078 look classes on kit components (h-4, h-3, touch-target, px-3, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/org-picker.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (min-h-11)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/org-switch-list.tsx": {
    count: 2,
    reason: "pre-ADR-078 look classes on kit components (size-5)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/settings/AuditPage.tsx": {
    count: 42,
    reason:
      "pre-ADR-078 look classes on kit components (border-b, border-border, bg-surface-sunken/40, px-4, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/settings/ModulesSection.tsx": {
    count: 3,
    reason:
      "pre-ADR-078 look classes on kit components (font-normal, min-h-11, h-12)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/settings/PlanPage.tsx": {
    count: 4,
    reason:
      "pre-ADR-078 look classes on kit components (h-12, text-sm, font-semibold, text-foreground)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/settings/RolesPage.tsx": {
    count: 49,
    reason:
      "pre-ADR-078 look classes on kit components (touch-target, border-b, border-border, bg-muted/30, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/ui.tsx": {
    count: 1,
    reason: "pre-ADR-078 look classes on kit components (ps-9)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/wizards/AdjustWizard.tsx": {
    count: 7,
    reason:
      "pre-ADR-078 look classes on kit components (h-10, text-sm, rounded-lg, border-border, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/wizards/EntityPicker.tsx": {
    count: 7,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, search-field)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/wizards/ExpensePartyForms.tsx": {
    count: 6,
    reason:
      "pre-ADR-078 look classes on kit components (min-h-11, text-xs, px-4)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/wizards/ExpenseWizard.tsx": {
    count: 47,
    reason:
      "pre-ADR-078 look classes on kit components (text-xs, px-2.5, py-0.5, bg-status-success/10, …)",
    issue: "https://github.com/manovaspace/falak/issues/438",
  },
  "components/wizards/ItemPicker.tsx": {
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
  "components/wizards/movement/DetailsStep.tsx": {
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
