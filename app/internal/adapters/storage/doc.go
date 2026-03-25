// Package storage provides SQLite-based persistence for transaction records.
//
// Uses modernc.org/sqlite (pure Go, no CGO) with parameterized queries
// to eliminate SQL injection risks. PAN is always stored in masked form
// to comply with PCI DSS requirements.
package storage
