// Package refs defines the shared cross-module reference types, closed link
// relation constants, and batch Describer port (ADR-082).
//
// Each module owns its own <schema>.links and <schema>.processed_events tables
// and stores source references as indexed source_module, source_type,
// source_id, and source_version columns. Cross-module drill-down resolves
// summaries through Describer.DescribeMany under the caller's principal rather
// than cross-module SQL.
package refs
