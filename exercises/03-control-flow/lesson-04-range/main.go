// Exercise workspace for MOD-03-LES-04: Range Semantics and Iteration.
package main

import (
	"fmt"
)

// TODO: Exercise 1 - Implement PrintCountdown using 'for i := range n'
func PrintCountdown(n int) {
	// fmt.Printf("TODO: Print countdown for %d\n", n)
	for i := range n {
		fmt.Printf("T-%d seconds\n", n-i)
	}
	fmt.Println("Liftoff!")
}

// TODO: Exercise 2 - Implement ApplyDiscount modifying slice elements in place
func ApplyDiscount(prices []int, discountPercent int) {
	// fmt.Printf("TODO: Apply %d%% discount to %v\n", discountPercent, prices)
	for i := range prices {
		prices[i] = prices[i] * (100 - discountPercent) / 100
	}
}

// TODO: Exercise 3 - Implement InspectString inspecting byte offsets and runes
func InspectString(s string) {
	fmt.Printf("TODO: Inspect string %q\n", s)
	for offset, r := range s {
		fmt.Printf("[%d] '%c' (%U)\n", offset, r, r)
	}
}

func main() {
	fmt.Println("=== Module 3, Lesson 4: Range Workspace ===")

	// --- Exercise 1: Range Over Integer ---
	fmt.Println("\n--- Exercise 1: Countdown ---")
	PrintCountdown(3)

	// --- Exercise 2: In-Place Slice Mutation ---
	fmt.Println("\n--- Exercise 2: Discount Modification ---")
	prices := []int{100, 200, 500}
	fmt.Printf("Original prices: %v\n", prices)
	ApplyDiscount(prices, 10)
	fmt.Printf("Updated prices:  %v\n", prices) // Expected: [90 180 450]

	// --- Exercise 3: String Rune & Byte Offset Inspector ---
	fmt.Println("\n--- Exercise 3: Inspect String ---")
	InspectString("Go 🎯")
}
