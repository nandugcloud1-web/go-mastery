package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"unsafe"
)

// Exercise 1: Zero-Allocation Map Lookup with Byte Slices
//
// Perform a direct lookup in m using keyBytes without allocating heap memory.
func FastLookup(m map[string]int, keyBytes []byte) (val int, found bool) {
	// TODO: Implement using Go compiler's zero-allocation idiom
	return 0, false
}

// Exercise 2: Idiomatic Go 1.20+ Zero-Copy Conversions
//
// Convert []byte to string with 0 allocations using unsafe.String & unsafe.SliceData.
func BytesToStringZeroAlloc(b []byte) string {
	// TODO: Implement using Go 1.20+ unsafe primitives
	return string(b)
}

// Convert string to []byte with 0 allocations using unsafe.Slice & unsafe.StringData.
func StringToBytesZeroAlloc(s string) []byte {
	// TODO: Implement using Go 1.20+ unsafe primitives
	return []byte(s)
}

// Exercise 3: Defensive Buffer Lifecycles & Header Parsing
//
// Parse key: value headers from raw buffer.
// If cloneStrings is true, keys and values must be deep-copied.
// If cloneStrings is false, keys and values must be zero-copy views.
func ParseHeaders(raw []byte, cloneStrings bool) map[string]string {
	// TODO: Implement header parser
	return make(map[string]string)
}

func main() {
	fmt.Println("=== Exercises 6.3: String/Byte Conversions & Zero-Allocations ===")

	// --- Test Exercise 1 ---
	fmt.Println("\nTesting Exercise 1: FastLookup...")
	routeTable := map[string]int{
		"/api/v1/users":   1,
		"/api/v1/orders":  2,
		"/api/v1/billing": 3,
	}

	target := []byte("/api/v1/orders")
	val, ok := FastLookup(routeTable, target)
	if ok && val == 2 {
		fmt.Println("  [PASS] Found route correctly")
	} else {
		fmt.Printf("  [FAIL] FastLookup failed: val=%d ok=%t\n", val, ok)
	}

	allocsMap := testing.AllocsPerRun(500, func() {
		_, _ = FastLookup(routeTable, target)
	})
	if allocsMap == 0 {
		fmt.Println("  [PASS] FastLookup completed with 0.0 heap allocations")
	} else {
		fmt.Printf("  [FAIL] FastLookup allocated %.1f allocs/op\n", allocsMap)
	}

	// --- Test Exercise 2 ---
	fmt.Println("\nTesting Exercise 2: Zero-Copy Conversions...")
	testPayload := []byte("high-frequency-trading-engine")
	convertedStr := BytesToStringZeroAlloc(testPayload)

	if convertedStr == "high-frequency-trading-engine" {
		fmt.Println("  [PASS] BytesToStringZeroAlloc value matches")
	} else {
		fmt.Printf("  [FAIL] Expected 'high-frequency-trading-engine', got %q\n", convertedStr)
	}

	allocsZero := testing.AllocsPerRun(500, func() {
		_ = BytesToStringZeroAlloc(testPayload)
	})
	if allocsZero == 0 {
		fmt.Println("  [PASS] BytesToStringZeroAlloc verified 0.0 allocs/op")
	} else {
		fmt.Printf("  [FAIL] BytesToStringZeroAlloc had %.1f allocs/op\n", allocsZero)
	}

	origStr := "immutable-source-string"
	convertedBytes := StringToBytesZeroAlloc(origStr)
	if string(convertedBytes) == origStr {
		fmt.Println("  [PASS] StringToBytesZeroAlloc value matches")
	} else {
		fmt.Printf("  [FAIL] StringToBytesZeroAlloc mismatch\n", )
	}

	allocsStrToBytes := testing.AllocsPerRun(500, func() {
		_ = StringToBytesZeroAlloc(origStr)
	})
	if allocsStrToBytes == 0 {
		fmt.Println("  [PASS] StringToBytesZeroAlloc verified 0.0 allocs/op")
	} else {
		fmt.Printf("  [FAIL] StringToBytesZeroAlloc had %.1f allocs/op\n", allocsStrToBytes)
	}

	// --- Test Exercise 3 ---
	fmt.Println("\nTesting Exercise 3: Defensive Buffer Lifecycles...")
	rawHTTP := []byte("Host: example.com\r\nContent-Type: application/json\r\nAuthorization: Bearer token123\r\n")

	// Test cloned headers (safe against mutation)
	clonedMap := ParseHeaders(rawHTTP, true)
	if clonedMap["Host"] == "example.com" && clonedMap["Content-Type"] == "application/json" {
		fmt.Println("  [PASS] Cloned headers parsed successfully")
	} else {
		fmt.Printf("  [FAIL] Cloned headers parsing: %v\n", clonedMap)
	}

	_ = bytes.TrimSpace
	_ = strings.Split
	_ = unsafe.String(nil, 0)
}
