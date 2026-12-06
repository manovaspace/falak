# Kit look overrides

Plan 004, wave 2. A look override is a `className` on a kit component that changes how the kit draws it.
`check:ui` counts them in `scripts/check-ui.allow.mjs` (`KIT_LOOK_OVERRIDE`). That list may only shrink.

Reproduce the groups with:

```bash
node scripts/classify-look-overrides.mjs
```

Snapshot taken 2026-12-06 (909 overrides in 76 files). A violation is counted once per category it touches.

| Category | Count | Typical classes | Fix (wave 2.2) |
| --- | ---: | --- | --- |
| typography | 429 | `text-xs`, `text-sm`, `font-semibold` | Delete where the kit already sets the same type. Where it does not, ask the design system for a variant (wave 5). |
| colour or shadow | 397 | `text-muted-foreground`, `bg-card`, `border-border`, `shadow-none` | Delete where the kit already uses the same token. The gallery confirms each deletion. |
| spacing | 380 | `px-4`, `py-3`, `gap-2` | Use the kit row or cell props. Otherwise move the spacing to a product wrapper. |
| size | 330 | `h-10`, `w-full`, `h-3` | Sizes belong to a wrapper. A size the kit offers as a variant uses the variant. |
| touch or height | 304 | `min-h-11`, `h-11`, `size-11`, `touch-target` | On a `Button`: `size="touch"` or `size="icon-touch"` (the kit has both). Elsewhere: touch-target work in the design system (wave 5). |
| border radius | 272 | `rounded-lg`, `rounded-xl` | Delete where the kit default is right. Otherwise a kit variant. |
| skeleton | 126 | `falak-skeleton` on a kit `Skeleton` | Remove the class. `globals.css` already gives every `[data-slot="skeleton"]` the sweep. Done first (see below). |
| layout | 101 | `flex`, `relative`, `shrink-0` | Put the layout on a wrapper element, not on the kit component. |
| state variant | 84 | `hover:bg-muted/50`, `hover:text-destructive` | The kit owns hover states. Delete, or ask for a variant. |
| interaction | 36 | `cursor-pointer` | Delete on buttons: `globals.css` already sets the pointer on `button`. Keep it on non-button elements. |
| other | 24 | product classes such as `page-back`, `app-shell-header`, `search-field` | Migrate to kit components or utilities (wave 1.5). |
| arbitrary selector | 12 | `[&>button]:min-h-11` | Kit prop (`ButtonGroup`, wave 2.4). |

## Files

| Overrides | File |
| ---: | --- |
| 71 | `components/loading/Skeletons.tsx` |
| 68 | `features/inventory/ActivityPage.tsx` and `activity/*` |
| 55 | `app/privacy/page.tsx` |
| 49 | `features/org/settings/RolesPage.tsx` |
| 42 | `features/org/settings/AuditPage.tsx` |
| 39 | `features/inventory/ItemList.tsx` |
| 38 | `features/inventory/CatalogEntryDialog.tsx` and `Catalog*Fields.tsx` |
| 30 | `shell/AppShell.tsx` |
| 30 | `features/inventory/LocationList.tsx` |
| 29 | `components/auth/InvitePage.tsx` and `components/auth/invite/*` |
| 28 | `components/ListToolbar.tsx` |
| 21 | `components/Dialog.tsx` |

## Order of work

1. **Skeleton class** (126). One pull request, no visual change. Removes the class from the kit `Skeleton` usages and shrinks their allowance.
2. **Buttons on touch sizes** (touch or height, Button only). Kit sizes `touch` and `icon-touch`.
3. **Colour and typography that match the kit** (delete). Gallery per file.
4. **Files, worst first**, as wave 2.3 lists them. Each pull request lowers its file's allowance.
5. **Gaps the kit does not cover** become design-system issues (wave 5). Each keeps one allowance until the kit ships.
