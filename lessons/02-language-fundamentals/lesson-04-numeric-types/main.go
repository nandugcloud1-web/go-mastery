// Package main demonstrates Go's numeric types: signed vs unsigned integers,
// architecture-dependent int/uint, overflow wraparound, and float precision.
package main

import (
	"fmt"
	"math"
	"unsafe"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Go Mastery — Module 2, Lesson 4: Numeric Types")
	fmt.Println("==================================================")

	// 1. Fixed-Size Integers & Architecture Dependent 'int'
	var smallInt int8 = 127        // -128 to 127 (1 byte)
	var standardInt int = 42       // 64-bit on your machine (8 bytes)
	var explicit64 int64 = 42      // Always 64-bit

	fmt.Printf("int8:          %d (Size: %d byte)\n", smallInt, unsafe.Sizeof(smallInt))
	fmt.Printf("int (arch):    %d (Size: %d bytes on %s)\n", standardInt, unsafe.Sizeof(standardInt), "amd64")
	fmt.Printf("int64:         %d (Size: %d bytes)\n", explicit64, unsafe.Sizeof(explicit64))

	// Critical Go Rule: 'int' and 'int64' are DISTINCT types, even on a 64-bit system!
	// standardInt = explicit64 // ❌ COMPILE ERROR: cannot use explicit64 (type int64) as int
	standardInt = int(explicit64) // Explicit conversion required!
	fmt.Printf("Explicitly converted int64 to int: %d\n", standardInt)

	// 2. Integer Overflow: Two's Complement Wraparound
	// Go integers wrap around silently at runtime (just like Java and C):
	var maxUint8 uint8 = 255
	fmt.Printf("\nUint8 Before Overflow: %d\n", maxUint8)
	maxUint8 = maxUint8 + 1
	fmt.Printf("Uint8 After (+ 1):     %d (Wraps around to 0!)\n", maxUint8)

	var maxInt8 int8 = 127
	fmt.Printf("Int8 Before Overflow:  %d\n", maxInt8)
	maxInt8 = maxInt8 + 1
	fmt.Printf("Int8 After (+ 1):      %d (Wraps around to -128!)\n", maxInt8)

	// 3. Floating-Point Precision: Why Floats Fail for Currency
	var price1 float64 = 0.1
	var price2 float64 = 0.2
	sum := price1 + price2

	fmt.Printf("\nFloating Point Arithmetic:\n")
	fmt.Printf("  0.1 + 0.2 = %.17f\n", sum)
	fmt.Printf("  Is sum == 0.3? %t\n", sum == 0.3) // false!

	// 4. Special Float Values: NaN and Infinity
	inf := math.Inf(1)  // Positive infinity
	nan := math.NaN()   // Not a Number
	fmt.Printf("\nSpecial Floats: Inf = %v, NaN = %v\n", inf, nan)
	fmt.Println("==================================================")
}
