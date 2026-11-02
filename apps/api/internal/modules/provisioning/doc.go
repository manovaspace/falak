// Package provisioning owns the product-side admission step from ADR-045 D11:
// an organization created in Orbit Auth is seeded with the four system roles
// and the default module entitlements before Fryto serves it. A request for an
// organization with no provisioning row answers 403 org_not_provisioned.
//
// The auth.org.created event drives ProvisionOrg; membership removals and
// suspensions drive RemoveSubjectAssignments. The migration seeds every
// organization that already owned identity data, including the tenancy
// fallback organization.
package provisioning
