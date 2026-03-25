// Package ports defines the interface contracts for the EMV processor.
//
// All external interactions between the domain and infrastructure are
// defined as interfaces in this package. Concrete implementations live
// in the adapters package.
//
// This package follows the Interface Segregation Principle (ISP):
// interfaces are small and focused, so consumers depend only on the
// methods they actually use.
package ports
