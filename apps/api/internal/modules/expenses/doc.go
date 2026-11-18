// Package expenses owns expense metadata, category policy, file access, and exports.
// It uses the shared database pool but never writes to inventory-owned tables.
// ExpenseCreationApplication coordinates private file upload, metadata persistence,
// and cleanup with a Go context. HTTP owns multipart parsing and response mapping;
// metadata-only updates, read queries, and CSV export stay direct.
package expenses
