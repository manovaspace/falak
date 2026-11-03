// Package branding owns each organization's display name, logo, icon and color
// palette. Branding is tenant configuration, not a subscribable module: any
// authenticated member of a provisioned organization may read it, while
// settings.branding.manage changes it.
//
// The database row holds only normalized inputs and object keys; the web derives
// the rest of the color scale from the primary color. Palette validation and SVG
// safety rules are shared with item logos so tenant artwork cannot introduce
// scripts, embedded images or external references.
package branding
