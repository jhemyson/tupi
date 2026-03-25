// Package container is the composition root that wires all production
// dependencies using manual dependency injection.
//
// No DI framework is used — all wiring is explicit and debuggable.
// The Container holds the fully assembled Processor and a Close()
// method for resource cleanup.
package container
