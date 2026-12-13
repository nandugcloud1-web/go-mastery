// Package main demonstrates typed vs untyped constants, high-precision
// constant arithmetic, and enum-style generation using iota.
package main

import (
	"fmt"
)

// 1. Untyped vs Typed Constants
const (
	// Untyped numeric constants have arbitrary precision in the compiler
	// and adapt to whatever numeric type they are assigned to.
	UntypedBuffer = 1024

	// Typed constant: strictly bound to int32
	TypedBuffer int32 = 1024
)

// 2. Enum pattern with iota
// iota resets to 0 at the start of every const block and increments by 1 per line.
const (
	StatusPending = iota // 0
	StatusActive         // 1 (implicitly repeats = iota)
	StatusSuspended      // 2
	StatusClosed         // 3
)

// 3. Bitshift Flags with iota
const (
	_          = 1 << (10 * iota) // ignore first value by assigning to blank identifier
	KiB int64 = 1 << (10 * iota) // 1 << 10 = 1024 bytes (1 KiB)
	MiB                          // 1 << 20 = 1048576 bytes (1 MiB)
	GiB                          // 1 << 30 = 1073741824 bytes (1 GiB)
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Go Mastery — Module 2, Lesson 3: Constants & Iota")
	fmt.Println("==================================================")

	// 1. Untyped Constants: Flexibility without explicit casting
	var a int = UntypedBuffer      // works!
	var b int64 = UntypedBuffer    // works without int64(UntypedBuffer)!
	var c float64 = UntypedBuffer  // works without float64(UntypedBuffer)!

	fmt.Printf("Untyped constant assigned to int:     %d (%T)\n", a, a)
	fmt.Printf("Untyped constant assigned to int64:   %d (%T)\n", b, b)
	fmt.Printf("Untyped constant assigned to float64: %.1f (%T)\n", c, c)

	// In contrast, TypedBuffer requires explicit conversion to assign to other types:
	var d int64 = int64(TypedBuffer)
	fmt.Printf("TypedBuffer converted to int64:       %d (%T)\n", d, d)

	// 2. High-Precision Compile-Time Arithmetic
	// The Go spec requires constant math to have at least 256 bits of precision!
	// This huge calculation is evaluated entirely at compile time:
	const Huge = 1 << 100
	const Scaled = Huge >> 95 // 1 << 5 = 32
	fmt.Printf("\nHuge compile-time arithmetic (Scaled): %d\n", Scaled)

	// 3. Iota Status Enums
	fmt.Println("\nUser Status Enum (via iota):")
	fmt.Printf("  Pending:   %d\n", StatusPending)
	fmt.Printf("  Active:    %d\n", StatusActive)
	fmt.Printf("  Suspended: %d\n", StatusSuspended)
	fmt.Printf("  Closed:    %d\n", StatusClosed)

	// 4. Memory Unit Constants (via iota bitshift)
	fmt.Println("\nMemory Multipliers (via iota bitshifts):")
	fmt.Printf("  1 KiB = %d bytes\n", KiB)
	fmt.Printf("  1 MiB = %d bytes\n", MiB)
	fmt.Printf("  1 GiB = %d bytes\n", GiB)
	fmt.Println("==================================================")
}
