// Package identity adapts Orbit Auth subjects to Falak-owned roles and permissions.
// Assignments are persisted in Falak's database and never sent as trusted client state.
//
// Ownership lives in Falak. The owner system role is admin plus
// users.admins.manage, the permission that grants and revokes the admin role;
// it has no other privilege difference. The last organization-wide owner cannot
// be removed, suspended, or demoted. The identity store enforces that inside the
// same transaction (and under the module's advisory lock) as the write, so a
// concurrent change cannot leave the organization without an owner.
package identity
