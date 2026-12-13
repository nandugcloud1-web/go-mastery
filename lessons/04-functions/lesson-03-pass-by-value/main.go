package main

import "fmt"

// tryToModify attempts to modify the caller's integer.
// In Go, 'n' is a completely independent copy stored in the function's stack/registers.
func tryToModify(n int) {
	n += 100
	fmt.Printf("  [Inside tryToModify] Parameter n modified to: %d\n", n)
}

// correctModify returns the computed value so the caller can update their variable.
func correctModify(n int) int {
	return n + 100
}

// evalOrderHelper demonstrates that arguments are evaluated left-to-right before call.
func evalOrderHelper(step string, val int) int {
	fmt.Printf("  Evaluating argument %s (value = %d)\n", step, val)
	return val
}

func printThree(a, b, c int) {
	fmt.Printf("  Inside printThree: a=%d, b=%d, c=%d\n", a, b, c)
}

type Cents int64

// applyDiscount takes a defined type and demonstrates value isolation.
func applyDiscount(balance Cents, discountPct int64) Cents {
	discount := (balance * Cents(discountPct)) / 100
	return balance - discount
}

func main() {
	fmt.Println("=== Demo 1: Pass-by-Value Isolation ===")
	original := 42
	fmt.Printf("Before tryToModify: original = %d\n", original)
	tryToModify(original)
	fmt.Printf("After tryToModify:  original = %d (UNMODIFIED!)\n\n", original)

	// Idiomatic pattern: reassign returned value
	original = correctModify(original)
	fmt.Printf("After correctModify re-assignment: original = %d\n\n", original)

	fmt.Println("=== Demo 2: Argument Evaluation Order ===")
	counter := 10
	fmt.Println("Calling printThree with expressions evaluated left-to-right:")
	printThree(
		evalOrderHelper("First", counter+1),
		evalOrderHelper("Second", counter+2),
		evalOrderHelper("Third", counter+3),
	)
	fmt.Println()

	fmt.Println("=== Demo 3: Value Semantics on Defined Types ===")
	var wallet Cents = 5000 // $50.00
	discounted := applyDiscount(wallet, 20)
	fmt.Printf("Original Wallet: %d cents ($%d.%02d)\n", wallet, wallet/100, wallet%100)
	fmt.Printf("Discounted:      %d cents ($%d.%02d)\n", discounted, discounted/100, discounted%100)
}
