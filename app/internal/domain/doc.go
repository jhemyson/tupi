// Package domain contains the core business logic for the EMV processor.
//
// This package and its sub-packages have zero dependencies on infrastructure
// or adapter code. All external interactions are defined through interfaces
// in the ports package.
//
// Sub-packages:
//   - emv: BER-TLV parsing and card entity
//   - transaction: transaction processing orchestration
//   - validator: card validation rules (PAN, expiry, CVM, Luhn)
package domain
