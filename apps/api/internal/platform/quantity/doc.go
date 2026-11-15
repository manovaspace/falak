// Package quantity holds exact inventory quantities as fixed-point thousandths.
// It parses and prints the decimal text PostgreSQL uses for NUMERIC(12,3), so
// stock arithmetic never passes through float64 and rounding never drifts.
package quantity
