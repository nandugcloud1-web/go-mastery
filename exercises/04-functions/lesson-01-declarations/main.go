package main

import "fmt"

// TODO: Exercise 1 - Implement SafeDivide(dividend, divisor int) (int, int, bool)
// 1. If divisor == 0, return 0, 0, false
// 2. Otherwise compute quotient and remainder and return quotient, remainder, true

// TODO: Exercise 2 - Implement CalculateInvoiceLine(unitPriceCents, quantity, taxRatePercent int) (int, int, int, bool)
// 1. Check if unitPriceCents <= 0 || quantity <= 0 || taxRatePercent < 0 -> return 0, 0, 0, false
// 2. Compute subtotal = unitPriceCents * quantity
// 3. Compute tax = (subtotal * taxRatePercent) / 100
// 4. Compute total = subtotal + tax
// 5. Return subtotal, tax, total, true

// TODO: Exercise 3 - Implement SummarizeScores(s1, s2, s3, s4 int) (int, int, int, int)
// 1. Use min(s1, s2, s3, s4) and max(s1, s2, s3, s4)
// 2. Compute sum and average (sum / 4)
// 3. Return minScore, maxScore, sum, avg

func main() {
	fmt.Println("=== Module 4, Lesson 1 Exercises ===")

	// Test Exercise 1

	// Test Exercise 2

	// Test Exercise 3
}
