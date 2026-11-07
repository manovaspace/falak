// Package tenantentry answers the questions the web edge asks before anyone
// has signed in: which organization does this tenant host belong to, and how
// should its sign-in page look.
//
// A tenant host is <slug>.falak.<env>. The slug is owned by Orbit Auth, so the
// package resolves it through the Orbit gateway's public tenant lookup and adds
// the organization's branding, which Falak owns. The routes are public, so they
// return only what visiting the host reveals anyway: the organization id, its
// display name, its current slug and its branding. They never return members,
// roles or anything else about the organization.
//
// The host only selects and brands. It never authorizes: every authenticated
// request is still scoped by the access token's org claim (ADR-045 D3).
package tenantentry
