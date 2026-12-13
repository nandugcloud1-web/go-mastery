package main

import "fmt"

// demoLIFO demonstrates that deferred calls execute in reverse (Last-In, First-Out) order.
func demoLIFO() {
	fmt.Println("Entering demoLIFO...")
	defer fmt.Println("  Deferred 1 (first registered -> executes LAST)")
	defer fmt.Println("  Deferred 2 (second registered -> executes SECOND)")
	defer fmt.Println("  Deferred 3 (third registered -> executes FIRST)")
	fmt.Println("Exiting demoLIFO body...")
}

// demoArgEvaluation demonstrates Rule 2: Arguments are evaluated IMMEDIATELY at defer time.
func demoArgEvaluation() {
	x := 10
	// 1. Direct call with argument: 'x' is evaluated NOW (copies 10)
	defer fmt.Printf("  Immediate evaluation: x = %d (evaluated when x was 10)\n", x)

	// 2. Closure call: 'x' is evaluated at EXIT TIME when the closure runs
	defer func() {
		fmt.Printf("  Closure evaluation:   x = %d (evaluated at function exit)\n", x)
	}()

	x = 99
	fmt.Printf("Inside demoArgEvaluation body: x was updated to %d\n", x)
}

// demoNamedReturnMutation demonstrates Rule 3: Defer can inspect & mutate named returns.
func calculateFinalFee(baseFee int, applySurcharge bool) (totalFee int) {
	// A deferred closure executes AFTER the return expression is evaluated,
	// but BEFORE the value is returned to the caller!
	defer func() {
		if applySurcharge {
			fmt.Println("  [Defer] Applying $50 express handling surcharge to named return...")
			totalFee += 50
		}
	}()

	totalFee = baseFee
	return totalFee // returns totalFee (which is then modified by the defer closure)
}

// simulateResourceCleanup demonstrates idiomatic setup and teardown.
func simulateResourceCleanup() {
	fmt.Println("Acquiring resource (e.g. Opening Database Connection)...")
	defer fmt.Println("Releasing resource (e.g. Closing Database Connection) via defer!")

	fmt.Println("  Executing queries...")
	fmt.Println("  Processing records...")
}

func main() {
	fmt.Println("=== Demo 1: LIFO Execution Order ===")
	demoLIFO()
	fmt.Println()

	fmt.Println("=== Demo 2: Immediate Argument Evaluation vs. Closure ===")
	demoArgEvaluation()
	fmt.Println()

	fmt.Println("=== Demo 3: Mutating Named Return Values via Defer ===")
	feeNoSurcharge := calculateFinalFee(100, false)
	fmt.Printf("Final Fee (no surcharge): $%d\n\n", feeNoSurcharge)

	feeWithSurcharge := calculateFinalFee(100, true)
	fmt.Printf("Final Fee (with surcharge): $%d\n\n", feeWithSurcharge)

	fmt.Println("=== Demo 4: Idiomatic Resource Acquisition & Cleanup ===")
	simulateResourceCleanup()
}
