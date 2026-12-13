package main

import "fmt"

// TODO: Exercise 1 - Implement Average(nums ...int) (int, bool)
// 1. If len(nums) == 0 -> return 0, false
// 2. Loop through nums to calculate sum
// 3. Return sum / len(nums), true

// TODO: Exercise 2 - Implement CalculateOrder(discountPct int, pricesCents ...int) (subtotal, discount, total int)
// 1. Sum up pricesCents into subtotal
// 2. Compute discount = (subtotal * discountPct) / 100
// 3. Compute total = subtotal - discount
// 4. Return subtotal, discount, total

// TODO: Exercise 3 - Implement MaxAtLeastOne(first int, rest ...int) int
// 1. Initialize currentMax := first
// 2. Loop through rest and update currentMax = max(currentMax, v)
// 3. Return currentMax

func main() {
	fmt.Println("=== Module 4, Lesson 4 Exercises ===")

	// Test Exercise 1: Average (with individual args, 0 args, and slice...)

	// Test Exercise 2: CalculateOrder

	// Test Exercise 3: MaxAtLeastOne
}
