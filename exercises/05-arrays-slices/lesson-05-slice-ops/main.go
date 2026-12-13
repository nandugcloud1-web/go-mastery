package main

import (
	"fmt"
	"slices"
)

// Exercise 1 - BuggyClone Starter
func BuggyClone(src []int) []int {
	// BUG: len is 0, so copy() copies 0 elements!
	dst := make([]int, 0, len(src))
	copy(dst, src)
	return dst
}

// TODO: Exercise 1 - Implement FixedClone(src []int) []int
// Allocate dst with len(src) and copy

// TODO: Exercise 2 - Implement CleanScores(scores []int) []int
// Use slices.Sort and slices.Compact

func main() {
	fmt.Println("=== Module 5, Lesson 5 Exercises ===")
	_ = slices.Equal([]int{}, []int{}) // reference to allow import in starter

	// Test Exercise 1: BuggyClone vs FixedClone

	// Test Exercise 2: CleanScores

	// Test Exercise 3: Buffer recycling with clear() and slices.Clip()
}
