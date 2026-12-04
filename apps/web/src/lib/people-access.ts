/**
 * People reads and writes one document that holds every employee's pay, so
 * both permissions are needed. people.manage does not imply
 * people.payroll.read (#639); the API checks the same pair (#653).
 */
export function canManagePeoplePermissions(
  permissions: ReadonlySet<string>,
): boolean {
  return (
    permissions.has("people.manage") && permissions.has("people.payroll.read")
  );
}
