---
id: <module>/<flow>
module: <inventory|finance|people|org|workspace|auth|me>
personas: [shift staff | manager | owner | admin ...]
devices: [phone, tablet, desktop]   # priority order for this flow
routes: [/inventory, ...]
permissions: [inventory.receive, ...]   # exact keys from permissions.go / module manifests
entitlement: <inventory|finance|people|none>   # module key from apps/web/src/modules/*/manifest.ts
status: current        # current = matches code today
---

<!-- Copy this file to docs/flows/<module>/<flow>.md. Mark anything not read in code as (inferred). -->

# <Flow name> (<Persian label>)

## Job
One sentence in the user's words.

## Entry points
- ...

## Steps
1. ...

## States
- **Loading:** ...

## Rules
- ...

## Acceptance
- Given ..., when ..., then ...

## Screens
- `/route` at 390, 768, 1440
- Storybook: `pages-<id>` / `flows-<id>` (or `none yet`)

## Open questions
- ...
