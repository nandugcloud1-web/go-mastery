package main

import "fmt"

// sum demonstrates a pure variadic function.
// Inside sum, 'nums' is treated as a slice of ints: []int.
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// calculateCart demonstrates combining standard positional parameters with a variadic tail.
// RULE: The variadic parameter '...T' MUST be the final parameter in the signature.
func calculateCart(discountPct int, itemsCents ...int) (subtotal, discount, total int) {
	for _, price := range itemsCents {
		subtotal += price
	}
	discount = (subtotal * discountPct) / 100
	total = subtotal - discount
	return subtotal, discount, total
}

// findMinMax demonstrates safe handling of zero variadic arguments.
func findMinMax(values ...int) (minVal, maxVal int, ok bool) {
	if len(values) == 0 {
		return 0, 0, false // No values provided
	}

	minVal = values[0]
	maxVal = values[0]
	for _, v := range values[1:] {
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}
	return minVal, maxVal, true
}

func main() {
	fmt.Println("=== Demo 1: Calling with Individual Arguments ===")
	s1 := sum(10, 20, 30, 40)
	fmt.Printf("sum(10, 20, 30, 40) = %d\n\n", s1)

	fmt.Println("=== Demo 2: Calling with Zero Arguments ===")
	sZero := sum()
	fmt.Printf("sum() with zero arguments = %d (safe, no panic)\n\n", sZero)

	fmt.Println("=== Demo 3: Exploding an Existing Slice with Ellipsis (...) ===")
	ledger := []int{150, 300, 450, 600}
	// Syntax: pass 'ledger...' to unpack the slice into individual variadic arguments
	sSlice := sum(ledger...)
	fmt.Printf("sum(ledger...) = %d\n\n", sSlice)

	fmt.Println("=== Demo 4: Fixed Parameter + Variadic Items ===")
	sub, disc, tot := calculateCart(10, 1200, 3500, 800) // 10% discount on 3 items
	fmt.Printf("Subtotal: $%d.%02d\n", sub/100, sub%100)
	fmt.Printf("Discount: -$%d.%02d\n", disc/100, disc%100)
	fmt.Printf("Total:    $%d.%02d\n\n", tot/100, tot%100)

	fmt.Println("=== Demo 5: Handling Empty Variadic Input Safely ===")
	_, _, okEmpty := findMinMax()
	fmt.Printf("findMinMax() with 0 args => ok: %t\n", okEmpty)

	minV, maxV, okValid := findMinMax(45, 12, 89, 3, 67)
	fmt.Printf("findMinMax(45, 12, 89, 3, 67) => min: %d, max: %d, ok: %t\n", minV, maxV, okValid)
}
