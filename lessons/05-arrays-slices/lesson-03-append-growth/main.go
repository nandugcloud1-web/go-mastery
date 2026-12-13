package main

import "fmt"

func trackGrowth() {
	fmt.Println("--- Observing Slice Capacity Growth ---")
	var s []int
	prevCap := cap(s)

	for i := 0; i < 600; i++ {
		s = append(s, i)
		currentCap := cap(s)
		if currentCap != prevCap {
			fmt.Printf("len: %-4d | cap jumped from %-4d to %-4d (growth factor: ~%.2fx)\n",
				len(s), prevCap, currentCap, float64(currentCap)/max(1, float64(prevCap)))
			prevCap = currentCap
		}
	}
	fmt.Println()
}

func demoDetachmentTrap() {
	fmt.Println("--- The Dangerous Detachment / Aliasing Trap ---")
	// Scenario A: Append WITHIN capacity -> Overwrites shared backing array!
	parent := []int{10, 20, 30, 40, 50} // len=5, cap=5
	child := parent[:2]                 // len=2, cap=5 (points to &parent[0])

	fmt.Printf("Initial parent: %v (len=%d, cap=%d)\n", parent, len(parent), cap(parent))
	fmt.Printf("Initial child:  %v (len=%d, cap=%d)\n", child, len(child), cap(child))

	// append to child: len(child) is 2, cap is 5. Space exists! No reallocation!
	child = append(child, 999)
	fmt.Println("\nAppended 999 to child (within capacity):")
	fmt.Printf("child:  %v\n", child)
	fmt.Printf("parent: %v (ALERT: parent[2] was silently overwritten!)\n\n", parent)

	// Scenario B: Append BEYOND capacity -> Reallocation severs the connection!
	// Force child to reallocate by filling up its remaining capacity:
	child = append(child, 888, 777, 666) // Exceeds cap 5! Reallocates to new array!
	fmt.Printf("child after overflow: len=%d, cap=%d\n", len(child), cap(child))

	// Now mutating child does NOT touch parent:
	child[0] = 1111
	fmt.Println("Mutated child[0] = 1111 after reallocation:")
	fmt.Printf("child:  %v\n", child)
	fmt.Printf("parent: %v (Unchanged! The connection was severed.)\n\n", parent)
}

func main() {
	fmt.Println("=== Demo 1: Basic Append Syntax ===")
	var numbers []int
	numbers = append(numbers, 10)
	numbers = append(numbers, 20, 30) // multiple elements

	more := []int{40, 50}
	numbers = append(numbers, more...) // unpack slice with ...
	fmt.Printf("numbers: %v (len: %d, cap: %d)\n\n", numbers, len(numbers), cap(numbers))

	// Demo 2: Capacity growth jumps
	trackGrowth()

	// Demo 3: The Detachment Trap
	demoDetachmentTrap()
}
