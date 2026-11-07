// Package people stores an organization's payroll and KPI records: employees,
// KPI categories and monthly evaluations.
//
// The records are one versioned JSON document per organization, in the shape
// the web already uses, replaced as a whole under optimistic concurrency: a
// write names the version it was based on and is refused with a conflict when
// someone else saved first. This moves the data out of the browser (where it
// was lost with the cache, invisible to a second manager and shared across
// tenants on one origin) without a relational model that nothing needs yet.
//
// Employees may carry an optional `subject`, the Orbit account of the same
// person, so HR facts and access facts can be joined in one member directory.
// An employee without an account (a worker who never signs in) has none.
//
// People is a subscribable module (entitlement `people`) behind the
// `people.manage` permission.
package people
