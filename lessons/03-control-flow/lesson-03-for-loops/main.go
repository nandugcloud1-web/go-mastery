// Package main demonstrates all forms of the 'for' loop in Go:
// 1. The classic 3-component loop (init; condition; post)
// 2. The single-condition loop (Go's 'while' loop)
// 3. The infinite loop (for { ... }) with break and continue
// 4. Multiple variables in a loop header
package main

import (
	"fmt"
)

func main() {
	fmt.Println("==================================================")
	fmt.Println("  Go Mastery — Module 3, Lesson 3: For Loops")
	fmt.Println("==================================================")

	// 1. The Classic 3-Component Loop: for init; condition; post { ... }
	// Notice: 'i' is scoped strictly to the loop body!
	fmt.Println("1. Classic 3-Component Loop:")
	for i := 1; i <= 3; i++ {
		fmt.Printf("   Iteration i = %d\n", i)
	}

	// 2. Single-Condition Loop (Go's equivalent of 'while')
	// Go has NO 'while' keyword! You simply omit the init and post statements.
	fmt.Println("\n2. Single-Condition Loop (while-style):")
	countdown := 3
	for countdown > 0 {
		fmt.Printf("   Countdown: %d\n", countdown)
		countdown--
	}
	fmt.Println("   Liftoff!")

	// 3. The Infinite Loop with break and continue
	// Equivalent to 'while (true)' in Java or 'while True:' in Python.
	fmt.Println("\n3. Infinite Loop with break and continue:")
	attempts := 0
	for {
		attempts++
		if attempts%2 != 0 {
			// Skip odd iterations
			continue
		}
		fmt.Printf("   Even attempt processed: %d\n", attempts)
		if attempts >= 6 {
			// Terminate loop
			fmt.Println("   Threshold reached. Breaking out of loop.")
			break
		}
	}

	// 4. Multiple Variables in Loop Header (Two-pointer technique)
	// Go allows multiple declarations with ':=' and multiple assignments in the post-statement.
	fmt.Println("\n4. Multiple Variables in Loop Header:")
	for left, right := 0, 4; left < right; left, right = left+1, right-1 {
		fmt.Printf("   Converging pointers: left=%d, right=%d\n", left, right)
	}
	fmt.Println("==================================================")
}
