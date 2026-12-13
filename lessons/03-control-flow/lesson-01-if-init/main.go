// Package main demonstrates branching with if, else, and Go's unique
// if-with-initialization statement, showing scope restriction and the left-aligned happy path.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Go Mastery — Module 3, Lesson 1: If & Init")
	fmt.Println("==================================================")

	// 1. Strict Boolean Requirement
	// In Go, conditions MUST be type 'bool'.
	// In Python/C: 'if count:' or 'if 1:' works.
	// In Go: 'if count' ❌ COMPILE ERROR: non-boolean condition (type int) used as if condition.
	count := 5
	if count > 0 { // Explicit boolean comparison
		fmt.Printf("1. Strict Bool Check: count (%d) is positive\n", count)
	}

	// 2. If-With-Initialization Statement: if init; condition { ... }
	// The variable 'hostname' is scoped EXCLUSIVELY to this if/else block!
	if hostname, err := os.Hostname(); err != nil {
		fmt.Printf("Error acquiring hostname: %v\n", err)
	} else {
		// 'hostname' is available here, but nowhere else outside!
		fmt.Printf("2. If-With-Init: Hostname resolved to: %s\n", hostname)
	}
	// fmt.Println(hostname) // ❌ COMPILE ERROR: undefined: hostname (variable does not leak!)

	// 3. Short-Circuit Boolean Evaluation (&& and ||)
	// If the first condition in '&&' is false, the second is NEVER evaluated.
	// If the first condition in '||' is true, the second is NEVER evaluated.
	divisor := 0
	num := 10
	// Defensive guard: prevents division-by-zero panic because divisor != 0 is false!
	if divisor != 0 && (num/divisor) > 1 {
		fmt.Println("Division succeeded")
	} else {
		fmt.Println("3. Short-Circuit: Safe guard prevented division by zero!")
	}

	// 4. Idiomatic "Line of Sight" (Early Return / Guard Clause)
	// Instead of nesting large else blocks:
	//   if valid { ... long code ... } else { return error }
	// Go idioms prioritize checking errors first and returning early:
	fmt.Println("4. Line of Sight Pattern: Guard clauses keep code left-aligned.")
	processTransaction(0) // Trigger error guard
	processTransaction(50) // Successful execution
	fmt.Println("==================================================")
}

// processTransaction demonstrates the left-aligned guard clause pattern.
func processTransaction(amount int) {
	// Guard clause: handle invalid input immediately
	if amount <= 0 {
		fmt.Printf("   [GUARD] Invalid amount: %d (aborted early)\n", amount)
		return
	}

	// The "Happy Path" stays completely left-aligned (un-nested!)
	fmt.Printf("   [SUCCESS] Transaction of $%d processed successfully.\n", amount)
}
