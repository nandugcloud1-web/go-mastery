// Exercise workspace for MOD-02-LES-04: Numeric Types & Overflow.
package main

import (
	"fmt"
)

func main() {
	fmt.Println("=== Module 2, Lesson 4: Numeric Types Workspace ===")

	// --- Exercise 1: Explicit Integer Conversion ---
	// TODO: Declare batchSize int32 = 500, totalProcessed int64 = 100_000
	var batchSize int32 = 500
	var totalProcessed int64 = 100_000
	// TODO: Calculate remaining (int64) with explicit conversion and print
	var remaining int64 = totalProcessed - int64(batchSize)
	fmt.Printf("%v (%T)\n", remaining, remaining)

	// --- Exercise 2: Integer Overflow Wraparound ---
	// TODO: Declare counter uint8 = 255, increment by 1, and print
	var counter uint8 = 255
	counter++
	fmt.Printf("%v (%T)\n", counter, counter)

	// TODO: Declare maxSmallInt int16 = 32767, increment by 1, and print
	var maxSmallInt int16 = 32767
	maxSmallInt++
	fmt.Printf("%v (%T)\n", maxSmallInt, maxSmallInt)

	// --- Exercise 3: Float Imprecision vs. Integer Cents ---
	// TODO: Show 0.1 + 0.2 == 0.3 with float64 (evaluates to false)
	var f1 float64 = 0.1
	var f2 float64 = 0.2
	fmt.Printf("%v == %v: %v\n", f1+f2, 0.3, f1+f2 == 0.3)

	// TODO: Show 10 + 20 == 30 with int64 cents (evaluates to true)
	var c1 int64 = 10
	var c2 int64 = 20
	fmt.Printf("%v == %v: %v\n", c1+c2, 30, c1+c2 == 30)

}
