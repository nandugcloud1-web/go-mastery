// Package main demonstrates Defined Types vs. Type Aliases in Go.
package main

import (
	"fmt"
)

// 1. Defined Types: Creates a BRAND NEW, distinct type with underlying type float64.
// Even though both have underlying type float64, they are completely incompatible!
type Celsius float64
type Fahrenheit float64

// 2. Type Alias: Creates an ALTERNATE NAME for an existing type.
// StringID and string are 100% identical and fully interchangeable!
type StringID = string

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Go Mastery — Module 2, Lesson 6: Defined Types")
	fmt.Println("==================================================")

	// 1. Defined Types Prevent Domain Mixing Bugs
	var boilingC Celsius = 100.0
	var roomF Fahrenheit = 72.0

	fmt.Printf("Boiling Water: %.1f °C (%T)\n", boilingC, boilingC)
	fmt.Printf("Room Temp:     %.1f °F (%T)\n", roomF, roomF)

	// ❌ COMPILE ERROR if uncommented:
	// sum := boilingC + roomF // invalid operation: boilingC + roomF (mismatched types Celsius and Fahrenheit)
	// sum := boilingC + 10.5  // Untyped constants STILL work because 10.5 adapts to Celsius!
	boilingC += 10.5
	fmt.Printf("Adjusted:      %.1f °C\n", boilingC)

	// Explicit conversion between defined types with matching underlying types:
	// To convert Celsius to Fahrenheit: (C * 9/5) + 32
	var convertedF Fahrenheit = Fahrenheit(boilingC*9/5 + 32)
	fmt.Printf("Converted:     %.1f °F (%T)\n", convertedF, convertedF)

	// 2. Type Aliases (=): Complete Interchangeability
	var id1 StringID = "usr-1001"
	var id2 string = "usr-1002"

	// Type aliases require ZERO conversion:
	id1 = id2 // Perfectly valid!
	fmt.Printf("\nType Alias (StringID == string): %s (%T)\n", id1, id1)

	// Built-in aliases in Go:
	// byte is an alias for uint8:
	var b byte = 65
	var u uint8 = b // No conversion needed!
	fmt.Printf("Built-in alias byte == uint8:    %d == %d\n", b, u)
	fmt.Println("==================================================")
}
