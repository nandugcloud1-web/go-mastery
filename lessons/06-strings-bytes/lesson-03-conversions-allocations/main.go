package main

import (
	"fmt"
	"testing"
	"unsafe"
)

// StringToBytesZeroCopy converts a string to []byte with 0 heap allocations (Go 1.20+ unsafe.Slice).
// DANGER: The returned []byte MUST NEVER BE MODIFIED.
// Modifying it violates string immutability and causes undefined runtime behavior!
func StringToBytesZeroCopy(s string) []byte {
	return unsafe.Slice(unsafe.StringData(s), len(s))
}

// BytesToStringZeroCopy converts a []byte to string with 0 heap allocations (Go 1.20+ unsafe.String).
// DANGER: The source []byte MUST NOT be modified after conversion while string is in use.
func BytesToStringZeroCopy(b []byte) string {
	return unsafe.String(unsafe.SliceData(b), len(b))
}

func main() {
	fmt.Println("=== MOD-06-LES-03: String/Byte Conversions & Zero-Allocation ===")
	fmt.Println()

	// 1. Standard Conversion (Copying Semantics)
	fmt.Println("--- 1. Standard Safe Conversion (Deep Copy) ---")
	rawBytes := []byte{'H', 'e', 'l', 'l', 'o'}
	safeStr := string(rawBytes) // Allocates and copies!

	// Mutate the original byte slice
	rawBytes[0] = 'J'
	fmt.Printf("After mutating rawBytes[0] to 'J':\n")
	fmt.Printf("  rawBytes: %s (address: %p)\n", string(rawBytes), unsafe.SliceData(rawBytes))
	fmt.Printf("  safeStr:  %s (address: %p)\n", safeStr, unsafe.StringData(safeStr))
	fmt.Println("Notice: safeStr was completely protected because string(rawBytes) copied memory.")
	fmt.Println()

	// 2. Zero-Allocation Conversion with Go 1.20+ unsafe Primitives
	fmt.Println("--- 2. Modern Zero-Copy Conversion (unsafe.String & unsafe.Slice) ---")
	buf := []byte{'G', 'o', 'p', 'h', 'e', 'r'}
	zeroStr := BytesToStringZeroCopy(buf)

	fmt.Printf("buf data address:     %p\n", unsafe.SliceData(buf))
	fmt.Printf("zeroStr data address: %p (identical!)\n", unsafe.StringData(zeroStr))
	fmt.Printf("zeroStr value:        %q\n", zeroStr)
	fmt.Println()

	// 3. The Danger of Modifying Backing Memory
	fmt.Println("--- 3. The Mutation Hazard (Violating Immutability) ---")
	buf[0] = 'M' // Mutating buffer mutates zeroStr!
	fmt.Printf("Mutated buf[0] = 'M'. zeroStr now reads: %q (VIOLATED IMMUTABILITY!)\n", zeroStr)
	fmt.Println("RULE: Only use zero-copy when the byte buffer is strictly read-only or discarded.")
	fmt.Println()

	// 4. Compiler Optimization: Zero-Allocation Map Lookup
	fmt.Println("--- 4. Compiler Special Optimization: m[string(b)] ---")
	lookupMap := map[string]int{
		"apple":  10,
		"banana": 20,
		"orange": 30,
	}

	searchKey := []byte("banana")
	// The Go compiler optimizes m[string(b)] to NOT allocate any heap memory!
	val, ok := lookupMap[string(searchKey)]
	fmt.Printf("Lookup for %s: found=%t, val=%d (Compiler avoided heap allocation!)\n",
		string(searchKey), ok, val)
	fmt.Println()

	// 5. Allocation Benchmarking Demonstration
	fmt.Println("--- 5. Allocation Measurement Demo ---")
	payload := []byte("high-throughput-network-packet-data-1234567890")

	// Standard conversion allocation check
	allocsStandard := testing.AllocsPerRun(1000, func() {
		_ = string(payload)
	})

	// Zero-copy conversion allocation check
	allocsZero := testing.AllocsPerRun(1000, func() {
		_ = BytesToStringZeroCopy(payload)
	})

	fmt.Printf("testing.AllocsPerRun standard string(b):    %.1f allocs/op\n", allocsStandard)
	fmt.Printf("testing.AllocsPerRun zero-copy unsafe.String: %.1f allocs/op\n", allocsZero)
}
