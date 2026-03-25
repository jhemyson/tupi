// Package transaction implements the EMV transaction processing domain logic.
//
// It orchestrates the full transaction flow: parsing TLV data, validating card
// information, masking sensitive data (PAN), authorizing via a gateway, and
// persisting transaction records. The Processor type is the primary entry point
// and satisfies the ports.TransactionProcessor interface.
//
// Security: The PAN is masked as early as possible and NEVER appears in logs,
// results, or stored records. All external communication uses the masked PAN.
package transaction
