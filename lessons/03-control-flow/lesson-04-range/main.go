// Package main demonstrates 'range' iteration across integers, slices,
// and strings, value-copy semantics, and modern loop variable scoping.
package main

import (
	"fmt"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Go Mastery — Module 3, Lesson 4: Range Semantics")
	fmt.Println("==================================================")

	// 1. Range Over Integers (Go 1.22+ Feature)
	// Equivalent to Python's 'for i in range(3):'
	fmt.Println("1. Range Over Integer (Go 1.22+):")
	for i := range 3 {
		fmt.Printf("   Iteration index: %d\n", i) // 0, 1, 2
	}

	// 2. Range Over Slices / Arrays (Index & Value)
	servers := []string{"web-01", "api-02", "db-03"}
	fmt.Println("\n2. Range Over Slice (Index & Value):")
	for idx, name := range servers {
		fmt.Printf("   [%d] Server: %s\n", idx, name)
	}

	// 3. Ignoring Index or Value with '_'
	fmt.Println("\n3. Ignoring Components with Blank Identifier '_':")
	// Value only:
	for _, name := range servers {
		fmt.Printf("   Server Name Only: %s\n", name)
	}
	// Index only (no need for '_'):
	for idx := range servers {
		fmt.Printf("   Index Only: %d\n", idx)
	}

	// 4. Critical Value Semantics: The 'Value is a Copy' Rule!
	// 'val' is a copy of the slice element, NOT a pointer to it!
	numbers := []int{10, 20, 30}
	for _, v := range numbers {
		v = v * 2 // ⚠️ Modifies ONLY local copy 'v', NOT the slice!
	}
	fmt.Printf("\n4. Value Copy Rule: numbers after 'v = v * 2': %v (UNCHANGED!)\n", numbers)

	// To modify the original slice, you must index directly:
	for i := range numbers {
		numbers[i] = numbers[i] * 2
	}
	fmt.Printf("   Direct indexing 'numbers[i] *= 2': %v (MODIFIED!)\n", numbers)

	// 5. Range Over Strings (Byte Offsets & Unicode Runes)
	// Ranging over a string decodes UTF-8 automatically:
	// - index is the BYTE offset (not character index!)
	// - value is a 32-bit RUNE
	text := "Go 世界"
	fmt.Printf("\n5. Range Over String %q:\n", text)
	for byteOffset, r := range text {
		fmt.Printf("   Byte Offset %d: Rune %c (Unicode %U)\n", byteOffset, r, r)
	}
	fmt.Println("==================================================")
}
