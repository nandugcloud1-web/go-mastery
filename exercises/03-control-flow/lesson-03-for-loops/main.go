// Exercise workspace for MOD-03-LES-03: All Forms of for Loops.
package main

import (
	"fmt"
)

// TODO: Exercise 1 - Implement PrintMultiplicationTable using 3-component loop
func PrintMultiplicationTable(n int, upTo int) {
	// fmt.Printf("TODO: Multiplication table for %d up to %d\n", n, upTo)
	for i := 1; i <= upTo; i++ {
		fmt.Printf("%d x %d = %d\n", n, i, n*i)
	}
}

// TODO: Exercise 2 - Implement CountCollatzSteps using single-condition (while-style) loop
func CountCollatzSteps(n int) {
	// fmt.Printf("TODO: Count Collatz steps for %d\n", n)
	steps := 0
	for n != 1 {
		if n%2 == 0 {
			n = n / 2
		} else {
			n = 3*n + 1
		}
		steps++
	}
	fmt.Printf("Collatz steps: %d\n", steps)
}

// TODO: Exercise 3 - Implement SimulateRetry using infinite loop (for { ... }) with break
func SimulateRetry(maxRetries int) {
	// fmt.Printf("TODO: Simulate retry with maxRetries %d\n", maxRetries)
	attempt := 0
	for {
		attempt++
		if attempt == 3 {
			fmt.Println("Success on attempt 3")
			break
		}
		if attempt >= maxRetries {
			fmt.Printf("Failure after %d attempts\n", maxRetries)
			break
		}
	}
}

func main() {
	fmt.Println("=== Module 3, Lesson 3: For Loops Workspace ===")

	// --- Exercise 1: 3-Component Loop ---
	fmt.Println("\n--- Exercise 1: Multiplication Table ---")
	PrintMultiplicationTable(7, 5)

	// --- Exercise 2: While-style Loop (Collatz) ---
	fmt.Println("\n--- Exercise 2: Collatz Steps ---")
	CountCollatzSteps(6) // Expected: 8 steps
	CountCollatzSteps(1) // Expected: 0 steps

	// --- Exercise 3: Infinite Retry Loop ---
	fmt.Println("\n--- Exercise 3: Retry Loop ---")
	SimulateRetry(5) // Expected: Success on attempt 3
	SimulateRetry(2) // Expected: Failure after 2 attempts
}
