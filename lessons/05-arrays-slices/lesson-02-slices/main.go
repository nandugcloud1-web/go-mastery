package main

import "fmt"

// mutateElement demonstrates that mutating an index in a slice mutates the underlying backing array.
func mutateElement(s []int) {
	s[0] = 999
	fmt.Printf("  [Inside mutateElement] Mutated s[0] to: %d\n", s[0])
}

// tryToShrink demonstrates that modifying the slice header (len) inside a function does NOT alter caller's header.
func tryToShrink(s []int) {
	s = s[:1] // Shrinks local slice header's Len to 1
	fmt.Printf("  [Inside tryToShrink] Local s length shrunk to: %d (s=%v)\n", len(s), s)
}

func main() {
	fmt.Println("=== Demo 1: Slice Creation & Length vs. Capacity ===")
	// 1. make([]T, len, cap)
	// Allocates a backing array of 6 elements.
	// Sets Len = 3, Cap = 6. Elements 0..2 are zeroed.
	allocated := make([]int, 3, 6)
	fmt.Printf("make([]int, 3, 6) => len: %d, cap: %d, values: %v\n", len(allocated), cap(allocated), allocated)

	// 2. Slicing an existing array
	baseArray := [6]int{10, 20, 30, 40, 50, 60}
	// subSlice starts at index 1 and stops before index 4
	subSlice := baseArray[1:4] // contains [20, 30, 40]
	// Len is high - low = 4 - 1 = 3
	// Cap is len(baseArray) - low = 6 - 1 = 5
	fmt.Printf("baseArray[1:4]   => len: %d, cap: %d, values: %v\n\n", len(subSlice), cap(subSlice), subSlice)

	fmt.Println("=== Demo 2: Shared Backing Array Mutation Trap ===")
	fmt.Printf("Before mutation: baseArray = %v\n", baseArray)
	fmt.Printf("Before mutation: subSlice  = %v\n", subSlice)

	// Mutate index 0 of subSlice (which points to index 1 of baseArray)
	subSlice[0] = 777
	fmt.Println("Mutated subSlice[0] = 777:")
	fmt.Printf("After mutation:  subSlice  = %v\n", subSlice)
	fmt.Printf("After mutation:  baseArray = %v (Notice baseArray[1] changed!)\n\n", baseArray)

	fmt.Println("=== Demo 3: Slice Passing: Header Copied, Backing Array Shared ===")
	numbers := []int{100, 200, 300}
	fmt.Printf("Before mutateElement: numbers = %v\n", numbers)
	mutateElement(numbers)
	fmt.Printf("After mutateElement:  numbers = %v (Index mutated!)\n\n", numbers)

	fmt.Printf("Before tryToShrink:   len(numbers) = %d\n", len(numbers))
	tryToShrink(numbers)
	fmt.Printf("After tryToShrink:    len(numbers) = %d (Caller's header UNCHANGED!)\n\n", len(numbers))

	fmt.Println("=== Demo 4: Nil Slice vs. Empty Slice ===")
	var nilSlice []int          // Data = nil, Len = 0, Cap = 0
	emptySlice := []int{}       // Data != nil (points to zerobase), Len = 0, Cap = 0
	makeEmpty := make([]int, 0) // Data != nil, Len = 0, Cap = 0

	fmt.Printf("nilSlice:   len=%d, cap=%d, isNil=%t\n", len(nilSlice), cap(nilSlice), nilSlice == nil)
	fmt.Printf("emptySlice: len=%d, cap=%d, isNil=%t\n", len(emptySlice), cap(emptySlice), emptySlice == nil)
	fmt.Printf("makeEmpty:  len=%d, cap=%d, isNil=%t\n", len(makeEmpty), cap(makeEmpty), makeEmpty == nil)

	// Both behave identically for range and len checks!
	for range nilSlice {
		fmt.Println("This will never print")
	}
	fmt.Println("Ranging over nil slice is completely safe (0 iterations).")
}
