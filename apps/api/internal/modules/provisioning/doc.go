// Package provisioning owns the product-side admission step from ADR-045 D11:
// an organization created in Orbit Auth is seeded with the five system roles
// and the default module entitlements before Falak serves it. A request for an
// organization with no provisioning row answers 403 org_not_provisioned.
//
// The auth.org.created event drives ProvisionOrg. The other Orbit Auth lifecycle
// events write the membership, organization and account states that the request
// gate enforces (see states.go and the identity module). A membership removal
// also deletes the subject's Falak role assignments; a suspension keeps them.
// The migration seeds every organization that already owned identity data,
// including the tenancy fallback organization.
package provisioning
