package main

import "fmt"

// TODO: Exercise 1 - Implement MinMaxNamed(a, b, c int) (minVal, maxVal int)
// Use named returns, assign using built-in min/max, and use a naked return.

// TODO: Exercise 2 - Implement CalculateBox(length, width, height int) (volume, surfaceArea int, valid bool)
// Validate dimensions > 0. Calculate volume and surface area. Use explicit return.

// Exercise 3 - Buggy Tax Calculator (Diagnose and Fix this function!)
// Current Bug: 'tax :=' shadows the named return variable 'tax', so 'return' returns tax = 0!
func BuggyTaxCalculator(subtotal, ratePercent int, isExempt bool) (tax, total int) {
	if isExempt {
		total = subtotal
		return
	}

	if ratePercent > 0 {
		// BUG HERE: Notice the ':=' short declaration!
		tax := (subtotal * ratePercent) / 100
		total = subtotal + tax
		_ = tax // avoid unused warning in buggy starter
	} else {
		total = subtotal
	}

	return // Naked return returns outer 'tax' which is still 0!
}

func main() {
	fmt.Println("=== Module 4, Lesson 2 Exercises ===")

	// Test Exercise 1: MinMaxNamed

	// Test Exercise 2: CalculateBox

	// Test Exercise 3: Tax Calculator Bug Fix
	fmt.Println("\n--- Testing Exercise 3 ---")
	subtotal := 2000 // $20.00
	rate := 10       // 10%
	t, tot := BuggyTaxCalculator(subtotal, rate, false)
	fmt.Printf("Before Fix: Subtotal: %d, Tax: %d, Total: %d (Notice Tax is 0! Fix this!)\n", subtotal, t, tot)
}
