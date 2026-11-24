// Allowances for scripts/check-ui.mjs.
//
// Keys are paths relative to apps/web/src (forward slashes), e.g. "components/X.tsx".
// Each entry: { count, reason, issue? }
// - count: exact number of violations the file may keep (integer >= 1).
// - reason: why the violation stays (non-empty).
// - issue: GitHub issue URL. Required for KIT_CLASH and RAW_ELEMENT.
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
  "components/page/ListPage.tsx": {
    count: 1,
    reason:
      "list shell takes a composed toolbar; the kit ListPage lacks clear-all chips, framed variant, count badge, sort keyboard, chip motion and page width",
    issue: "https://github.com/manovaspace/design-system/issues/151",
  },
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
