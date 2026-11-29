// Package structure owns core organization structure (sites / «مرکز»).
// Sites provide a shared structural unit below the tenant for inventory
// locations, finance dimensions, people engagements and IAM access scopes,
// independent of any product subscription (ADR-080). Other modules resolve sites
// through structure ports rather than querying structure.sites directly
// (ADR-052).
package structure
