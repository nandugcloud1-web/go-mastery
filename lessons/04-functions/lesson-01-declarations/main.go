package main

import "fmt"

// add demonstrates parameter type collapsing when consecutive parameters share the same type.
func add(a, b int) int {
	return a + b
}

// divide demonstrates multiple return values: (quotient, remainder, success).
// In Go, returning a status boolean or error alongside the value is the idiomatic standard.
func divide(dividend, divisor int) (int, int, bool) {
	if divisor == 0 {
		return 0, 0, false
	}
	quotient := dividend / divisor
	remainder := dividend % divisor
	return quotient, remainder, true
}

// calculatePricing demonstrates multiple returns for pricing calculations (subtotal, discount, total).
func calculatePricing(unitPriceCents, quantity, discountBps int) (int, int, int) {
	subtotal := unitPriceCents * quantity
	discount := (subtotal * discountBps) / 10000
	total := subtotal - discount
	return subtotal, discount, total
}

func main() {
	fmt.Println("=== Demo 1: Single Return & Grouped Parameters ===")
	sum := add(15, 27)
	fmt.Printf("15 + 27 = %d\n\n", sum)

	fmt.Println("=== Demo 2: Multiple Return Values (Quotient, Remainder, OK) ===")
	q, r, ok := divide(17, 5)
	if ok {
		fmt.Printf("17 / 5 => Quotient: %d, Remainder: %d (success: %t)\n", q, r, ok)
	}

	// Division by zero case
	_, _, okZero := divide(10, 0)
	if !okZero {
		fmt.Println("10 / 0 => Failed as expected (division by zero prevented)")
	}

	// Blank identifier '_' to discard remainder
	quotientOnly, _, _ := divide(100, 7)
	fmt.Printf("100 / 7 (quotient only, remainder discarded): %d\n\n", quotientOnly)

	fmt.Println("=== Demo 3: Business Pricing Calculation ===")
	unitPrice := 2500 // $25.00
	qty := 4
	discountRate := 1000 // 1000 basis points = 10%

	subtotal, discount, total := calculatePricing(unitPrice, qty, discountRate)
	fmt.Printf("Unit Price:   $%d.%02d\n", unitPrice/100, unitPrice%100)
	fmt.Printf("Quantity:     %d\n", qty)
	fmt.Printf("Subtotal:     $%d.%02d\n", subtotal/100, subtotal%100)
	fmt.Printf("Discount:    -$%d.%02d\n", discount/100, discount%100)
	fmt.Printf("Final Total:  $%d.%02d\n", total/100, total%100)
}
