package main

import "fmt"

// TODO: Exercise 1 - Implement SimulateTransaction()
// Register 3 deferred cleanup statements and observe LIFO reverse order execution.

// TODO: Exercise 2 - Implement EvaluationComparison()
// Differentiate direct deferred argument evaluation vs deferred closure variable capture.

// TODO: Exercise 3 - Implement SafeDiscountCalculator
// func SafeDiscountCalculator(priceCents, discountPct int, applyVoucher bool) (finalPriceCents int)
// Use a deferred closure to deduct 500 cents if applyVoucher is true, clamped at 0 via max(0, finalPriceCents).

func main() {
	fmt.Println("=== Module 4, Lesson 6 Exercises ===")

	// Test Exercise 1: LIFO Execution Order

	// Test Exercise 2: Immediate Arg Evaluation vs. Closure Capture

	// Test Exercise 3: SafeDiscountCalculator
}
