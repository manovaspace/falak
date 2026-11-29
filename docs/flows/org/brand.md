---
id: org/brand
module: org
personas: [owner, admin]
devices: [desktop, tablet]
routes: [/org/brand]
permissions: [settings.branding.manage]
entitlement: none
status: current
---

# Brand (برند)

## Job
Set my organization's name, logo, icon and colors, so the workspace looks like it.

## Entry points
- Shell navigation to `/org/brand`.

## Steps
1. Open `/org/brand`. Without `settings.branding.manage`, the page shows «این بخش مال مدیرهاست» (this section belongs to the admins).
2. Set the display name (up to 60 characters).
3. Pick the primary and accent colors. The page checks contrast live.
4. Upload a logo: PNG, WebP or SVG, up to 512 KB. Hint «PNG، WebP یا SVG؛ حداکثر ۵۱۲ کیلوبایت.» (PNG, WebP or SVG; up to 512 KB).
5. Upload an icon: square PNG, WebP or SVG, up to 128 KB. Hint «PNG، WebP یا SVG مربعی؛ حداکثر ۱۲۸ کیلوبایت.» (square PNG, WebP or SVG; up to 128 KB). A non-square raster icon is refused.
6. Remove a logo or icon with its delete action.
7. Tap «ذخیره برند» (save branding). On success: «برند ذخیره شد؛ همین حالا همه‌جا اعمال شد.» (branding saved and applied everywhere). On failure: «برند ذخیره نشد؛ دوباره تلاش کنید.» (branding not saved; try again).

## States
- **No permission:** «این بخش مال مدیرهاست» (this section belongs to the admins).
- **Low contrast:** «این رنگ با متن سفید یا تیره به کنتراست ۴٫۵:۱ نمی‌رسد؛ یک رنگ روشن‌تر یا تیره‌تر انتخاب کنید.» (this color does not reach 4.5:1 contrast with white or dark text; pick a lighter or darker color). Save stays off.
- **Invalid icon:** a non-square icon is refused.
- **Too large:** a file over its size limit is refused.
- **Save failed:** «برند ذخیره نشد؛ دوباره تلاش کنید.»

## Rules
- Permission: `settings.branding.manage` on the API for every write. Held by owner and admin.
- Primary color must reach contrast 4.5:1; accent must reach 3:1 (`lib/branding/palette.ts`). Save is blocked until both pass.
- Logo limit 512 KB; icon limit 128 KB; accepted types PNG, WebP, SVG.
- API: `PUT /api/v1/branding`; `PUT|DELETE /api/v1/branding/logo`; `PUT|DELETE /api/v1/branding/icon`.
- Branding applies to the whole workspace on save, including the launcher and the sign-in page for this host (inferred: the shell reloads branding; not verified at runtime).
- Branding is not a Falak entitlement; no plan meter applies (inferred: no entitlement check found).

## Acceptance
- Given I am a member without `settings.branding.manage`, when I open `/org/brand`, then «این بخش مال مدیرهاست» shows and no form appears.
- Given I set a primary color with contrast 3.9:1, when I look at save, then «این رنگ با متن سفید یا تیره به کنتراست ۴٫۵:۱ نمی‌رسد» shows and save stays off.
- Given I upload a 600 KB logo, when I submit, then it is refused and the logo is unchanged.
- Given I upload a non-square PNG as icon, when I submit, then it is refused.
- Given valid colors and a 200 KB PNG logo, when I tap «ذخیره برند», then «برند ذخیره شد؛ همین حالا همه‌جا اعمال شد.» shows.
- Given the display name is 61 characters, when I type it, then input stops at 60.

## Screens
- `/org/brand` at 390, 768, 1440
- `/org/brand` with the contrast warning at 390, 1440
- `/org/brand` without permission at 390, 1440
- Storybook: `pages-organdpeople--brand-settings`, `flows-org-brandsettings--contrast-guard-and-save`, `components-brandpreview--fryto`, `theme-foundations--tenant-branding`

## Open questions
- Confirm the upload limits in the API match the web limits (512 KB and 128 KB).
- Confirm that the icon removal and logo removal endpoints need the same permission as upload.
- The admin role holds `settings.branding.manage`. Confirm that admins should change brand, not only the owner.
