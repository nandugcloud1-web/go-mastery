// Package main demonstrates operators, precedence, bitwise bit-clear (&^),
// increment statements (++), and modern built-in functions (min, max, len).
package main

import (
	"fmt"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Go Mastery — Module 2, Lesson 7: Operators")
	fmt.Println("==================================================")

	// 1. Increment & Decrement are STATEMENTS, not expressions!
	count := 10
	count++ // Valid statement
	// var x = count++ // ❌ COMPILE ERROR: syntax error: unexpected ++
	// ++count         // ❌ COMPILE ERROR: syntax error: unexpected ++ (no prefix form!)
	fmt.Printf("1. Count after statement count++: %d\n", count)

	// 2. Integer Division & Modulo
	// Integer division in Go truncates towards zero (like C and Java, unlike Python's floor division //)
	quotient := 7 / 2   // 3
	remainder := 7 % 2  // 1
	negQuotient := -7 / 2 // -3 (truncates toward zero, NOT -4 like Python)
	fmt.Printf("\n2. Integer Division: 7 / 2 = %d, Remainder: %d, -7 / 2 = %d\n",
		quotient, remainder, negQuotient)

	// 3. Go's Unique Bitwise Operator: Bit Clear (&^)
	// 'x &^ y' clears all bits in x where the corresponding bit in y is 1.
	// Formula: x AND (NOT y)
	var permissions uint8 = 0b1111 // Read, Write, Execute, Admin
	var removeAdmin uint8 = 0b1000 // Admin bit to clear

	remaining := permissions &^ removeAdmin // 0b0111
	fmt.Printf("\n3. Bit Clear (&^): 0b%04b &^ 0b%04b = 0b%04b (Cleared admin bit)\n",
		permissions, removeAdmin, remaining)

	// Bitwise XOR and NOT using '^'
	// Unary '^' is bitwise NOT (complement). Binary '^' is bitwise XOR.
	var flags uint8 = 0b1010
	var mask uint8 = 0b1100
	fmt.Printf("   Bitwise XOR (flags ^ mask): 0b%04b\n", flags^mask) // 0b0110
	fmt.Printf("   Bitwise NOT (^flags):       0b%04b\n", ^flags)     // 0b0101

	// 4. Operator Precedence (Only 5 Levels in Go!)
	// Multiplicative (*, /, %, <<, >>, &, &^) has higher precedence than Additive (+, -, |, ^)
	result := 2 + 3*4 // 14, not 20
	fmt.Printf("\n4. Precedence: 2 + 3 * 4 = %d\n", result)

	// 5. Modern Built-In Functions (Go 1.21+)
	smallest := min(42, 17, 99, 8)
	largest := max(42, 17, 99, 8)
	strLength := len("Gopher") // Built-in len() takes strings, slices, arrays, maps

	fmt.Printf("\n5. Built-in min(42, 17, 99, 8): %d\n", smallest)
	fmt.Printf("   Built-in max(42, 17, 99, 8): %d\n", largest)
	fmt.Printf("   Built-in len(\"Gopher\"):     %d bytes\n", strLength)
	fmt.Println("==================================================")
}
