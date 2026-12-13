package main

import "fmt"

// TODO: Exercise 1 - Implement CollectEvenNumbers(limit int) []int
// Start with var results []int, loop and append evens, return results

// Exercise 2 - BuggyAdd Starter
func BuggyAdd(s []int, item int) {
	// BUG: append updates only the local copy of the slice header!
	_ = append(s, item)
}

// TODO: Exercise 2 - Implement FixedAdd(s []int, item int) []int
// Return the updated slice header from append

func main() {
	fmt.Println("=== Module 5, Lesson 3 Exercises ===")

	// Test Exercise 1: CollectEvenNumbers

	// Test Exercise 2: BuggyAdd vs FixedAdd

	// Test Exercise 3: Detachment Trap Proof
}
