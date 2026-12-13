// Package main demonstrates variable declarations, zero values,
// scope blocks, variable shadowing, and multiple assignment in Go.
package main

import (
	"fmt"
)

// Package-level variables: MUST use 'var', cannot use ':='
var (
	GlobalPort = 8080
	GlobalHost = "0.0.0.0"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Go Mastery — Module 2, Lesson 2: Variables")
	fmt.Println("==================================================")

	// 1. The Zero Value Guarantee
	// In Go, variables are NEVER uninitialized or garbage memory.
	var count int
	var rate float64
	var active bool
	var label string

	fmt.Printf("Zero Value (int):     %d\n", count)
	fmt.Printf("Zero Value (float64): %.2f\n", rate)
	fmt.Printf("Zero Value (bool):    %t\n", active)
	fmt.Printf("Zero Value (string):  %q\n", label) // %q prints quoted string to show it's ""

	// 2. Declaration Forms: 'var' vs Short Declaration ':='
	var timeout int = 30 // Explicit type & value
	var maxUsers = 100   // Type inferred as int
	serviceName := "Auth" // Short declaration (local to function only)

	fmt.Printf("\nExplicit: %d, Inferred: %d, Short: %s\n", timeout, maxUsers, serviceName)

	// 3. Multiple Assignment & Atomic Swap
	x, y := 10, 20
	fmt.Printf("\nBefore Swap: x=%d, y=%d\n", x, y)
	x, y = y, x // Swap values without a temporary variable!
	fmt.Printf("After Swap:  x=%d, y=%d\n", x, y)

	// 4. Short Re-declaration Rule
	// ':=' allows re-declaring an existing variable IF at least ONE new variable is introduced.
	x, z := 99, 100 // 'x' is reassigned, 'z' is newly created
	fmt.Printf("Re-declaration: x=%d (updated), z=%d (new)\n", x, z)

	// 5. Scope & Variable Shadowing
	fmt.Printf("\nOuter GlobalPort: %d\n", GlobalPort)
	{
		// Inner block shadows GlobalPort:
		GlobalPort := 9090 // This is a NEW local variable inside this { ... } block!
		fmt.Printf("Inner Shadowed GlobalPort: %d\n", GlobalPort)
	}
	// Back in outer scope: GlobalPort is unchanged!
	fmt.Printf("Outer GlobalPort after block: %d\n", GlobalPort)
	fmt.Println("==================================================")
}
