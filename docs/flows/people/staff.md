---
id: people/staff
module: people
personas: [owner, admin]
devices: [desktop, tablet, phone]
routes: [/people/staff, /people/staff/[id]]
permissions: [people.manage]
entitlement: people
status: current
---

# Staff (کارکنان)

## Job
I keep the list of employees, their pay settings and their job level, so payroll and evaluation use the right people.

## Entry points
- Module tile «کارکنان» (Staff) on `/people`, section key `staff`, needs `people.manage` (`apps/web/src/modules/people/manifest.ts`).
- Route `/people/staff` (`apps/web/src/app/(ops)/people/staff/page.tsx`).
- Route `/people/staff/[id]` for one employee (`apps/web/src/app/(ops)/people/staff/[id]/page.tsx`).
- Add employee action on the staff list (`PeopleProvider.addEmployee`; button placement inferred).

## Steps
1. Open `/people/staff`. The page reads the people document from the shared provider (`apps/web/src/components/people/people-provider.tsx`).
2. Add an employee with the add action. A new employee starts active, with all allowances at zero and the insurance and other deduction keys at zero (`packages/people/src/domain/defaults.ts`, `createEmployee`).
3. Open an employee from the list to `/people/staff/[id]`. Edit name, pay fields, job level and active flag (inferred from the provider's save methods).
4. Link the employee to a user account in the account field «حساب کاربری» (Account). Choose «بدون حساب کاربری» (No account) to unlink. Hint: «اگر این فرد خودش وارد سیستم می‌شود، حسابش را وصل کنید تا حقوق و دسترسی او یک‌جا دیده شود.» (If this person signs in themselves, link their account so their pay and access show in one place.) (`apps/web/src/components/people/EmployeeAccountField.tsx`).
5. Each change is saved to the server as one document. Saves are coalesced. A short inline confirmation shows for about 4 seconds (`apps/web/src/components/people/saved-notice.ts`).

## States
- **Loading:** the provider loads the document once. The page waits for it (inferred: no skeleton copy checked).
- **Empty:** «کارمندی نیست.» (No employees yet.) when the list has no employees.
- **Load error:** alert with the people load failure copy from `PeopleSyncNotice` (`apps/web/src/components/people/PeopleSyncNotice.tsx`).
- **Save error:** alert with the people save failure copy. The change stays on screen (inferred: retry path not checked).
- **Save conflict:** a 409 from the server reloads the document and shows the conflict alert. Re-enter the change after reload.
- **No permission:** user without both `people.manage` and `people.payroll.read` sees «فقط مدیر.» (Managers only.) on `/people` and «به این بخش دسترسی ندارید» (You do not have access to this section) on the staff routes.
- **Module off:** «این بخش برای سازمان شما فعال نیست» (This section is not enabled for your organisation).
- **Read-only subscription:** writes are refused. The subscription banner shows and the save fails with the subscription copy from `apps/web/src/shared/errors.ts`.

## Rules
- The staff document is one versioned JSON object at `GET /api/v1/people/state` and `PUT /api/v1/people/state`, guarded by `people.manage` and `people.payroll.read`, because the document holds every employee's pay (`apps/api/internal/modules/people/handler.go`).
- Nothing is written to browser storage. The client holds the document in memory (`apps/web/src/lib/people-sync.ts`).
- Job level is descriptive. It does not change pay (`packages/people/src/domain/payroll.ts` ignores level).
- An inactive employee gets zero pay in payroll. Active flag is on the employee record (see the payroll spec).
- Linked accounts come from role assignments, first 100 (`apps/web/src/lib/data/accounts.ts`, `listRoleAssignments` page size 100).
- Deleting an employee is not in code (inferred from the actions in the components).

## Acceptance
- Given an owner at 1440, when they open `/people/staff` with no employees, then «کارمندی نیست.» is shown.
- Given an owner adds an employee at 390, when they save, then the new employee is active and all allowance and deduction values are zero.
- Given an employee detail at 768, when the owner links an account, then the account field shows the linked account and the hint about pay and access.
- Given a manager without `people.manage` at 390, when they open `/people`, then «فقط مدیر.» is shown.
- Given two tabs change the same document, when the second save returns 409 at 768, then the conflict alert shows and the document reloads.
- Given a save succeeds at 1440, when the change is stored, then the inline confirmation shows and fades after about 4 seconds.

## Screens
- `/people/staff` at 390, 768, 1440
- `/people/staff` empty at 390
- `/people/staff/[id]` at 390, 1440
- `/people` as non-manager at 390 (shows «فقط مدیر.»)
- Storybook: `pages-organdpeople--people-staff`

## Open questions
- Handbook says account linking to Orbit Auth is planned. Code ships the link (`EmployeeAccountField.tsx`). Owner must confirm the linked account is the final model.
- Handbook says caps per role and level exist. Code has no caps (inferred from `calculatePay` and defaults). Owner must confirm whether caps are needed.
- Handbook says payroll access is for payroll manager and owner. Code gates the whole people module by `people.manage`. Owner must decide whether a payroll-only role is needed.
- Job level has no pay effect in code. Owner must confirm it stays descriptive.
- Delete or archive employee path is not in code. Confirm whether inactive is the only exit.
- The staff list column set and the staff detail field labels were not fully read; confirm before the ui gallery is built (inferred).
