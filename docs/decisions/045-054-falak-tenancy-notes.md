# Falak notes from ADR-045 and ADR-054

Product-specific parts of handbook ADR-045 and ADR-054, copied 2026-11-22. The platform rules live in the handbook.

## From ADR-045 (source: [handbook ADR-045](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/045-tenancy-and-access.md))

### Amendment — tenant branding (2026-11-03)

The SaaS platform is **Falak** (فلک); Tarazoo was considered and dropped. Fryto Ops is tenant
number one; later services join it as modules. Organization display belongs to the product: Orbit
Auth stores no product data (D1), so branding cannot live there.

| Item | Value |
| --- | --- |
| Stored | Per organization, in the product database |
| Fields | Display name; primary and optional accent color, validated for WCAG contrast; logo; icon |
| Applied | The product derives the token scale and applies it as design-token CSS variables |
| Permission | `settings.branding.manage` |
| Entitlement | None; branding is not a module and needs no plan |
| First implementation | Fryto Ops: API module `branding`, web screen Settings → Brand |


## From ADR-054 (source: [handbook ADR-054](https://github.com/manovaspace/handbook/blob/main/docs/orbit/decisions/054-iam-operator-surface.md))

### Amendment — Falak console (2026-11-09)

For Falak the staff surface is the Falak console, not `orbit-staff`, as decided in
[ADR-061](061-falak-platform-administration.md). The console calls the same gateway endpoints
with a staff identity and a recorded reason, and it still has no role editor.
