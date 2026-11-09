// Package launcher serves the tenant module launcher (ADR-061): every catalog
// module with its state for the organization, the owner switches and the
// upgrade requests. It depends on identity for sign-in and permissions; the
// entitlements package it reads never imports identity.
package launcher
