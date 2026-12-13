package main

import "fmt"

// mutateArray demonstrates that passing an array copies the entire array by value.
func mutateArray(arr [3]int) {
	arr[0] = 999
	fmt.Printf("  [Inside mutateArray] arr = %v\n", arr)
}

// IPv4 represents an IPv4 address as a pure 4-byte value.
type IPv4 [4]byte

func formatIPv4(ip IPv4) string {
	return fmt.Sprintf("%d.%d.%d.%d", ip[0], ip[1], ip[2], ip[3])
}

func main() {
	fmt.Println("=== Demo 1: Array Declarations and Initializations ===")
	// 1. Zero-value guarantee: All elements are initialized to zero
	var zeroInts [4]int
	fmt.Printf("Zero-valued [4]int: %v (len: %d)\n", zeroInts, len(zeroInts))

	// 2. Explicit literal
	primes := [5]int{2, 3, 5, 7, 11}
	fmt.Printf("Explicit literal [5]int: %v\n", primes)

	// 3. Ellipsis length inference: compiler counts the elements
	nodes := [...]string{"node-01", "node-02", "node-03"}
	fmt.Printf("Inferred [...]string: %v (type is [%d]string)\n", nodes, len(nodes))

	// 4. Index-keyed / sparse initialization
	// Index 0 is 200, Index 4 is 500, rest are zero-valued (0)
	statusCodes := [5]int{0: 200, 4: 500}
	fmt.Printf("Sparse initialization: %v\n\n", statusCodes)

	fmt.Println("=== Demo 2: Value Semantics (Deep Copying on Assignment) ===")
	original := [3]int{10, 20, 30}
	copied := original // COPIES all 3 elements into new memory!

	copied[0] = 999 // Mutate the copy
	fmt.Printf("Original array: %v (untouched!)\n", original)
	fmt.Printf("Copied array:   %v\n\n", copied)

	fmt.Println("=== Demo 3: Value Semantics in Function Calls ===")
	fmt.Printf("Before mutateArray: original = %v\n", original)
	mutateArray(original)
	fmt.Printf("After mutateArray:  original = %v (still untouched!)\n\n", original)

	fmt.Println("=== Demo 4: Array Comparability (== and !=) ===")
	a := [3]int{1, 2, 3}
	b := [3]int{1, 2, 3}
	c := [3]int{1, 2, 9}

	fmt.Printf("a == b: %t (all elements match)\n", a == b)
	fmt.Printf("a == c: %t\n\n", a == c)

	fmt.Println("=== Demo 5: Real-World Use Case: Fixed-Size Network Types ===")
	loopback := IPv4{127, 0, 0, 1}
	gateway := IPv4{192, 168, 1, 1}
	fmt.Printf("Loopback IP: %s\n", formatIPv4(loopback))
	fmt.Printf("Gateway IP:  %s\n", formatIPv4(gateway))
	fmt.Printf("Is loopback gateway? %t\n", loopback == gateway)
}
