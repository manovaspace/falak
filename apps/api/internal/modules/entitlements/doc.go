// Package entitlements owns what an organization subscribed to. A module is
// switched on or off per organization; the entitlement is checked before the
// permission, so a disabled module answers 403 module_not_enabled while a
// missing permission keeps answering 403 insufficient permission (ADR-045 D8).
package entitlements
