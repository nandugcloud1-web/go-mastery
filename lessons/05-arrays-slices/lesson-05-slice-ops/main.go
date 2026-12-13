package main

import (
	"fmt"
	"slices"
)

func demoCopyMechanics() {
	fmt.Println("=== Demo 1: Built-in copy(dst, src) Mechanics ===")
	src := []int{10, 20, 30, 40, 50}

	// 1. Correct copy: dst must have sufficient length!
	dst := make([]int, len(src))
	copiedCount := copy(dst, src)
	fmt.Printf("Copied %d elements into dst: %v\n", copiedCount, dst)

	// 2. The Zero-Length Destination Trap:
	// copy() only copies min(len(dst), len(src)). If len(dst) == 0, it copies ZERO!
	brokenDst := make([]int, 0, 10) // len=0, cap=10
	zeroCount := copy(brokenDst, src)
	fmt.Printf("Copied into make([]int, 0, 10): %d elements! brokenDst=%v (ALERT: length was 0!)\n", zeroCount, brokenDst)

	// 3. Partial copy (dst smaller than src):
	smallDst := make([]int, 3)
	nSmall := copy(smallDst, src)
	fmt.Printf("Copied %d elements into smallDst (len 3): %v\n\n", nSmall, smallDst)
}

func demoClearMechanics() {
	fmt.Println("=== Demo 2: Built-in clear(s) (Go 1.21+) ===")
	buffer := []string{"apple", "banana", "cherry", "date"}
	fmt.Printf("Before clear: %v (len: %d, cap: %d)\n", buffer, len(buffer), cap(buffer))

	// clear() zeroes each element, but preserves len and cap!
	clear(buffer)
	fmt.Printf("After clear:  %v (len: %d, cap: %d - elements zeroed, memory recycled!)\n\n", buffer, len(buffer), cap(buffer))
}

func demoSlicesPackage() {
	fmt.Println("=== Demo 3: Modern standard 'slices' Package (Go 1.21+) ===")
	numbers := []int{45, 12, 89, 12, 3, 67, 89}

	// 1. Search: Contains & Index
	fmt.Printf("numbers: %v\n", numbers)
	fmt.Printf("slices.Contains(numbers, 67): %t\n", slices.Contains(numbers, 67))
	fmt.Printf("slices.Index(numbers, 12):    %d (first occurrence)\n", slices.Index(numbers, 12))

	// 2. Sorting: in-place sort using Pattern-Defeating Quicksort (PDQSort)
	slices.Sort(numbers)
	fmt.Printf("After slices.Sort:            %v\n", numbers)

	// 3. Compact: removes consecutive duplicate elements (requires sorted slice!)
	compacted := slices.Compact(numbers)
	fmt.Printf("After slices.Compact:         %v\n", compacted)

	// 4. Equal: element-by-element equality check
	a := []int{1, 2, 3}
	b := []int{1, 2, 3}
	c := []int{1, 2, 4}
	fmt.Printf("slices.Equal(a, b): %t\n", slices.Equal(a, b))
	fmt.Printf("slices.Equal(a, c): %t\n", slices.Equal(a, c))

	// 5. Insert and Delete
	// Delete index 1 to 3 (removes elements at index 1 and 2):
	compacted = slices.Delete(compacted, 1, 3)
	fmt.Printf("After slices.Delete(1, 3):    %v\n", compacted)

	// Insert 99 at index 1:
	compacted = slices.Insert(compacted, 1, 99)
	fmt.Printf("After slices.Insert(1, 99):   %v\n", compacted)

	// 6. Clip: clamps capacity to length (equivalent to s[:len:len])
	clipped := slices.Clip(compacted)
	fmt.Printf("After slices.Clip: len=%d, cap=%d (excess capacity stripped!)\n", len(clipped), cap(clipped))
}

func main() {
	demoCopyMechanics()
	demoClearMechanics()
	demoSlicesPackage()
}
