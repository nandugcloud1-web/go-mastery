package main

import "fmt"

func demoSlicingVariations() {
	fmt.Println("=== Demo 1: Slicing Defaults & Expressions ===")
	arr := [6]int{10, 20, 30, 40, 50, 60}

	s1 := arr[1:4] // from index 1 to 3 -> [20, 30, 40]
	s2 := arr[:3]  // low defaults to 0 -> [10, 20, 30]
	s3 := arr[3:]  // high defaults to len(arr) -> [40, 50, 60]
	s4 := arr[:]   // whole array as slice -> [10, 20, 30, 40, 50, 60]

	fmt.Printf("arr[1:4] => %v (len: %d, cap: %d)\n", s1, len(s1), cap(s1))
	fmt.Printf("arr[:3]  => %v (len: %d, cap: %d)\n", s2, len(s2), cap(s2))
	fmt.Printf("arr[3:]  => %v (len: %d, cap: %d)\n", s3, len(s3), cap(s3))
	fmt.Printf("arr[:]   => %v (len: %d, cap: %d)\n\n", s4, len(s4), cap(s4))
}

func demoFullSliceExpression() {
	fmt.Println("=== Demo 2: Full Slice Expression (s[low:high:max]) ===")
	parent := []int{1, 2, 3, 4, 5} // len=5, cap=5

	// 1. Standard 2-index slicing: cap is inherited (cap = 5 - 0 = 5)
	unsafeChild := parent[0:2]
	fmt.Printf("unsafeChild [0:2]   => len: %d, cap: %d\n", len(unsafeChild), cap(unsafeChild))

	// 2. Full Slice Expression: 3-index slicing: cap is explicitly CLAMPED!
	// Formula: len = high - low = 2 - 0 = 2
	// Formula: cap = max - low  = 2 - 0 = 2
	safeChild := parent[0:2:2]
	fmt.Printf("safeChild   [0:2:2] => len: %d, cap: %d\n\n", len(safeChild), cap(safeChild))

	fmt.Println("--- Testing Append on safeChild vs parent ---")
	// Because safeChild has cap == len (2 == 2), append CANNOT overwrite parent[2]!
	// It is FORCED to allocate a brand new backing array!
	safeChild = append(safeChild, 999)
	fmt.Printf("safeChild after append: %v (len: %d, cap: %d)\n", safeChild, len(safeChild), cap(safeChild))
	fmt.Printf("parent after safeChild append: %v (100%% PROTECTED!)\n\n", parent)
}

func demoMemoryRetentionFix() {
	fmt.Println("=== Demo 3: Memory Retention & The copy() Solution ===")
	// Imagine this 1,000,000-element slice was read from a giant file or network stream:
	hugeBuffer := make([]int, 1000)
	for i := range hugeBuffer {
		hugeBuffer[i] = i
	}

	// BAD: Keeping a 3-element subslice keeps all 1000 ints alive in memory!
	// leakyHeader := hugeBuffer[:3] // holds pointer to the huge 1000-int array!

	// GOOD: Allocate a compact slice and copy only what we need:
	compact := make([]int, 3)
	copy(compact, hugeBuffer[:3]) // copies 3 elements into independent memory

	// Now hugeBuffer can be fully garbage collected by the Go runtime!
	fmt.Printf("compact slice: %v (len: %d, cap: %d)\n", compact, len(compact), cap(compact))
}

func main() {
	demoSlicingVariations()
	demoFullSliceExpression()
	demoMemoryRetentionFix()
}
