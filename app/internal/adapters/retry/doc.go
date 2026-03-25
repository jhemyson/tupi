// Package retry provides a budget-based retry mechanism.
//
// Unlike per-attempt timeouts, the budget model limits the total time
// spent across all attempts. This prevents cascading delays when a
// downstream service is slow.
package retry
